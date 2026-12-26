# What the visual packages must do: an inventory of needs

Written on 2026-11-22, before the design of the visual packages. It lists
what the pages of a server-rendered web app ask of a component library, and
what each need means for ui. Components are described by what they do.

## The stack, and what it must not cost

| Layer | What ui needs |
|---|---|
| CSS | Colours that change while the app runs, for theming and white-labelling, and no Node build in front of a style change. |
| Markup | One place for a variant's styles. Long class strings copied from one template to another miss each other's fixes. |
| Dark mode | Each colour written once, with its light and dark values together, and the OS preference respected. |
| Colours in markup | Semantic roles only. Raw palette classes let two components disagree about the same role. |
| Client | One way to add behaviour, paid for only where a page uses it. |

## What pages are made of

| Shape | Made of |
|---|---|
| App shell | collapsible side navigation, top bar with search, account menu, locale and theme switches |
| Detail page | a card of description-list rows, one renderer per value kind (text, link, bool, image, enum, date), plus an actions area |
| Table | heads, rows, cells by kind (enum, bool, amount, link, image, date), row actions |
| Server table | search, filters, sortable heads, row and bulk actions, pagination with a page size; one form holds the whole state |
| Form | fields described once and rendered by kind: text, textarea, select, checkbox, three-state toggle, date, file (with preview), remote select with suggestions, list of values, hidden, collapsible fieldset |
| Card and alert | a container; an inline message by level |
| Actions | see finding 2 |
| Auth pages | a centred card, inputs, a password visibility toggle, a submit button |
| Dialogs and menus | a modal, a dropdown placed by its trigger |
| Icons | inline SVG components |

Emails and PDFs need inline styles and no script, so they are a separate
concern from the web packages.

## Findings

1. **Theming can't be compiled in.** ui needs tokens that can change while
   the app runs, and components that only read tokens.
2. **Variants must not turn into components.** One component for `<button>`
   and another for `<a>` share a look and drift apart. Actions multiply the
   same way: where they sit (a row menu or a toolbar button) times what they
   do (link, request, form, dialog, each with or without a confirmation). ui
   needs independent parameters, and confirmation as something that wraps
   any action.
3. **Values are rendered once.** Table cells and detail rows show the same
   kinds (bool, enum, date, link, image, amount). ui needs one set of value
   renderers that both use.
4. **Native HTML removes most scripts:**
   - a dialog opens without one (`commandfor` and `command="show-modal"`);
   - a dropdown is placed by `popover` with anchor positioning;
   - a date is picked with `<input type="date">`;
   - a fieldset collapses with `<details>`;
   - a flash message is a live region.
5. **Accessibility is part of the component:**
   - text for screen readers ("Close", "Loading", "Next") is an i18n key, as
     visible text is;
   - focus rings follow `:focus-visible`, so they don't show on mouse clicks;
   - menus carry their roles;
   - a tooltip is referenced by `aria-describedby`.
6. **Visible text is never a plain `string`.** ui takes `i18n.Ter` for every
   text a user sees.
7. **RTL needs a check.** Logical properties cover most of a page; the
   physical ones that slip in (a margin, a `text-left` in a table) are what a
   check catches.

**Worth having from the start:**
- slots that pass values, and scoped ids (the kernel);
- a tooltip in CSS alone;
- the theme read from a cookie on the server, so a page never flashes the
  wrong theme;
- dropdown placements named by logical sides;
- ~~table rows streamed over SSE~~ (withdrawn on 2026-11-22: ADR 0010
  keeps the goal, a fast first paint, and drops SSE for rows);
- typed placement enums instead of strings.

## Coverage for ui

What the packages must provide to cover these pages, by layer:

- **tokens:** colour roles with light and dark values, spacing, radius,
  type scale, shadows, focus ring, motion.
- **elements:**
  - icon;
  - button (as `<button>` or `<a>`);
  - badge;
  - alert;
  - card;
  - avatar;
  - spinner and loading placeholder;
  - tooltip;
  - separator;
  - heading;
  - value renderers by kind.
- **inputs** (on `forms.Control`):
  - text and textarea;
  - select;
  - checkbox and three-state toggle;
  - date and time;
  - file with preview;
  - remote select (a combobox over models' `listing.Labeler`);
  - a repeatable group (forms' list template row);
  - hidden;
  - fieldset;
  - password with a visibility toggle.
- **components:**
  - dialog and confirmation;
  - menu;
  - navigation tabs;
  - pagination;
  - table;
  - server table (over models' `listing.Source`: search, filters, sort,
    paging, row and bulk actions, streaming);
  - detail list;
  - toast region;
  - command palette for global search.
- **layout:** app shell (side navigation, top bar), auth shell, page header
  with breadcrumbs.

A JSON editor has no general need behind it; it waits for a real form.

## Addendum, 2026-11-28: the needs left

Written before planning v0.7.0, against what ui had shipped by v0.6.0. What
was left, and where it goes (roadmap section W):

| Need | What it is | In ui |
|---|---|---|
| A remote select that loads more as it scrolls | the next page is fetched when the list's end comes into view | W2; reverses rich-inputs R6 (epistemer, 2026-11-28) |
| Table filters in a dialog, submitted | the filter form in a modal, a GET submission; booleans as the three-state toggle | W3 (epistemer, 2026-11-28) |
| A pager that is part of the state form | page buttons and a page-size number input belong to the one form, so search, filters and size travel together | W3 |
| Search that submits | the box belongs to the state form; no search as you type | W3 |
| A locale switcher | a menu of locales, or a single button for two | W4 |
| A collapsible navigation group | opens itself when a child is current | W4 |
| A disabled tab | shown, not clickable | W4 |
| An empty state | an icon, a title and a hint | W4 |
| Link tiles | card links with icon, title, description | W4 |
| An image lightbox | a thumbnail opens the large image with a download link | W4 |
| An avatar whose image fails | its initials show instead | W4 |
| An id badge | a short "#id" beside a label | W4 |
| Disable a plain form's submit while it submits | an option of the button | W4 |
| A live confirmation check | `setCustomValidity` while typing | W4 |
| Inline-editable rows | a form per row; Save and Undo shown only when the row changed | W4 |
| Clear all in a list field | removes every item | W4 |
| Infinite scroll in a plain list | the next page loads when the last row comes into view | W4 |

A field shown by another field's value is what `forms.When` already covers.

**What ui asks of htmx.** Requests, triggers (`delay`, `load`,
`intersect once`, `revealed`), boost, indicators and `HX-Redirect` cover the
needs above, and none asks for a bundled extension. So what ui asks of the
fork (htmz, neozp D8) comes from ui's own workarounds.
