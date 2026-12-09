# Support the JSON Schema Draft 3 dialect

(Issue tự viết, chỉ lưu local, không đăng lên GitHub.)

## What I'm trying to do

We maintain a set of older API contracts written against JSON Schema Draft 3
(`"$schema": "http://json-schema.org/draft-03/schema#"`). We would like to move
from another validator to json-schema-validator without rewriting all of them
to Draft 4 first.

## Example

```java
SchemaRegistry registry = SchemaRegistry.withDefaultDialect(SpecificationVersion.DRAFT_2020_12);
Schema schema = registry.getSchema("{\"$schema\":\"http://json-schema.org/draft-03/schema#\","
        + "\"properties\":{\"name\":{\"type\":\"string\",\"required\":true}},\"disallow\":\"array\"}");
schema.validate("{}", InputFormat.JSON);
```

Current behaviour: loading the schema fails because the dialect is unknown
(the default registry tries to load `http://json-schema.org/draft-03/schema#`
as a custom meta-schema and fails offline / "Unknown dialect").
`SpecificationVersion` has no Draft 3 entry, so `withDefaultDialect` cannot be
used for schemas without `$schema` either.

Expected: `{}` is invalid (`name` is required in Draft 3 via `"required": true`
inside the property schema) and `[]` is invalid (`disallow`).

## Why this fits the project

- The repository already vendors the official JSON-Schema-Test-Suite including
  `src/test/suite/tests/draft3` (with `optional/` and `remotes/draft3/`), but
  `JsonSchemaTestSuiteTest` only runs draft4 and later.
- `KeywordType` still carries a `UnionTypeValidator` (Draft 3 style `type` with
  schema members) registered with `SpecificationVersionRange.NONE`, and
  `TypeFactory`/`JsonType` already know the Draft 3 `"any"` type.
- `Formats.DEFAULT` already contains Draft 3 era formats (`ip-address`,
  `color`, `utc-millisec`, `phone`, `style`) that no dialect uses as such.
- `doc/compatibility.md` and the README list drafts 4 to 2020-12; Draft 3 is
  the one published draft missing.

Draft 3 specifics that differ from Draft 4: `required` boolean on the property
schema, `disallow`, `extends`, `divisibleBy`, `type` with schemas and `"any"`,
`dependencies` with a single string, Draft 3 format names (`host-name`,
`ip-address`, `time` as `hh:mm:ss`), and no `allOf`/`anyOf`/`oneOf`/`not`/
`required` array/`minProperties`/`maxProperties`/`multipleOf`.
