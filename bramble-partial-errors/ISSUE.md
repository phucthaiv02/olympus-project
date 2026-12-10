# Partial errors from a boundary service drop data, skip nested lookups and report the subquery's error path

I run Bramble in front of two services that share a boundary type. When one service returns a normal GraphQL partial response (`data` plus `errors` for one field of one object), the federated response loses more than that field, and the error points at a path that does not exist in my query.

## Example

Service A:

```graphql
type Movie @boundary { id: ID! title: String }
type Person @boundary { id: ID! name: String }
type Query {
  movies: [Movie!]!
  movie(id: ID!): Movie @boundary
  people(ids: [ID!]!): [Person]! @boundary
}
```

Service B:

```graphql
type Movie @boundary { id: ID! rating: Int reviews: [Review] }
type Review { body: String author: Person }
type Person @boundary { id: ID! }
type Query {
  movies(ids: [ID!]!): [Movie]! @boundary
  people(ids: [ID!]!): [Person]! @boundary
}
```

A returns movies with ids `1, 2, 3, 2`. B cannot compute `rating` for movie `2` and answers its lookup with every movie, `rating: null` for movie 2 and
`{"message": "rating unavailable", "path": ["_result", <index of id 2 in the lookup>, "rating"]}`.

```graphql
{ movies { title rating reviews { author { name } } } }
```

### Current

- the error path is B's internal subquery path, e.g. `["_result", 0, "rating"]` (the index depends on the random order of deduplicated ids), not a path of my response; only one error is reported although movie 2 is at two positions;
- every `author { name }` is `null` with no error at all: once B's answer contains an error, the follow-up lookup of `Person` on A is never sent;
- if B exposes the single-id accessor `movie(id: ID!): Movie @boundary` instead, all of B's fields (`rating`, `reviews`) are `null` for every movie, because the whole batch is thrown away on the first error;
- the same "error stops the follow-up lookups" happens when A itself (the root service) returns a partial answer: B is never asked.

### Expected

```json
{
  "data": {"movies": [
    {"title": "T1", "rating": 5, "reviews": [{"author": {"name": "N1"}}]},
    {"title": "T2", "rating": null, "reviews": [{"author": {"name": "N2"}}]},
    {"title": "T3", "rating": 5, "reviews": [{"author": {"name": "N3"}}]},
    {"title": "T2", "rating": null, "reviews": [{"author": {"name": "N2"}}]}
  ]},
  "errors": [
    {"message": "rating unavailable", "path": ["movies", 1, "rating"]},
    {"message": "rating unavailable", "path": ["movies", 3, "rating"]}
  ]
}
```

- every field a service returned is kept, for list and single-id boundary accessors;
- a partial answer (from the root service or from a lookup) still drives the next lookups;
- an error inside a looked-up object is reported at that object's position(s) in my response (response keys incl. aliases, list indices), then the rest of the service's path; one error per position;
- an error on the looked-up object itself (service returned `null` for that id) points at the object;
- the same holds for nested hops: an error on `name` of author `p2` from A's `people` lookup is reported at `["movies", 1, "reviews", 0, "author", "name"]` and `["movies", 3, "reviews", 0, "author", "name"]`.

## Why this is expected

- GraphQL spec §7.1.2 (Response > Errors): `path` lists the response keys and list indices from the root of the response to the field that raised the error. A client cannot map `_result`/`_N` back to anything.
- PR #177 switched to the downstream path so the error is not reduced to the step's insertion point; in that PR a maintainer asked whether it meant "the path in the subquery, instead of the original query" — the original query's path is what users want. For root fields the downstream path already is the client path; boundary lookups are where it breaks.
- Bramble already follows the spec for partial data elsewhere: null bubbling (`bubbleUpNullValuesInPlace`, PR #271) keeps sibling data and reports errors with response paths and list indices.
- The docs (`docs/sharing-types.md`) recommend nullable boundary accessors (`[Movie]!`) precisely so one failing record does not null out the rest; dropping the whole batch or the follow-up lookups contradicts that.

Not posted to GitHub (local only).
