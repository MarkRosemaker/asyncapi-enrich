---
tagline: Learn an async API by listening to it.
---

`asyncapi-enrich` writes the [AsyncAPI](https://www.asyncapi.com) specification of a
WebSocket API from what the API actually sends, the way
[`openapi-enrich`](https://github.com/MarkRosemaker/openapi-enrich) does for HTTP.

It is for anyone who wants to use such an API and finds it badly documented, or not at
all: record a few sessions, get a specification that says what really happens, and
generate a client from it with
[`asyncapi-codegen`](https://github.com/MarkRosemaker/asyncapi-codegen).

> **Status: early, but complete end to end.** Recording and enrichment both work
> and are tested — including on real captures against Finnhub and Yahoo Finance.
