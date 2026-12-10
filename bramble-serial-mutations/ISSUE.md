# Mutation fields from different services do not run in document order

I send several mutations in one operation and rely on GraphQL's rule that root mutation fields execute serially, in the order they are written. Through Bramble this only holds when every field lives in the same service.

## Example

Service A: `type Mutation { incA: Int! }`
Service B: `type Mutation { incB: Int! }`

Both services increment one shared counter (it starts at 0) and return the new value.

```graphql
mutation { a1: incA b1: incB a2: incA }
```

Current: the gateway sends one request to A containing both `a1` and `a2`, and one request to B with `b1`, at the same time. The answer is e.g. `{"a1":1,"a2":2,"b1":3}` or `{"b1":1,"a1":2,"a2":3}`, and it changes between runs.

Expected: always `{"a1":1,"b1":2,"a2":3}`.

The same happens when:

- a mutation returns a boundary object and the query selects fields of it that live in another service: the lookup for those fields can run after (or concurrently with) the next mutation, so it sees state the next mutation already changed;
- the mutations sit in a `@namespace` mutation type (`mutation { ns { a1: incA b1: incB a2: incA } }`), which Bramble splits per service the same way;
- one of the mutations fails: the following mutations must still run, in order.

## Why

GraphQL spec, "Normal and Serial Execution" (section 6.2.2 / 6.3): the root selection set of a mutation is executed serially; each field, including its sub-selections, completes before the next one starts, and an error in one field does not stop the others. Bramble's docs say `Mutation` is an implicit namespace type and namespaces only group fields, so a client expects namespaced mutations to keep the same ordering. A gateway that merges services must keep this guarantee, because each downstream service can only order the fields it receives.
