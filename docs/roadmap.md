# Roadmap

Work not yet done. An entry is deleted once it is.

## Credentials in a frame

A credential in the URI is authored as `$FINNHUB_API_KEY`, expanded to dial
and never written back. Many APIs take it in a frame instead, as
`{"type": "auth", "key": "…"}`. There, such a reference is sent as it is
written and then masked in the file, so a session has to be authored with the
credential itself, and again for each recording.

## Several paths on one host

Two sessions on one host, as `wss://example.com/spot` and
`wss://example.com/futures`, become one server with the path of the first, and
one channel holding the messages of both.

## A field that holds an object or an array

A field seen as both, as `[]` where an API has nothing to say and an object
where it has, fails the enrichment. JSON Schema can describe it: a type of
both, with `properties` and `items`.

## Several credentials in a URI

Only the first by name becomes a security scheme, although the API may need
all of them.
