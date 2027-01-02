# ADR 0031: What shows while an answer is on its way

| | |
|---|---|
| Status | Accepted |
| Date | 2027-01-02 |
| Roadmap item | None: amendment A40, [#136](https://github.com/epistemer/ui/issues/136) |
| Deciders | epistemer: the design, and that there is no API. Claude, under the ownership terms, the rest |

## Context

A page that htmx brings, a dialog's first request and an action showed nothing while they waited.
A table dimmed, and a button had a ring where an app wrote `.Busy()`, which disabled it, so it lost
the focus. htmx's own answer is a class on an element that each page has to place and name.

## Decisions

- **Nothing to declare, and no name.** ui draws the buttons and the page, so it knows what was
  pressed. An app that had to ask for a sign would forget it on some pages.
- **One wait has one sign, where the person looks:** a ring on the button that was pressed, or else
  a bar along the top of the page. Tables and remote selects keep their own.
- **Only what somebody did.** A request whose `triggeringEvent` is a press, a submit, a change or a
  key shows; one that the page makes by itself, such as a list that loads on, doesn't.
- **After 300 ms.** Most answers are there by then, and a sign that flashes is worse than none.
- **The end is the request's `loadend`,** and not one of htmx's events. It comes once, after an
  answer, a failure, a timeout and an abort alike, also when the element that asked has left the page.
- **A wait goes on into the next page.** An answer with `HX-Redirect` hands its wait over, with the
  moment when it began, so the ring neither goes nor starts again.
- **Pages that the browser loads, by the Navigation API.** It says when one begins and when the
  person stops it, and nothing when the answer is a file or has no content: checked in Chrome. So
  the sign ends after 10 seconds there. A browser without the API shows its own sign alone.
- **The button isn't disabled.** A second press is dropped before htmx hears of it, so the button
  keeps the focus and says `aria-busy`.
- **The bar is `:root::before`,** drawn by CSS for `<html data-ui-loading>`. No page has an element
  more, htmx's swap of the body doesn't touch it, and the CSP has nothing to refuse. It lies under
  an open dialog, whose buttons have rings.
- **`Busy` stays, for a form written by hand.** Its answer may be a file, which only its author knows.
  Where the browser says when somebody presses Stop, its wait may take a minute.
- **One page at a time, and nothing waits without an end.** A page load takes over a wait only if a
  submit or an answer leads to it. What begins another one ends all that waited for the one before.
  A lock with no end was tried, and three rare orders of events left a form locked for good.

## Consequences

- The script's budget is 37 KB, 1 KB more, as the design allowed.
- The shells have one more element, the status line `#ui-loading`. Tests that compare whole pages
  see it, and `hx-disabled-elt` is gone from a Busy button.
- A file that a plain link answers with, without `download` on it, has the bar for up to 10 seconds.
- It was run in Chrome. Firefox, Safari and a screen reader haven't been looked at.
