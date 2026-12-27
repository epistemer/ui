# ADR 0024: The page spaces its parts, and a browser measures it

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-27 |
| Roadmap item | None: amendment A32 |
| Deciders | Claude, under the ownership terms; epistemer named the faults |

## Context

An app's page is a list of parts: a card, a table, an alert, tabs. In a real app
they stood edge to edge. No component set a space around itself, which is right,
as it can't know its neighbours, and nothing else set one either. Beside that, a
button was 35 px tall beside an input of 40, a search box's icon stood outside
the box, and a card's text started 25 px from the edge where a table's started 9.

Every test passed. They read the HTML and the CSS rule by rule, and each rule was
as somebody had meant it. What was wrong is only there once a browser has laid the
rules out together. ADR 0005 left the browser tests to "a separate job", with the
first component that needs it.

## Options

**The space.**
1. Each component has a margin. Two margins add up or don't, the first part has
   one it doesn't want, and a card in a card has one too.
2. `gap` on the page. A part that draws nothing, such as a table's empty state in
   an unused place, still gets its gap, and a paragraph's own margin is added.
3. The page gives each part that follows another a margin before it. Margins
   collapse, so a text's own margin isn't added, and a hidden or empty part has
   none.

**The measuring.**
1. Pictures compared with stored ones. They differ between machines, and say that
   something changed, not what is wrong.
2. A browser driver (Playwright, chromedp): a dependency, and a second language or
   a protocol, for a page that nobody clicks.
3. A page that measures itself and writes what is wrong as text. Any browser opens
   it, so does a person, and the test only reads the text.

## Decision

The page's `main` spaces its parts by 24 px and a card its own by 16, as margins
(option 3), and no component spaces itself from its neighbours.

`internal/looks` builds one file: an app's page with every kind of part before and
after every other, at 1440, 900 and 390 px, in both directions. A script in it
measures the gaps, the controls' heights, that what belongs to an input is inside
its box, the left edge of titles and first columns, and that nothing scrolls
sideways, and writes `ok` or a line for each fault. `TestLooks` opens it in the
browser that `UI_BROWSER` names, with `--headless --dump-dom`, and reads that text.

## Consequences

- A new kind of part joins `parts` in `internal/looks`, and is measured beside all the
  others.
- CI's Linux job sets `UI_BROWSER`. Elsewhere the test says that it skipped, and
  `UI_LOOKS=page.html go test ./internal/looks` writes the page to open by hand.
- It measures the page as the server sends it. What the script builds (the popups, the
  toasts) is not in it.
- An app that spaced ui's parts by rules of its own takes them out, or they win: its
  CSS is above ui's (ADR 0004).
