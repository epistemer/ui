# ADR 0027: A calendar of ui's own, and a page in between in the picker's dialog

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-27 |
| Roadmap item | None: amendment A35 |
| Deciders | epistemer: a calendar in the page's language, with typing, the keyboard and a jump to a year. Claude, under the ownership terms, the rest |

## Context

`<input type="date">` is the browser's: its order of day and month, its words and its
first day of the week are those of the browser's language, not the page's. A page that
writes 2026-12-27 everywhere had fields that read 12/27/2026, and 03/04/2026 is one day in
one browser and another day in the next.

An add form opened from a picker (A34) could meet a save that asks who is there first. The
way to that page was a link in a new tab. What was saved there wasn't chosen, and had to be
searched for.

## Options

What a date field is:

1. **The browser's input, with a calendar of ui's own over it.** The text in the field stays
   in the browser's language.
2. **A text beside a hidden input** that holds the value, as the remote select does. Two
   elements to keep the same, for conditions, resets, checks and a table's filters.
3. **The same input, as text**, that holds the date as a page writes it. What is seen is
   what is sent.

What `03/04/2026` means:

1. The order of the page's language. `en` puts the month first, and most who write English
   put the day first.
2. The day first, always. Wrong for the others, and nothing says so.
3. **No day**, where it could be two. The field says how to write it.

Where the names of months and days come from:

1. Nineteen texts for each app to translate.
2. **The browser**, which has them for each language (`Intl`).

What a page in between does in the picker's dialog:

1. A link in a new tab, as it was.
2. An API with which an app says that a page may stand there.
3. **It stands there when it is a page with no app around it** (`layout.Auth`), which is what
   such pages are.

## Decision

Option 3 for the field, 3 for a date that could be two, 2 for the names, 3 for the page in
between.

- `<ui-calendar>` holds the `date` input. The script makes it a text input that shows and sends
  `2006-01-02`, so no handler changes. Without the script it is the browser's, and it stays
  the browser's where the pointer is a finger: a phone's own is made for that.
- Typing: any marks between the numbers, digits of any script, a month's name whole or begun,
  the year whole and first or last. Leaving the field writes it as the page does. A text
  that isn't one day is refused when the field is left, and before the form is sent.
- The calendar opens with a press on the field, and Down goes into it. The arrows, Home, End,
  Page Up and Down, and with Shift a year. The month and the year are selects: a birth year
  is two presses away. Six weeks always, so nothing moves under the pointer.
- `min` and `max` of the field's rules bound the days, the years and Today.
- A date with a time is still the browser's (`datetime-local`): its text has the layout that the
  app declared.
- In the picker's dialog an answer with `HX-Redirect` is followed there. A page with
  `ui-auth-body` stands in place of the add form, which waits, hidden, as it was. From there
  the answers lead on: to the next such page; to the save, which chooses the record as any
  save does; to the add form with what was refused; or back to the address where it all
  began, and the add form is sent again. Any other page is offered in a new tab, as before.
- That page's requests have an `HX-Target` that begins `ui-picker-step-`. `Reply` takes one for
  the picker's only with `Choose`, so what the page itself answers, such as "a code was
  sent", stays its own.

## Consequences

- No exported name is new. Tests that compare HTML see `<ui-calendar>` around a date input.
- A browser test that types into a date input types `2026-12-27`, and not the browser's order.
- An app that keeps a request while it asks for a code, and sends it again after, passes on
  `HX-Request` and `HX-Target` of the request that brought the code. Without the second the
  record is saved and not chosen, and the dialog offers its page in a new tab.
- A browser that doesn't know when a region's week begins starts it on Monday.
- Months have the names of the browser's `Intl` for the page's `lang`. A language that it has no
  names for shows the browser's own.
