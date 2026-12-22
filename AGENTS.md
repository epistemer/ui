# ui

neozp's UI module. Its first packages are the kernel (root package `ui`:
providers, element IDs, slots; test kit `ui/uitest`) and forms (`ui/forms`,
`ui/forms/rule`, `ui/forms/formstest`: declare, bind, validate and describe
HTML forms). Later packages (icons, elements, inputs, components, layout) join
this module.

- Read [docs/roadmap.md](docs/roadmap.md), then the newest entry of
  [docs/status.md](docs/status.md). The designs are
  [docs/brief.md](docs/brief.md) (kernel),
  [docs/forms-design.md](docs/forms-design.md) (forms) and
  [docs/visual-design.md](docs/visual-design.md) (the visual packages, a
  draft; its ADRs are 0004 and 0005); the contract is
  [docs/interface.md](docs/interface.md), locked by epistemer. The
  visual packages' contract is drafted in
  [docs/visual-interface.md](docs/visual-interface.md) until epistemer
  locks it (D6).
- Links, actions and tables (D7) are designed in
  [docs/server-state-design.md](docs/server-state-design.md), a draft with
  ADRs 0008–0010. Its amendment A5 (links: `ui.Link`, `ui.URL`, eight
  signatures) is locked, in both contracts, and built (2026-11-22).
- The contract of actions and tables is
  [docs/server-state-interface.md](docs/server-state-interface.md),
  locked by epistemer on 2026-11-22 as amendment A6; milestones T1–T4
  build it.
- The remote select, uploads and list fields (D8) are designed in
  [docs/rich-inputs-design.md](docs/rich-inputs-design.md), a draft with
  ADRs 0011–0013. Its contract,
  [docs/rich-inputs-interface.md](docs/rich-inputs-interface.md), was
  locked by epistemer on 2026-11-22 as amendment A7; milestones U1–U5
  build it.
- `go run ./cmd/catalog` serves the stories and the toy shop's tables
  and actions (`internal/toyshop`) at /shop/orders.
- Claude owns this repository until v1.0.0, on the terms of
  [docs/ownership.md](docs/ownership.md) (delegated 2026-11-21). Only API
  design is epistemer's, and the lock of interface.md.
- Load the `i18n`, `errors` and `models` skills before touching labels,
  errors or options.
- The kernel imports templ and the standard library only. `ui/forms` imports
  no templ, no web framework and no decimal library; its public API has no
  `any`. Invariants K1–K8 (brief) and I1–I10 (forms design) are fixed.
- zp (`/home/epistemer/zp`) is private and read-only. Keep its names out of
  this repository, which is public: examples and tests use a toy shop. zp's
  own issues are out of scope, and no release waits on moving zp.
- Every working session adds an entry to docs/status.md.
- Generate templ from the repository root, with the version in go.mod:
  `go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate`. Never use
  `-path`, because generated files record file names relative to where
  templ runs, and CI's drift check runs from the root. templ also skips a
  generated file that is newer than its source, so after a `-path` run,
  touch the `.templ` files before generating again.
- v0.7.0 (htmz, remote sources, tables as zp, zp's other gaps) is
  amendment A11, [docs/w-interface.md](docs/w-interface.md), locked by
  epistemer on 2026-11-29 (ADRs 0016–0017); milestones W1–W5 build it.
  ui serves and assumes htmz (`github.com/epistemer/htmz/embed`).

- Pages without HTML (amendment A17, picked by epistemer on 2026-12-22) are
  [docs/pages-interface.md](docs/pages-interface.md). The toy shop is what
  apps copy: its pages hold no HTML element.

## Skills

- This package's skill is `ui` and neozp's design rules are the `neozp` skill: `.claude/skills/<name>/SKILL.md` for Claude Code, with identical copies at `.agents/skills/<name>/SKILL.md` for Gemini and agy. Read both before you write or review code here.
- Update this package's skill in the same pull request as any exported API change, in both copies, and add each new release tag to its line "Release tags this skill is written for:". CI fails otherwise (neozp's `tools/agents/check`); before pushing a tag, run `<neozp checkout>/tools/agents/check -release <tag> .` from this repository.
- `.claude/skills/neozp/`, `.agents/skills/neozp/` and `.agents/rules/neozp.md` are vendored from epistemer/neozp with its `tools/skills/sync`: change them there.
- The skills of the neozp packages this one uses are in their own repositories: [cfgx](https://github.com/epistemer/cfgx/blob/main/.claude/skills/cfgx/SKILL.md), [errors](https://github.com/epistemer/errors/blob/main/.claude/skills/errors/SKILL.md), [handlers](https://github.com/epistemer/handlers/blob/main/.claude/skills/handlers/SKILL.md), [htmz](https://github.com/epistemer/htmz/blob/master/.claude/skills/htmz/SKILL.md), [i18n](https://github.com/epistemer/i18n/blob/main/.claude/skills/i18n/SKILL.md), [models](https://github.com/epistemer/models/blob/main/.claude/skills/models/SKILL.md). Read the ones your change touches.

@.agents/rules/neozp.md
