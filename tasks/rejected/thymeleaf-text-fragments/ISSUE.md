# Allow th:fragment and fragment selectors in TEXT, JAVASCRIPT and CSS templates

(Issue tự viết, chỉ lưu local, không đăng lên GitHub.)

## What I'm trying to do

I keep my e-mail bodies and my client-side config as textual templates (TEXT and JAVASCRIPT
template modes). Several small pieces (a greeting, a signature, a block of settings) are
shared between templates, so I would like to define them once in one file and insert them
by name, exactly as I do with `th:fragment` in my HTML templates.

`mail.txt` (TEXT):

```
[# th:fragment="greeting (person)"]Hello, [(${person})]![/]
[# th:fragment="signature"]-- The Team[/]
```

`welcome.txt` (TEXT):

```
[# th:insert="~{mail :: greeting (${user.name})}"/]
Thanks for signing up.
[# th:insert="~{mail :: signature}"/]
```

And in JavaScript, keeping the file valid JS:

```
/*[# th:fragment="settings"]*/
var user = /*[[${username}]]*/ 'Someone';
/*[/]*/
```

inserted from HTML with `<script th:insert="~{config :: settings}"></script>`.

## Current behaviour

Any fragment selector on a textual template fails:

```
java.lang.IllegalArgumentException: Template selectors cannot be specified for a template
using a TEXT template mode: template insertion operations must be always performed on whole
template files, not fragments
```

(`AbstractTextTemplateParser.parseStandalone`). `StandardDialect` does not register a
`th:fragment` processor for TEXT/JAVASCRIPT/CSS ("No th:fragment attribute in text modes: no
fragment selection available!"). The only way to share pieces today is one file per piece.

## Expected behaviour

`~{template :: name}` (and `~{:: name}`, `~{this :: name}`, and processing a textual template
with template selectors) selects the `[# th:fragment="name"]...[/]` blocks of a TEXT,
JAVASCRIPT or CSS template, including the comment-wrapped `/*[# ...]*/ ... /*[/]*/` form of
JAVASCRIPT and CSS. Fragment signatures and parameters behave as in markup modes. A
selector that matches nothing behaves as in markup modes (insertion error, `null` for `?:`).

## Why this is expected

- Fragment expressions, signatures and insertion are documented as template-mode
  independent; the insertion processor already says it looks for `th:fragment` "in a generic,
  non-template-dependent way".
- The reverse already works: a TEXT template can insert a parameterized fragment of an HTML
  template (`insert052.thtest`), and HTML can insert whole JAVASCRIPT/CSS templates
  (`insert056.thtest`).
- Textual templates already have elements (`[#...]`, `/*[#...]*/`) carrying `th:*`
  attributes, so a `th:fragment` attribute has a natural place.
