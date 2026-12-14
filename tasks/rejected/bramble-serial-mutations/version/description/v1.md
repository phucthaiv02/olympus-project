Modify the gateway so that the fields of a mutation run one after another in the exact order written in the query, even if they belong to different services.

For example, service A has `incA: Int!`, service B has `incB: Int!`. Both increment a common counter starting from 0 and return the new value. When sending `mutation { a1: incA b1: incB a2: incA }` through the gateway, the result must always be `a1` equals 1, `b1` equals 2, and `a2` equals 3.

Each field of the mutation is only started when the field before it is completely finished. The previous field is only finished when the gateway has retrieved all data for its result, including data from other services. For example, a mutation returns a boundary object whose fields are located in another service. This rule is still true when two adjacent fields belong to the same service.

If a field of a mutation fails because its service returns an error or cannot be called, the following fields still run in order. Their results are still in the response, along with the error.

Mutations inside a namespace (`@namespace`) must behave the same way. Every mutation field in the query, whether located immediately under `Mutation` or in nested namespaces, runs one after another in the order they appear in the query. For example, with `mutation { ns { a1: incA b1: incB a2: incA } }`, where `incA` and `incB` belong to two different services, the results must be 1, 2 and 3.
