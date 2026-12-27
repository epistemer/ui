# ADR 0025: What is typed in a form stays

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-27 |
| Roadmap item | None: amendment A33 |
| Deciders | Claude, under the ownership terms; epistemer named the faults |

## Context

A browser's own inputs lose what somebody put in them, and say nothing: a second look
for one more file replaces the first ones, a plain click in a select of several forgets
the other choices, the wheel over a focused number changes it while the page is what
somebody scrolls, text past `maxlength` is cut as it is pasted, and a number or a date
that the browser can't read is sent as nothing. ui rendered those inputs and left them as
they are.

The other half is a refused form. The browser's own messages are in its language and
not the page's, so ui's forms are `novalidate`, and a wrong value was only answered after
a round trip, at the top of a page whose first error could be out of sight.

## Options

1. **An option for each** on `inputs.Field`. Each app would have to know of the loss to
   ask for its cure, and no app wants the loss.
2. **Widgets of ui's own** in place of the browser's (a number box, a file list). Each is
   a keyboard, a screen reader's story and a phone's keyboard to do again.
3. **The browser's inputs, with the loss taken out**: by markup where that does it
   (checkboxes in place of a multiple select, `step="any"`), and by one script that
   listens on the document.

For the words of a check before the submit:

1. The browser's (`validationMessage`): its language, and not the server's rule.
2. A catalogue in the script: a second place for each text, against ADR 0005.
3. The field carries the server's own errors for what the browser can tell, translated
   as it is rendered.

## Decision

Option 3 of each.

- `theme/js/forms.js` holds the rules for what is typed, and `upload.js` those for files.
- `forms/rule` gives, beside the HTML attribute that a rule implies, the error that its
  check reports, `Err`'s own included; so the two can't differ. It reaches `inputs`
  through `internal/formhook` and is in the control's `data-ui-texts`.
- The script never decides that a value is wrong for good: it says what the server would,
  when a field that was changed is left. A change takes the message and the red away
  again, the server's too, and the next submit decides. Two things hold a submit back,
  as both would lose something: a value that the browser can't read, and a file that
  failed its check.
- A refused form opens with how many fields are wrong and a link to each, and the focus
  is there, by `autofocus`, so it needs no script.
- A test for each way of losing something, in `internal/jstest/kept_test.go`.

## Consequences

- A field with a rule or `Required` carries its texts, about 60 to 250 bytes before
  compression, much the same from field to field.
- The script's lines that are only a comment are no longer served: they were a third of
  it. Its budget stays 36 KiB, and it is at 27.
- A rule from `rule.New` has no HTML attribute, so only the server checks it, as before.
- An app that styled `select[multiple]` finds checkboxes. A test that posts to the route
  sees no difference: the names and values are the same.
