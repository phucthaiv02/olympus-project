# olympus

Task lập trình cho platform Olympus (shipd.ai).

- `docs/`: tài liệu platform (`OLYMPUS.md`, `PROCESS.md`), `CHECKLIST.md`, `NEXT-STEPS.md`, ghi chú ý tưởng (`scout/`, `bug-candidates*.md`).
- `tasks/draft/`, `tasks/accepted/`, `tasks/rejected/`: mỗi task một thư mục. Bố cục trong task và cách đánh số phiên bản: `.claude/skills/_shared/task-layout.md`.
- `misc/`: dữ liệu và công cụ phụ (`check-errors/`, `skill-tests/`, `platform-trajectories/`, `scripts/run-rollout.sh`).
- `REPO-SLOTS.csv`: slot repo trên platform (skill `slot-check`).
- `.claude/`: CLAUDE.md (quy trình) và các skill.

## Task

| Trạng thái | Task | Repo | Challenge ID | Bản trong submission/ |
|---|---|---|---|---|
| draft | [bytecoder-integer-semantics](tasks/draft/bytecoder-integer-semantics/) | mirkosertic/Bytecoder |  | Dockerfile v1, Description v1 |
| draft | [cforgo-long-double](tasks/draft/cforgo-long-double/) | xlab/c-for-go |  | Dockerfile v1, Description v1 |
| draft | [cfr-local-classes](tasks/draft/cfr-local-classes/) | leibnitz27/cfr |  | Dockerfile v1, Description v1 |
| draft | [gopy-func-values](tasks/draft/gopy-func-values/) | go-python/gopy | `kh7bhj8ssft2hqmb9p0mkc8yfx8kshny` | Dockerfile v2, Description v6, Test v2.6.4, Solution v2.6.2 |
| draft | [llgo-c-bitfields](tasks/draft/llgo-c-bitfields/) | xgo-dev/llgo |  | Dockerfile v1, Description v3 |
| draft | [llgo-c-union](tasks/draft/llgo-c-union/) | xgo-dev/llgo | `kh73rh7y5rr504nf24pna99vgh8kspvq` | Dockerfile v1, Description v10, Test v1.8.2, Solution v1.8.2 |
| accepted | [first_chall](tasks/accepted/first_chall/) | google/go-jsonnet |  | Dockerfile v1, Test v1.1.1, Solution v1.1.1 |
| accepted | [llgo-link-type](tasks/accepted/llgo-link-type/) | xgo-dev/llgo |  | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [bramble-defer](tasks/rejected/bramble-defer/) | movio/bramble | `kh74j10v2fjt9ek3s8ndj2wh8x8krj54` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [bramble-partial-errors](tasks/rejected/bramble-partial-errors/) | movio/bramble |  | Dockerfile v1, Description v1 |
| rejected | [bramble-serial-mutations](tasks/rejected/bramble-serial-mutations/) | movio/bramble |  | Dockerfile v1, Description v1 |
| rejected | [brython-exception-context](tasks/rejected/brython-exception-context/) | brython-dev/brython | `kh756bqj618amgqq467vvpqf918kvk0s` | Dockerfile v1, Description v14, Test v1.1.2, Solution v1.1.1 |
| rejected | [codechecker-report-fixits](tasks/rejected/codechecker-report-fixits/) | Ericsson/codechecker | `kh70cwpcz7xe647vvh870dp56h8krsss` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [fastjsonschema-unevaluated](tasks/rejected/fastjsonschema-unevaluated/) | horejsek/python-fastjsonschema | `kh75qkem4vm5fgpq9mhr73m04x8ks6d7` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [globstar-module-resolution](tasks/rejected/globstar-module-resolution/) | DeepSourceCorp/globstar | `kh7c15yfemams6bv99b9yb3a6d8ks3se` | Dockerfile v1, Description v2, Test v1.2.1, Solution v1.1.1 |
| rejected | [goawk-runtime-error-positions](tasks/rejected/goawk-runtime-error-positions/) | benhoyt/goawk | `kh7bhj8ssft2hqmb9p0mkc8yfx8kshny` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [golua-debug-library](tasks/rejected/golua-debug-library/) | Shopify/go-lua | `kh76r4rqt81rye1rma8q5rza198g697d` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [gopherjs-evaluation-order](tasks/rejected/gopherjs-evaluation-order/) | gopherjs/gopherjs | `kh78nr222wf7f785y260bfyke98g9fqp` | Dockerfile v1, Description v2, Test v1.2.1, Solution v1.1.1 |
| rejected | [gopherjs-pointer-conversions](tasks/rejected/gopherjs-pointer-conversions/) | gopherjs/gopherjs | `kh7cnm6syf87kby102esrpc5858gbdzb` | Dockerfile v1, Description v11, Test v1.11.1, Solution v1.11.1 |
| rejected | [gopherjs-recover-semantics](tasks/rejected/gopherjs-recover-semantics/) | gopherjs/gopherjs |  | Dockerfile v1, Description v1 |
| rejected | [gopherjs-runtime-errors](tasks/rejected/gopherjs-runtime-errors/) | gopherjs/gopherjs |  | Dockerfile v1, Description v1 |
| rejected | [gotreesitter-injection-ranges](tasks/rejected/gotreesitter-injection-ranges/) | odvcencio/gotreesitter | `kh7d4eth7kzf5647659tb4wrn98kr7qr` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [gotreesitter-nested-rewrite](tasks/rejected/gotreesitter-nested-rewrite/) | odvcencio/gotreesitter |  | Dockerfile v1, Description v1 |
| rejected | [hpy-weakrefs](tasks/rejected/hpy-weakrefs/) | hpyproject/hpy |  | Dockerfile v1, Description v1 |
| rejected | [icalendar-vtimezone-resolution](tasks/rejected/icalendar-vtimezone-resolution/) | PyCalendar/icalendar | `kh72jdv7wv3bafq3j4ntfwcqq98krsbh` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [jedi-overload-arguments](tasks/rejected/jedi-overload-arguments/) | davidhalter/jedi | `kh7d8qtdcfr0k5mt1rvftcvebn8gb2va` | Dockerfile v1, Description v25, Test v1.25.1, Solution v1.24.1 |
| rejected | [jpype-generic-conversions](tasks/rejected/jpype-generic-conversions/) | jpype-project/jpype |  | Dockerfile v1, Description v1 |
| rejected | [llgo-deadlock-detection](tasks/rejected/llgo-deadlock-detection/) | xgo-dev/llgo |  | Dockerfile v1, Description v1 |
| rejected | [llgo-trimpath](tasks/rejected/llgo-trimpath/) | xgo-dev/llgo | `kh73rh7y5rr504nf24pna99vgh8kspvq` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [manifold-ext-optional-params](tasks/rejected/manifold-ext-optional-params/) | manifold-systems/manifold | `kh73wpzsfsv0ggfrd3ne94cay18krzsa` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [myst-only-directive-headings](tasks/rejected/myst-only-directive-headings/) | executablebooks/MyST-Parser | `kh78a7rc9f9gpet5y0wecydq7h8ga4yp` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [networknt-draft3](tasks/rejected/networknt-draft3/) | networknt/json-schema-validator | `kh70p73ewxzgghs9qzkwssa9r58krjwb` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [otto-strict-mode](tasks/rejected/otto-strict-mode/) | robertkrimen/otto | `kh78a7rc9f9gpet5y0wecydq7h8ga4yp` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [pkl-codegen-self-types](tasks/rejected/pkl-codegen-self-types/) | apple/pkl | `kh7fydzthy47h505xbw58tp9r58ksy92` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [pkl-recursive-typealias](tasks/rejected/pkl-recursive-typealias/) | apple/pkl | `kh7eqtaektqh82m3wytkve7g3d8kr8zp` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [prolog-coroutining](tasks/rejected/prolog-coroutining/) | ichiban/prolog | `kh7b3cj7gekp269ey5kq7xjq4s8krca9` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [pyjnius-boxed-conversions](tasks/rejected/pyjnius-boxed-conversions/) | kivy/pyjnius |  | Dockerfile v1, Description v1 |
| rejected | [rust-analyzer-semantic](tasks/rejected/rust-analyzer-semantic/) | rust-glancer/rust-glancer |  | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [sonic-inline-fields](tasks/rejected/sonic-inline-fields/) | bytedance/sonic |  | Dockerfile v1, Description v1 |
| rejected | [thymeleaf-text-fragments](tasks/rejected/thymeleaf-text-fragments/) | thymeleaf/thymeleaf | `kh7f44exp5vrjy3jpn2kw8g8f98kskmp` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [tinygrad-complex-dtypes](tasks/rejected/tinygrad-complex-dtypes/) | tinygrad/tinygrad |  | Dockerfile v1, Description v1 |
| rejected | [warp-kernel-closures](tasks/rejected/warp-kernel-closures/) | NVIDIA/warp |  | Dockerfile v1, Description v1 |
| rejected | [xgo-go-expression](tasks/rejected/xgo-go-expression/) | goplus/xgo | `kh76r4rqt81rye1rma8q5rza198g697d` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [xgo-index-operators](tasks/rejected/xgo-index-operators/) | goplus/xgo | `kh78nr222wf7f785y260bfyke98g9fqp` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [xgo-slice-spread](tasks/rejected/xgo-slice-spread/) | goplus/xgo | `kh78a7rc9f9gpet5y0wecydq7h8ga4yp` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [xgo-static-members](tasks/rejected/xgo-static-members/) | goplus/xgo | `kh78nr222wf7f785y260bfyke98g9fqp` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
| rejected | [xgo-virtual-fields](tasks/rejected/xgo-virtual-fields/) | goplus/xgo | `kh78a7rc9f9gpet5y0wecydq7h8ga4yp` | Dockerfile v1, Description v1, Test v1.1.1, Solution v1.1.1 |
