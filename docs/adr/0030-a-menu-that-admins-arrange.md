# ADR 0030: A menu that admins arrange

| | |
|---|---|
| Status | Accepted |
| Date | 2027-01-02 |
| Roadmap item | None: amendment A38, [nav-interface.md](../nav-interface.md) §5, [#132](https://github.com/epistemer/ui/issues/132) |
| Deciders | epistemer: the idea, the interface, and the name "New". Claude, under the ownership terms, the rest |

## Context

With ADR 0029 an app declares its menu once. Which page stands first is a decision of whoever runs
the app, and not of whoever writes it, and it changes more often than releases come.

## Decisions

- **The menu is a setting.** One for the whole app, with cfgx's history of who changed it. `ui/nav`
  takes a function that writes it, so an app without cfgx can have it too.
- **`saved` is a package of its own, and imports nothing of ui.** An app's settings package holds the
  type, and would otherwise bring all of ui into whatever reads a setting.
- **Each press is a POST that answers with the page,** and what is arranged so far travels in the
  form. Dragging was left out: it needs a script of its own, a second way for the keyboard, and a
  third for a phone, and the script's budget has 558 bytes left. Up, down and "Move to the section"
  work with the script off, with a keyboard and with a screen reader, and are one way.
- **New pages go in "New", for everybody, and not where the app would put them.** Somebody arranged
  the menu on purpose, so a release doesn't put a page into the middle of it; and a page that only
  admins were told of would be missing for the people that it was made for.
- **What was taken out is written down.** Without it, a page that an admin took out would come back
  as a new one.
- **Saved as it began is not saved.** Whoever opens the editor, looks and saves would otherwise
  stop the app's own menu from ever changing again.
- **A mark of the menu that the editor began with,** and not a lock: the second of two who save is
  told, and keeps what they arranged on the page.
- **Names are for an admin's own sections only.** A page's name is its route's label, which the
  titles, the search and the bookmarks use; an admin who wants another one changes the translation.
- **Icons by name are a switch in `icons`, made by the generator.** A map would put every icon in
  every program. The linker leaves the switch out where nothing calls it, and `ui/nav` calls it
  only through `Arrange`.

## Consequences

- `nav.Config` has one more method. `navschema` gives it to a cfgx app; another returns a zero
  `saved.Menu`.
- An app that lets admins arrange its menu is about 1 MB larger.
- A key that changes, of a route or of a section's label, looks like a page that went and another
  that came.
