Make the gateway support `@defer` on inline fragments and fragment spreads in queries, including its `label` and `if` arguments.

When a client sends a JSON POST whose `Accept` header includes `multipart/mixed`, the gateway answers with a `multipart/mixed` response. The first part is `{"data": ..., "hasNext": true}` with everything except the deferred fragments, and it must be sent right away, without waiting for the downstream requests that only fetch fields of deferred fragments. For example, with `movies { title ... @defer(label: "r") { rating } }`, where `rating` lives in another service, the first part is `{"data":{"movies":[{"title":"Alien"},{"title":"Heat"}]},"hasNext":true}`.

Each later part has the form `{"incremental": [...], "hasNext": ...}`. Each entry in `incremental` stands for one deferred fragment on one object (every element of a list is a separate object) and holds `data` with only that fragment's fields, `path` as the response keys (aliases where used) and list indices leading to the object, and `label` when the fragment has one. In the example above the client gets `{"data":{"rating":9},"path":["movies",0],"label":"r"}` and a similar entry for `["movies",1]`. The last part has `"hasNext": false`. The order of the entries and how they are grouped into parts is not fixed.

The fields of a deferred fragment may belong to another service, to the same service that returned the parent object (also when that object is not a boundary type), or be reachable only through one more boundary type; all three cases must work. A fragment with `if: false` is not deferred and its fields are in the first part.

Errors from a service while fetching deferred fields only show up in the `errors` of that fragment's entries, never in the first part. If a non-null field comes back null and the null propagates up to the fragment's object, that entry's `data` is `null` and the entry carries the matching error, while the first part is unaffected.

Requests without `multipart/mixed` in `Accept` still get one ordinary JSON response with every field. The gateway never sends `@defer` to the services.
