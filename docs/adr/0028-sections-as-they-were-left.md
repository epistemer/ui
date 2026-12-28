# ADR 0028: The navigation's sections stay as they were left, before the page is drawn

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-27 |
| Roadmap item | None: amendment A36 |
| Deciders | epistemer: sections of the side menu that can be closed. Claude, under the ownership terms, the rest |

## Context

A section of the navigation can be a `<details>` (`NavSection(…).Collapsible()`), open when
it holds the page shown. Each page rendered it anew, so whatever somebody opened was
closed again by the next one.

Head's scripts run once the page has been read (ADR 0005). By then the browser may have
drawn it, and a section that closes at that moment moves all that is under it.

## Options

Who remembers:

1. **A cookie**, which the server reads and renders. Nothing to restore and no script, but
   `App` has no request, so every app would have to pass it on, and it goes with every
   request.
2. **The browser's storage**, and a script.

When the script restores:

1. In `ui.js`, once the page has been read. It moves.
2. `ui.js` with `blocking="render"`, which holds the first drawing until it has run. Not every
   browser knows it, and all of ui's script would stand before the first page that somebody
   opens.
3. **A small script of its own** that runs before the page is read, and hears of each section
   as it comes.

What names a section:

1. The text of its label, another one in each language.
2. The address of its first entry, which differs by what a person may see.
3. **The label's key**, or its text where it has none.

## Decision

The second for who, the third for when, the third for the name.

- `sections.js` is a classic script, which `Head` loads before htmz and `ui.js`, so without
  `defer`. A `MutationObserver` hears of what is read, and its callback runs before the
  browser draws. It stops with `DOMContentLoaded`. After that `htmx:afterSwap`,
  `htmx:afterSettle`, `htmx:historyRestore` and `pageshow` say that another page has come.
- `localStorage` holds `ui-sections`, `{"<name>": true}`, for what somebody pressed and for
  nothing else. A section that nobody pressed is as the app rendered it: closed, or open with
  `.Attrs(templ.Attributes{"open": true})`.
- The section with the page shown has `data-ui-current`, is rendered open, and is never closed
  by the script. A press closes it, and that is how it is on the pages of other sections.
- A press is what is kept, and not the `toggle` event: that one comes too when a page is read,
  and when the browser opens a section to show a word that was searched for.
- `counts.js` puts a mark on the name of a section that holds a count, with words for a screen
  reader. CSS shows it only while the section is closed. It has no number: that would add
  things of different kinds.

## Consequences

- No exported name is new. `Head` has one more `<script>`, of about 600 bytes, which is
  cached for good, as the others are.
- Tests that compare HTML see `data-ui-collapsible` with a value, `data-ui-current`, and the
  chevron in the `<summary>`.
- Two sections with one label are left alike. `.Attrs` with a `data-ui-collapsible` of their own
  parts them.
- What is kept is the browser's, so two people who share one share it.
- Without the script a section opens and closes, and forgets.
