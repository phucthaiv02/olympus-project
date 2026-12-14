Let the gateway support `@defer` on the inline fragment and fragment spread of the query, including the `label` and `if` parameters.

When the client sends a POST JSON with the `Accept` header containing `multipart/mixed`, the gateway returns an `multipart/mixed` response. The first part is the For example, with `movies { title ... @defer(label: "r") { rating } }`, in which `rating` is located in another service, the first part is `{"data":{"movies":[{"title":"Alien"},{"title":"Heat"}]},"hasNext":true}` even though the other service has not responded.

Each of the following parts has the form `{"incremental": [...], "hasNext": ...}`. Each element in `incremental` corresponds to a fragment being deferred on an object (each element of a list is a separate object) and includes `data` with only the fields of that fragment, With the above example the client receives `{"data":{"rating":9},"path":["movies",0],"label":"r"}` and a similar element for `["movies",1]`. The final part features the `"hasNext": false`. The order of elements and how they are grouped into each section is not fixed.

The field in the deferred fragment may belong to another service, to the same service that returned the parent object (even if that object is not a boundary type), or must go through another boundary type to reach it; all three cases must be active. Fragments with `if: false` are not deferred and their fields are in the header.

The error from the service when retrieving the defer field only appears in the `errors` of the elements of that fragment, never at the beginning. If a non-null field is null and the null propagates to the fragment's object, then the `data` of that element is `null` and the element has the corresponding error, but the first part is unaffected.

Requests without `multipart/mixed` in `Accept` still receive a normal JSON response with all fields. Gateway never sends `@defer` down to services.
