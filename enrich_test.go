package enrich_test

import (
	"bytes"
	"embed"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/MarkRosemaker/asyncapi"
	enrich "github.com/MarkRosemaker/asyncapi-enrich"
)

//go:embed testdata
var testdata embed.FS

// TestEnrich_TestData enriches a document from every testdata/<fixture>/api,
// starting from its asyncapi.json if it has one and from [enrich.NewDocument]
// otherwise, and compares the result against golden.json.
//
// Enrich runs three times per fixture, not once: [enrich.Enrich] is meant to be
// called again every time a new recording comes in, and running it against a
// document it already enriched must reach the same result rather than drift —
// duplicating a schema, renaming an operation, or growing an examples list
// without bound. If iteration one and iteration three differ, that drift is
// the bug the third run exists to catch.
func TestEnrich_TestData(t *testing.T) {
	t.Parallel()

	entries, err := testdata.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range entries {
		t.Run(tc.Name(), func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join("testdata", tc.Name(), "api")

			data, err := testdata.ReadFile(filepath.Join(dir, "sessions.json"))
			if err != nil {
				t.Fatal(err)
			}

			ss, err := enrich.ParseSessions(data)
			if err != nil {
				t.Fatal(err)
			}

			wantDoc, err := testdata.ReadFile(filepath.Join(dir, "golden.json"))
			if err != nil {
				t.Fatal(err)
			}

			doc, err := asyncapi.LoadFromFile(filepath.Join(dir, "asyncapi.json"))
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("loading initial spec: %v", err)
				}

				doc = enrich.NewDocument()
			}

			for it := range 3 {
				t.Run(fmt.Sprintf("iteration %d", it+1), func(t *testing.T) {
					if err := enrich.Enrich(doc, ss); err != nil {
						t.Fatal(err)
					}

					if err := doc.Validate(); err != nil {
						t.Fatal(err)
					}

					gotDoc, err := doc.ToJSON()
					if err != nil {
						t.Fatal(err)
					}

					// NOTE: uncomment to regenerate golden
					// path := filepath.Join(dir, "golden.json")
					// _ = os.WriteFile(path, gotDoc, 0o644)

					compareBytes(t, wantDoc, gotDoc)
				})
			}
		})
	}
}

// compareBytes prints a compact diff of two byte slices.
func compareBytes(t *testing.T, want, got []byte) {
	t.Helper()

	if bytes.Equal(want, got) {
		return
	}

	t.Errorf("documents differ:\nwant:\n%s\ngot:\n%s", want, got)
}

// TestEnrichKindsWithPunctuation: a kind no component may be named, as market/price, still makes a valid document.
func TestEnrichKindsWithPunctuation(t *testing.T) {
	doc := enrich.NewDocument()

	ss := enrich.Sessions{{URI: "wss://a.example", Frames: []*enrich.Frame{
		{Receive: jsontext.Value(`{"type":"market/price"}`)},
		{Receive: jsontext.Value(`{"type":"50%~a"}`)},
		{Receive: jsontext.Value(`{"type":"価格"}`)},
	}}}

	for range 2 {
		if err := enrich.Enrich(doc, ss); err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatal(err)
		}
	}

	if got := len(doc.Operations["receive"].Value.Messages); got != 3 {
		t.Errorf("got %d messages, want 3", got)
	}
}

// TestEnrichAuthoredDocument: a document written by hand may describe a channel without its messages, and a schema that
// refers to itself.
func TestEnrichAuthoredDocument(t *testing.T) {
	doc, err := asyncapi.LoadFromDataJSON([]byte(`{
  "asyncapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "servers": {"main": {"host": "a.example", "protocol": "ws"}},
  "channels": {"feed": {"servers": [{"$ref": "#/servers/main"}]}},
  "components": {"schemas": {"Node": {"type": "object", "properties": {"child": {"$ref": "#/components/schemas/Node"}}}}}
}`))
	if err != nil {
		t.Fatal(err)
	}

	ss := enrich.Sessions{{URI: "wss://a.example", Frames: []*enrich.Frame{{Receive: jsontext.Value(`{"type":"ping"}`)}}}}
	if err := enrich.Enrich(doc, ss); err != nil {
		t.Fatal(err)
	}

	if _, ok := doc.Channels["feed"].Value.Messages["ping"]; !ok {
		t.Error("the message was not added to the channel")
	}
}

// TestEnrichSeveralCredentials: of several credentials in an address, the same one is described on every run.
func TestEnrichSeveralCredentials(t *testing.T) {
	for range 20 {
		doc := enrich.NewDocument()
		if err := enrich.Enrich(doc, enrich.Sessions{{URI: "wss://a.example?token=$T&api_key=$K&secret=$S"}}); err != nil {
			t.Fatal(err)
		}

		if _, ok := doc.Components.SecuritySchemes["api_key"]; !ok {
			t.Fatalf("got %v, want api_key", doc.Components.SecuritySchemes)
		}
	}
}
