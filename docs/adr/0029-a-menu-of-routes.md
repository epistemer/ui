# ADR 0029: A side menu made of routes, and who writes a visit

| | |
|---|---|
| Status | Accepted |
| Date | 2027-01-02 |
| Roadmap item | None: amendment A37, [nav-interface.md](../nav-interface.md), [#131](https://github.com/epistemer/ui/issues/131) |
| Deciders | epistemer: the idea, the interface, and that a GET writes nothing here either. Claude, under the ownership terms, the rest |

## Context

Each app wrote its navigation by hand: a `NavItem` for each page, its text, and which one is
current. handlers' table knows all of it. People also want the few pages that they use each day
near the top, out of more than a hundred.

## Decisions

- **A module of its own**, `ui/nav`, as `ui/palette` is: it reads handlers' table, which ui's root
  never does. An app can have either without the other.
- **`//h:search` also means "can be in a menu".** It marks the pages that people go to. A second
  directive would say the same thing of nearly the same pages.
- **Two POST routes of the app, and not a function that the shell calls.** The shell draws the
  menu on a GET, so a visit that is kept while it is drawn would be a GET that writes. It was
  tried, it works, and it is a harmless write; epistemer kept the rule whole, since a rule without
  exceptions is easier to live with. The price: a small script, and no recent pages without it.
- **A place is a key and its parameters, never an address or a name.** An address changes with a
  release, and a name would stay behind after its record was erased.
- **The app's bolt file**, one record for each person. It isn't a setting, since nobody but its
  owner changes it, and not Postgres, since ui has no schema there. i18n keeps its texts in the
  same file.
- **A source that fails doesn't take the page with it.** The menu is on every page, so an error in
  one table would have made all of them fail for whoever bookmarked a record of it.
- **Names are kept for a minute, for each viewer.** A page is drawn often and a name changes
  seldom; one viewer's names are never shown to another, whose source may answer otherwise.
- **The star asks for what it says**, `drop` or not, and doesn't turn: two tabs, or a press that is
  sent twice, would undo each other.
- **Three tags on one commit.** `nav` and `navschema` keep their `replace` to the modules beside
  them, and require the versions that are tagged with them. An app's build ignores a `replace` of a
  module that it requires. So they are always tested with the ui of the same commit.

## Consequences

- An app's route names are in its people's records: a key that changes loses the bookmarks of its
  page, quietly.
- An error page that an app draws in its shell, with the menu, is told as a visit of its route. A
  record that isn't there isn't drawn, where its source has a labeler.
- `nav.Config` grows with [#132](https://github.com/epistemer/ui/issues/132), when an admin
  arranges the menu. An app that takes its settings from `navschema` gets the method with it.
