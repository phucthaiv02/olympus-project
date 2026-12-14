# Support `@defer` in federated queries

I want clients to get the cheap part of a page first and the slow cross-service fields later. Our `Movie` is a boundary type: `title` comes from the catalogue service, `rating` from a slow reviews service. Today every query waits for the slowest service.

gqlgen (which Bramble uses for its HTTP handler) already ships the `multipart/mixed` incremental delivery transport, and gqlparser's prelude declares `@defer(if: Boolean = true, label: String)`. Bramble does not keep `@defer` in the merged schema (`allowedDirective` in merge.go only keeps boundary/namespace/skip/include/deprecated), so a query that uses it is rejected.

## Example

Service A: `type Movie @boundary { id: ID! title: String }`, `movies: [Movie!]!`
Service B: `type Movie @boundary { id: ID! rating: Int }`, `movie(id: ID!): Movie @boundary`

```graphql
query { movies { title ... @defer(label: "r") { rating } } }
```

Current: validation error `Unknown directive "@defer".`

Expected (request with `Accept: multipart/mixed`): a first payload
`{"data":{"movies":[{"title":"T1"}]},"hasNext":true}` sent without waiting for service B, then a later payload
`{"incremental":[{"data":{"rating":5},"path":["movies",0],"label":"r"}],"hasNext":false}`.
Requests that don't ask for incremental delivery, or `@defer(if: false)`, keep getting one ordinary response with all fields. `@defer` is never forwarded to downstream services.

## Why

The GraphQL incremental delivery RFC and gqlgen's transport define the payload shape. In Bramble deferred fields that live in another service are exactly the boundary child steps of the query plan, so the gateway can hold them back and emit them when their step finishes.
