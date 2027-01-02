# Status log

Newest entry first. Each working session adds one: what landed, decisions
taken for epistemer, what's next, and what's waiting on epistemer.

## 2027-01-02: what somebody pressed shows while it is on its way (A40)

- **Landed on a branch,** on top of A39: `loading.js`, which takes the place of `once.js`; the bar
  and the ring in CSS; the status line `#ui-loading`
  ([#136](https://github.com/epistemer/ui/issues/136),
  [ADR 0031](adr/0031-what-shows-while-it-waits.md)). epistemer locked the design today: no API.
- **Decided by Claude while building:** a button isn't made `aria-disabled`, as the trial had it, since a second
  press is dropped anyway and `aria-busy` says enough; an icon-only button has the ring in place
  of its icon, so it keeps its width; the plus of a picker has the ring too; a link that looks like
  a button and leads to a page has the bar; behind a `Busy` button the
  wait may take a minute, where the browser says that the person stopped it.
- **How it is checked:** `TestActs` has a server that takes 1.5 seconds, and goes through a page that
  htmx brings, back to one, a dialog from a button and from a menu, its form, an action, one that
  fails, one that leads on, an export, a table, and a page and a form that the browser loads. Each
  shows nothing at once, then its one sign, then nothing. `TestAWaitShows` has the rest.
- **The other model family read it** and found four faults that hold a merge, all true:
  - *The plus of a picker could open two dialogs.* The picker kept its own lock in `aria-busy`, which
    the script takes away with the ring. Nobody looked at who else writes that attribute. The lock
    is the picker's own now, and the ring stays until something shows.
  - *Behind `Busy`, a form could be locked for good* in a browser without the Navigation API, since nothing
    says there that the person pressed Stop. It has the 10 seconds there, and a row's Save isn't `Busy` any more.
  - *A press on something else had the sign of the press before it.* A page load took over any wait that
    was there. Only one that a submit or an answer leads to does now.
  - *A press before the page's last picture lost its sign,* with the first `pageshow` (A39 has the same mend).
  And two smaller ones: a question was asked again of a button that waits, and a row's action had no
  sign while its table dimmed. The tests had each part by itself, and not one after another.
  Its second look found three more ways to lock a `Busy` form for good: a file, another form or a
  link to a mail while its page is on its way. Each came from one thing, that the lock had no end and only
  some events took it away. Now there is one page at a time: what begins another ends all that
  waited for the one before. And nothing waits without an end: a `Busy` form is free after a minute.
  The third look found that this freed too much: a `Busy` form that htmx sends was held by the same
  list, so what ended the wait for a page let it be sent twice while its answer was still to come. Two
  different things were in one list. It has one of its own now, which only the answer ends.
- **Not looked at:** Firefox, Safari, and a screen reader.
- **The script's budget:** 37,743 of 37,888 bytes; the limit went up by 1 KB, as the design allowed.
- **Next:** it goes out with `v0.17.0`, which has A38 to A41.

## 2027-01-02: a header with many actions, and the bar on a phone

- **Landed on a branch:** the changelog has the two mends. No exported name is new or changed.
- **The faults, how they got in:**
  - *A page's title squeezed to nothing beside its actions:* the header was a grid that gave the
    actions all the width they asked for, and the title the rest. Every story and the measured page
    had two actions at most, and the title's track may be 0 wide, so nothing ran over an edge.
  - *The bar's parts over each other on a phone:* A32 let the search shrink to nothing so that the
    bar holds, and the rest can't shrink. `TestLooks` had a search, one icon and one avatar in the
    bar, which fit; an app has a language, a help button and an account's name too.
- **What catches them now:** the measured page has five actions, a language and an account with its
  name, and `TestLooks` checks that no two parts of the bar share a place, that none is outside of
  it, and that the title has its 240 px, at four widths and in both directions.
- **The other model family read it** and found one fault that holds a merge, mended: the first rule
  made every button with an icon that icon alone, so a menu with a chevron was a chevron without a
  name. Only the locale menu and a button with an avatar lose their text now. Smaller ones, mended
  too: the search's input is all over its icon, so a tap opens it without the script. The next look
  found that the rule for it took in the fields of the search's dialog, which stands inside the search:
  a field there lost its place and its text once the focus left the dialog. The rule names the
  search's own input now, and `TestLooks` puts a field in that dialog.
- **Next:** it goes out with `v0.17.0` and `nav/v0.2.0`, which have A38, A39 and A41 too.

## 2027-01-02: a saved login stays out of other people's fields (A41)

- **Landed on a branch,** from `main`.
- **The fault:** an app's page asks for a service's account and its key. Chrome filled in the
  reader's own email and password for the app, and the save stored them as the service's. It
  did so though the form said `autocomplete="off"`. A form for a new member, with a phone and
  a password typed twice, got the reader's email as the phone and their password in the first field.
- **How it got in:** the contract of the inputs (D6, 2026-11-22) says of a password field that
  its value is never written and that a button reveals it. What a browser may write in it is in no
  design, contract or review. An app that thought of it wrote the one word that the HTML standard has for
  it, `off`, and browsers have not gone by that for passwords for years.
- **Why nothing caught it:** the tests read HTML, where `off` looks right. The browser tests
  start with an empty profile, and nobody has a login saved in one.
- **What catches it now:** `TestASavedLoginStaysOut` saves a made-up login in a profile of its own and
  opens four forms. The first two have to be filled in, so that an empty one means something.
  Run on GitHub with each half of the mend taken out, it failed three times of three, on the form that the half is
  for; with both it passed three of three.
- **What Chrome 159 does,** seen with 27 forms: it goes by a password field and the nearest text field
  before it, whatever they are called; `off` on the form or on each input changes nothing;
  `new-password` on the password alone keeps both empty. A sign-in form with `new-password` isn't filled
  in any more, so it can't be the word for every password. A form without a password field got
  nothing.
- **Decided by Claude:** no new name. What a form says already, `off` or `SameAs`, is enough to keep the
  browser out.
- **Not looked at:** other browsers, and other password managers. `new-password` is the standard's
  word for it in each. Chrome may still offer to save the key that somebody types.
- **The other model family read it** and found that `off` given as `templ.KV` or `*string` was on the
  form and not on its passwords: the mend asked for a `string`, and templ writes three kinds of
  it. It goes by what templ writes now, and the test has each. A field in `Before` was outside of it
  too.
- **Waiting on epistemer:** whether a password field is left alone unless it says that it is the
  reader's own. A form that forgets `off` is filled in until then. That needs a new name, for a
  sign-in form to say it.

## 2027-01-02: two presses are one request (A39)

- **Landed on a branch,** on top of A38.
- **The fault:** somebody who presses an action twice sent it twice, the second as soon as the
  first was answered. A dialog's action asked for its form twice, and the second answer put an empty
  form over what was typed. Seen in Chrome, with answers that take a second.
- **How it got in:** htmx's rule for an element that is pressed again while it waits is to keep
  the last press and send it afterwards. The first draft of actions (D7) took htmx's rule without
  saying so, in no design, contract or review. `Busy` (A11) came for a form that is sent twice, for a
  button that an app writes by hand: nobody asked what the buttons do that ui draws itself, and
  they never had it.
- **Why nothing caught it:** every test presses once, and the test servers answer in a
  millisecond, so there was no time for a second press. The Go tests compare the attributes
  that are there, and none was wrong: one was missing.
- **What catches it now:** `TestActs` has a server that takes 400 ms and counts. It presses each kind
  twice: an action, one that fails, one that leads on, a dialog's action and its form, a picker's
  add form and a page's form. It failed before the mend. It also presses again after an
  answer, a failure and an abort, which has to send. `TestWhatIsSentIsSentOnce` has what a browser
  test can't wait for.
- **Decided by Claude:** the second press is dropped, and not said; a page that the browser loads
  holds its form for 10 seconds at most, because a browser doesn't tell a script that an answer was a
  file; an export isn't held.
- **The other model family read it** and found four faults that hold a merge, all true:
  - *A page's form on a boosted body still went twice* where the first answer fails. I had looked at
    the forms that say `hx-post`, and a boosted one doesn't: the page's body makes it htmx's. Each POST form
    has the attribute now, so a picker no longer adds it, and `TestActs` has a boosted page.
  - *The star and the editor of `ui/nav` too.* I searched ui's own folders, and not the module beside them.
  - *Two quick presses could both pass,* since a form was held a task later, and a browser may have the
    next press ready before that. It is held at once now, and let go if an app's script took it.
    The unit test ran the timers after each press, so it never had two in a row.
  - *An `HX-Refresh: false` held the button,* though htmx doesn't load the page for it. The test
    gave the header a value that no server sends.
  Its second look found that the mend of the quick presses went too far: an app's own script that takes a
  submit, and sends the form again at once, lost it, since ui heard the submit first and let go a task
  later. ui listens on the window now, after every listener of the page. The tests had such a
  script, and not one that is that quick.
  The look at A40 found one more here: *a press before the page's last picture was let go*, since the
  first `pageshow` comes only then. Only one from the back-forward cache counts now.
- **One more, found by the test of A40 in Chrome:** after a file was downloaded, an action that
  leads on wasn't held. For the browser the file's page is still to come, so the next page that it loads
  first fails the old one (`navigateerror`), which reads like somebody pressing Stop. Each
  test began on a page where nothing had been downloaded. What is held is let go a task later now, and
  not when another page is why.
- **The script's budget:** 36,675 of 36,864 bytes.
- **Next:** it goes out with `v0.17.0` and `nav/v0.2.0`.

## 2027-01-02: a menu that admins arrange (A38)

- **Landed on a branch,** on top of A37: `nav.Arrange` and its three pages, `ui/nav/saved`, the
  setting `nav.menu`, `icons.Named` ([#132](https://github.com/epistemer/ui/issues/132)). The
  interface is the one that epistemer locked today.
- **To tag once this is on main,** all three on its one commit: `v0.17.0`, `nav/v0.2.0` and
  `nav/navschema/v0.2.0`.
- **Decided by Claude:** buttons and no dragging; a menu that is saved as it began isn't saved; a
  page that the admin may not open can be placed; a section that the app declared has its own name.
- **Looked at in Chrome,** wide and on a phone, left to right and right to left. Seen there and
  mended: a button stood lower than its field, and one with a long text went past a phone's edge.
  `TestActs` looks at both the edge and the focus after each press.
- **The other model family read it** and found five faults under those that hold a merge. Four
  were true and are mended, each with a test that fails without its mend:
  - *A name of nothing but spaces stopped every page,* the editor's too. The editor's form took
    spaces off a name, so none could come from it, and only a request made by hand could send one.
    The rule stood in the form and not where the menu is read.
  - *A menu had no most,* so one that was nested 1,000 deep would have been drawn on each page with
    the work of a million. Tests had menus as somebody arranges them. The mend looked at the menu
    after a press that went well, and not after one that was refused for another reason: the
    second look found that the page could then hold a menu that no press could send. Every answer
    of the editor goes the same way now.
  - *A section could have a page's key,* and the page was nowhere then, not even among those that
    can be added. Pages and sections are in one list of what the app declares, and three places
    looked a line up in it without asking which of the two it found. The first mend refused such a
    menu, for the pages of the app's own menu alone: the second look found that it left all others
    out, and shut the editor where a menu like that was kept already. The editor gives the section
    another key now. That key may be longer, and the third look found that it took a menu of nearly
    60,000 bytes past what can be read, so the editor was shut again. What is read and what may grow
    were one number; the first is 64,000 now, which 500 longer keys fit in.
  - *A session that ended took the editor off the page,* with all that was arranged: the answer was
    a sign-in page, and htmx put its empty part in the editor's place. ui's own pickers ask for
    `hx-expect`; the editor didn't.
  - Not taken: a write of `nav.menu` by another way than `Save`, in the moment between its look and
    its write. cfgx has no write that asks for the value before, and its history keeps what was
    there. The interface says to leave the setting to `Save`.
  - Smaller ones: an icon offered for a page that has no line yet; a section whose name is too long
    couldn't be removed; a menu that an app begins with an empty section in was saved as arranged;
    a page that fails to draw is an error and not half a page.
- **Next:** the tags.

## 2027-01-02: a side menu made of routes (A37)

- **Landed on a branch:** `ui/nav` and `ui/nav/navschema`, `NavSectionSpec.Icon`, a section in a
  section, and `visits.js` ([#131](https://github.com/epistemer/ui/issues/131)). epistemer locked
  the interface today.
- **To tag once this is on main,** all three on its one commit: `v0.16.0`, `nav/v0.1.0` and
  `nav/navschema/v0.1.0`. Each `go.mod` already requires the other two's versions.
- **Decided by epistemer:** a visit is a POST of ui's script, and not written while the menu is
  drawn: a GET writes nothing, with no exception.
- **Decided by Claude:** a source that fails is logged and its record goes by its id; a hidden
  bookmark takes no place of the most that a person keeps; the star says what it asks for, so a
  press that is sent twice changes nothing; a line between what a person keeps and the app's
  entries, since without it the first of them looked like one of the recent pages.
- **Looked at in Chrome,** wide and on a phone, left to right and right to left: `nav`'s `TestActs`
  goes through it, and `TestShots` writes pictures where `UI_SHOTS` says.
- **The script's budget:** 36,306 of 36,864 bytes.
- **The other model family read it** and found three faults that hold a merge, all mended, each
  with a test that fails without its mend:
  - *One page could be two bookmarks.* What the address held was kept as it was typed, so
    `/orders/03` was kept beside `/orders/3`, and its star could never take it away. handlers'
    `Table.Link` writes a parameter one way, and only the link was taken from it, not the
    place. Every test typed the address as a builder writes it.
  - *`Labels` didn't ask the gate about its source,* so who may open a record's page and not the
    list read the record's name there. `ui/palette` asks; the two weren't compared.
  - *Names were kept without a most,* and a page whose record isn't there could be bookmarked, so
    one account could fill the memory within a minute. Limits were thought of for what is kept
    in the file, and not for what is kept in memory.
  - Smaller ones: the message told how many bookmarks there are and not how many there can be, a
    star where none can be kept, and a visit told for a page that was refused.
  - In the mends, its second look found that the page shown was held against the request's gate and
    not against that of what is drawn. An app that writes a refused page's error has set no gate on
    the request yet, so it would have stopped there. The test gave both.
  - Not taken: a source that fails is still asked once a minute and not with each page, since one
    that is slow to fail would hold up every page.
- **Next:** the tags, and then what an admin arranges
  ([#132](https://github.com/epistemer/ui/issues/132)).

## 2026-12-28: v0.15.0, after a look at A32 to A36

- **To tag once this is on main:** `v0.15.0`, with A32 to A36. The other model family read
  all five, and what was true is mended here.
- **The faults, how they got in:**
  - *A file that was chosen before the script ran, or that the browser put back with the page, was
    sent and not listed,* and the next choice dropped it. The script keeps what a field holds
    since A33, and began to count at the first choice that it heard. Each test starts with an
    empty field.
  - *A menu opened with the other mouse button held a field's message back,* since a message waits
    for a press to end and that one ends in the menu. The rule said "a press" and meant a click.
  - *An added row's first field counted as typed in,* and could turn red when it was left. The list
    sends an `input` event for the conditions, from long before A33 took one for typing.
  - *A reset left the messages of the values that it took away,* and one that the app stopped
    emptied the script's own list of files.
  - *A bound with seconds called each whole minute wrong:* the browser counts a minute from `min`.
    Harmless until A33 said aloud what the browser finds.
  - *A pattern called a text with a space at its end wrong,* which the server trims first.
  - *Two parts of a card stuck to each other* where a part's own rule has a margin of 0: the space
    of A32 stood in a layer below. `TestLooks` had none of those parts in a card.
  - *A refused form's link to a toggle led to its select,* which nobody sees.
  - *A date with one word too many was read by its first word,* and `27th Dec 2026` by none.
- **What catches them now:** a test for each in `internal/jstest`, which failed before; `TestActs`
  sends a file from a picker's add form, and `TestLooks` has such a card.
- **Looked at, and not so:** a file in a picker's add form does go along with the save: htmx reads
  the form's own `enctype`. `TestActs` shows it.
- **Next:** what can wait is in an issue.

## 2026-12-27: the navigation's sections stay as they were left (A36)

- **Landed on a branch,** on top of A35: the changelog has the list. epistemer asked for
  sections of the side menu that can be closed.
- **The faults, how they got in:**
  - *A section forgot what somebody opened:* `Collapsible` came with A11 as the browser's
    own `<details>`, taken for done because it opens and closes. The question was what one
    page does, and a navigation is on all of them. The list of decisions (V17) even has "a
    column of icons, which needs a stored state" as something not taken.
  - *A closed section hid the numbers in it:* A31 puts them on entries, and was tried with an
    app that has no collapsible section.
  - *A drawer with no focus:* it took the first link, and a link in a closed `<details>` can't
    have it. No test had a drawer with one.
- **What catches them now:** `TestActs` goes through such an app: a first visit, a press, pages
  that htmx brings, the way back, a page loaded anew, a closed section with something that
  waits, right to left, and the drawer. The page comes in two pieces, and each state that a
  section is drawn in is noted, so one that jumps fails. `TestSectionsStayAsTheyWereLeft` has
  the rest: no storage, another tab's, one that isn't ours.
- **Mended on the way,** from A33: a refused form's link to a field with several choices led nowhere
  when there was no choice yet. The id stands on the first box, and each test had one. An app's
  test of a page of a new installation found it; `TestARefusedFormSaysWhatIsWrong` has none
  to choose from too.
- **Decided by Claude:** the browser's storage and not a cookie; a script that runs before the
  page; the page's own section can be closed, and is open again with the next page; the mark
  has no number.
- **Next:** a look by the other model family over A32 to A36, then a release.

## 2026-12-27: a calendar of ui's own, and a code asked for in the dialog (A35)

- **Landed on a branch,** on top of A34: the changelog has the list. epistemer asked for the
  calendar: the page's language, typing, the keyboard and a jump to a year.
- **The faults, how they got in:**
  - *A date in another order than the page's:* the date input was taken for the browser's
    business, and each test read its value, which is 2006-01-02 in every browser. What is
    shown isn't in the HTML or the value, so no test could see it.
  - *A code in a new tab, and the record to be searched for:* A34 made sure that neither form
    was lost, and stopped there. What somebody was doing, adding a record to choose it,
    wasn't finished.
  - *A search in the bar on a phone that showed a sliver of its placeholder:* A32 gave it what the
    bar leaves, and `TestLooks` measured that it fits, not that anything can be read in it.
- **What catches them now:** `TestActs` has a page of dates: typed, chosen with the keyboard and
  the pointer, out of bounds, unreadable, and in a language that is read from the right. Its picker's
  page goes through a wrong code, a code that is sent again, a save that is refused after
  the code, and one that has to be sent again. `TestReadDate` has what a text means, day or none.
- **Found by them in this very change:** a button on the page in between, pressed at once, left the
  page: only its forms had been given to htmx.
- **Decided by Claude:** a date that could be two is refused; a phone keeps its own calendar; a
  date with a time stays the browser's.
- **Next:** a look by the other model family over A32 to A35, then a release.

## 2026-12-27: forms in twos, pictures, and adding from a picker (A34)

- **Landed on a branch,** on top of A33: the changelog has the list. epistemer said which
  inputs have a row of their own, and locked the two new names, `Field.Add` and
  `Reply.Choose`, before they were built.
- **The faults, how they got in:**
  - *No preview of a chosen picture:* there was one, `Previews()`, and it was opt-in since it
    needed `blob:` in an app's CSP. No app opted in, and nothing told one that it could. The
    decision (R17) weighed two ways to use an `<img>`, and never asked whether an address
    is needed at all.
  - *A saved file's name three times over:* the checkbox's label, the link and the script's
    button each needed the name for a screen reader, and each was written to be read alone.
  - *One column on any screen:* the form's layout was "as it comes", which nobody decided.
  - *No icon in the tab:* `Head` was written for what ui itself loads.
- **Why nothing caught them:** the tests ask whether a page is right, and it was. They had no
  way to see that a page is poor: half empty, or a choice between two photographs by
  their file names.
- **What catches them now:** `TestEveryKindSaysWhetherItTakesTheRow` goes over all kinds, so a
  new one can't be added without choosing. `TestLooks` measures each form: what shares a
  row, what has it, that labels and inputs are level. `TestActs` is new: a page from a
  server of its own, under a CSP that allows only that server, on which CI's browser chooses,
  pastes and enlarges pictures, and adds a record from its picker.
- **Found by them in this very change:** a checkbox stood 2 px above the middle of the input
  beside it. Saving in the picker's dialog left the page: `hx-post` was set after htmx had
  looked at the form. The tests with the fake DOM passed, since the fake htmx in them read
  the attribute whenever it was asked. And `TestActs` itself said "ok" with choosing taken out:
  the page had been left, and the one it went to reported. Now only the page under test does.
- **Decided by Claude:** the width from which a form has two columns; 160 px; an odd short
  field leaves its half empty; the icon comes from the brand.
- **Not in it:** a calendar of ui's own, in the page's language: the browser's follows the
  browser's. It is the next piece.
- **Next:** a look by the other model family over A32, A33 and A34, then a release.

## 2026-12-27: what is typed in a form stays (A33)

- **Landed on a branch:** the changelog has the list. No exported name is new or changed,
  and no app declares anything.
- **The faults, how they got in:**
  - *Files, several choices, the wheel, a cut paste, a date half typed:* each is what a
    browser's own input does. The contract said which element a kind renders, and nobody
    asked what that element does with what is already in it. ui took over the
    browser's words with `novalidate` and put nothing in their place before the submit.
  - *A refused form that opens at its top with the first error out of sight:* A17 put the
    errors beside their fields and a test held that nothing stands above. It was right for
    the form it had, of one field.
  - *A hidden field's error shown nowhere:* the hidden input has no place for one.
  - *An upload's red edge:* its dashed border is in a later layer than the rule that marks
    an error, so it won.
- **Why nothing caught them:** the tests render a form, post it and read the answer. Losing
  something takes a second act: another choice, a click, a scroll, a paste. No test did
  two things to one field, and the fake DOM for the scripts was written anew for each
  test, so a new one was dear.
- **What catches them now:** `internal/jstest/kept_test.go` has a test for each way of
  losing something, over one small document (`dom_test.go`) that has events, files and
  a tree, and each fails without its fix. `TestLooks` has a refused form with choices and
  lists among its parts, and measures labels and that no control is wider than its field.
  It found two faults of this very change: legends that touched their inputs, and inputs of a
  row that lay over each other.
- **Seen in a browser** by hand on 2026-12-27: light and dark, both directions, three
  widths. The wheel, a paste and a file dialog were only tried in the fake DOM: the browser
  that was at hand can't make those events.
- **Decided by Claude:** 12 choices without a search; the last tenth of a length, or 10
  characters, as "near"; one file replaces one file.
- **Next:** a look by the other model family over A32 and A33, then a release.

## 2026-12-27: how a page looks when its parts stand together (A32)

- **Landed on a branch:** the space between a page's parts, one height for controls, icons
  inside their inputs, one corner and inset for cards and tables, a search that says
  where it looks, heads that show they sort, no menu of one link, and the small faults that
  the changelog lists. No exported name is new or changed, and no app declares anything.
- **The faults, how they got in:**
  - *Parts edge to edge.* Each component leaves the space around itself to the page, as it
    should, and the shell never set one. The stories show a component alone. The toy
    shop's list has two tables that touched, and it was only ever read as HTML.
  - *A button of 35 px beside an input of 40.* ADR 0004 gave a button's `2.5em` as the
    example of a length to write. Its text is smaller, so the same number is another height.
    The CSS check refused `rem` outside a media query and let `em` through, so `em` is what
    every height was written in.
  - *Icons beside their inputs.* The list's search, the password and the remote select were
    three rows of an icon or a button and an input, and only the palette drew one box around
    both, after an app reported it. That fix wasn't carried to the other three.
  - *A card's text and a table's at different edges, a border's `1px` written 34 times beside
    `--ui-border-width`:* each file chose its own number, and no test compared two.
  - *The heads to sort by, one a line above a phone's cards (A30, not released):* the rule
    that takes the table apart had a class in its `:is()`, which gave its weight to every
    element in it, so the rules that lay the rows out lost. `TestCardsRowsAreFlex`.
- **Why nothing caught them:** every test read HTML or one CSS rule, and each was as
  somebody meant it. The page only goes wrong once a browser has laid the rules out.
- **What catches them now:** `TestLooks` ([ADR 0024](adr/0024-space-and-measuring.md))
  measures a page with every pair of parts in a browser: it finds over 60 kinds of fault in
  the CSS before this change, at each of three widths and both directions, and none after. The CSS check
  refuses a height in the font's size, with a list of the 13 marks that may have one and why, a
  literal border width, and a token that doesn't exist.
- **Measured in a browser** by hand on 2026-12-27, before and after, since CI's minutes are
  out until January: the first run of `TestLooks` there is still to come.
- **Decided by Claude:** 24 px and 16; an enum without a tone as text; Cancel in a dialog's
  form closes the dialog, whether the page's form has one or not; the script's lines that
  are only a comment are no longer served, so its budget stays (neozp D12).
- **Next:** the inputs that lose what was typed (A33).

## 2026-12-27: v0.14.0

- **To tag once this is on main:** `v0.14.0`, with A28 to A31. The second looks at all four
  found nothing that holds. models is at its tag v0.9.0. `palette` and
  `theme/themeschema` have nothing new, so they keep theirs.

## 2026-12-27: how much waits, after its review (A31)

- **Found by the review of A31 (#110),** proved with failing tests, then fixed; not
  released: somebody who signed in on the tab of another person saw that person's
  numbers until they were old. The script kept them in the tab's storage and beside
  it, for a tab without one. Cleared storage left the copy, and an answer that came
  after the sign-out put both back.
- **How it got in:** the copy was meant for a tab without storage, and was used for any
  that had nothing stored. Who looks was asked of the server only.
- **Why nothing caught it:** the fake DOM ran the script anew for each page, and a
  boosted page doesn't. The tests run it once over several pages now.
- **Also from the review:** a change of language while an answer is on its way; the
  history's pages; a moving pointer reads no storage; an entry with no address is left
  out; the number can be seen on the entry of the page that is open.
- **Next:** a second look, then a release.

## 2026-12-27: what a dialog action opens, after its review (A28)

- **Found by the review of A28 (#107),** each proved with a failing test, then fixed.
  Two weren't released:
  - on a boosted page a 409 went out as it was, and htmx showed nothing;
  - in the dialog every status from 400 went out as 422: a 413 then lost the files
    that the upload keeps, a 401 hid that the session had ended, and a 500 looked
    like the user's mistake;
  - a link inside a dialog's form took the form's `hx-target`: on a boosted body the
    page it leads to was put in the dialog, and what was typed was gone. That is as
    old as `InDialog`.
- **How they got in:** the refusals were read as "what the dialog shows" and not as
  "what htmx shows", so the boosted page and the statuses that scripts wait for
  weren't asked about. htmx's attributes hold for all that is inside an element, and
  the form set them for itself.
- **Why nothing caught them:** the tests went over 200, 400, 409 and 422, and none
  was for a page that htmx asks for by another way than the dialog. No test had a
  link in a form in the dialog.
- **Now:** `TestDialogOrPage` goes over 401, 403, 413 and 5xx, both ways a page is
  asked for, and a boosted link.
- **For an app:** a golden file of a form in the dialog gets
  `hx-disinherit="hx-target hx-swap"`.
- **Next:** a second look, then v0.14.0 with what stands on it.

## 2026-12-27: a link to a table, after its review (A29)

- **Found by the review of A29 (#108),** each proved with a failing test, then fixed.
  Neither was released:
  - text with space around it went into the link as it was, and the table's field
    trims it, so the page listed the rows of another value;
  - blank text or an infinite number panicked. `Only` is also used for each row, in a
    column's link, so one such row in the database ended the whole page.
- **How they got in:** `Only` was written for a link that a program states once, where
  a panic is found by the first test. `Column.Link` and `FactsOf` had taken links made
  from a row for months, and nobody asked what a row can hold.
- **Why nothing caught them:** the test compares what the link says with what the table
  reads, for values that somebody thought of as good ones. The bad ones had a test of
  their own that wanted the panic.
- **Now:** what the program states wrong panics, and a value that no filter can say
  gives a link with no address. `TestOnlyOfAValueThatNoFilterSays`.
- **Also from the review:** a number of more digits than a `float64` holds and a day of
  a far year are such values; the page number of the other list is left out; a query
  that can't be read panics where it was dropped without a word.
- **Next:** a second look; models v0.9.0, then go.mod names that tag; then v0.14.0.

## 2026-12-27: a page of tables as it was left, after its review (A30)

- **Found by the review of A30 (#109),** each proved with a failing test, then fixed.
  None was released:
  - a form that lists chosen rows (`TableView.Rows`) was taken for a page of tables:
    shown again with an error, it got the rows back that were taken off, so the
    form acted on them;
  - a boosted form that failed left its mark, so the next link of the menu opened a
    page with its old filters; and a form with a control named `method` left none.
- **How it got in:** the script looked for `ui-table`, which both kinds are. The
  mark that tells them apart, `data-ui-own`, was there since `Rows` was added.
- **Why nothing caught it:** the fake DOM had one kind of table. It has both now.
- **Also from the review:** two failures at once say it in one toast; an answer that isn't
  the one that was asked for says so too; a combobox that waits too long says it beside
  itself; the place on the page stays in the address.
- **Next:** a second look, then a release.

## 2026-12-26: how much waits, beside the navigation's entries (A31)

- **Landed on a branch, locked by epistemer the same day:** `AppSpec.Counts`,
  `NavCounts` and `NavCount` in `layout`, and `counts.js`.
- **Decided by Claude:** the numbers are the script's alone, so no page waits for them and
  a page without script has none. The tab keeps them. They are read again only after
  somebody used the page: auth counts any request as use, so a timer would keep a page that
  is left open signed in for ever. A read that fails takes them off without a word.
- **Not taken:** a general part of a page that reads itself again. Each would have to say
  what happens to the focus and to what is typed in it, and a menu needs neither.
- Tested in a fake DOM (`TestHowMuchWaitsInTheNavigation`). **Not seen in a browser yet.**

## 2026-12-26: a page of tables does more by itself (A30)

- **Landed on a branch:** three things that each app had to do, or did without: a page of
  tables opens as it was left (`left.js`), a request that fails says so
  (`failed.js`), and a row is a card on a narrow screen (`table.js`, one media query).
  No exported name is new or changed, and no app declares anything.
- **Decided by Claude:** a link of the menu opens a page afresh; the ways back are
  the breadcrumbs, a form's Cancel and an action's answer. A table of three columns or
  fewer stays one. The names of the columns are put on the cells by the script, so
  a page's HTML doesn't grow with its rows.
- **The bug, how it got in:** the script asks for a table's rows and sends the actions,
  and A11 sets which answers htmx swaps: no 4xx but 422, and no 5xx. Nothing said what
  the reader sees then. **Why nothing caught it:** the tests look at what each answer
  holds, and none at an answer that isn't swapped. `TestAFailedRequestSaysSo` does.
- The scripts are tested in a fake DOM (`internal/jstest`). **The cards and the ways back
  are not seen in a browser yet.**
- **Next:** a look by the other model family, then a release.

## 2026-12-25: a link to a table with its filters set

- **Built (A29):** `Table.Only`, over models' `column.Only` (its A14). Links to a
  narrowed list wrote the table's parameters as text, so a filter that the page
  hasn't, or a value that it doesn't take, was found by whoever followed them.
- **Tried in an app first.** An early form answered a `ui.URL`. The app's gate
  tests found that it had lost its route: the link showed to somebody who may
  not open the page. So the answer has the link's own type.
- **Decided for epistemer:** L1 to L4 of
  [filtered-link-interface.md](filtered-link-interface.md).
- **Next:** a look by the other model family; models v0.9.0, then go.mod names
  that tag; then v0.14.0.

## 2026-12-25: what a dialog action opens, in the dialog or on its page

- **Built (A28):** `components.DialogOrPage`. A handler of a form that opens in
  the action dialog also has a page of its own, and each chose between the two by
  hand: five of them in one app, three in the toy shop. Now it is one call, and a
  `Form` under it knows where it is shown. The toy shop's three use it; on their
  pages they now have a heading and a Cancel link, which they lacked.
- **Decided for epistemer:** the name, and E1 to E4 of
  [dialog-interface.md](dialog-interface.md). Additive, so nothing an app has
  written changes.
- **Next:** a look by the other model family, then v0.14.0.

## 2026-12-23: v0.13.1

- **In it:** A27 (#103), a fix: a form that was read stays on the request. No
  exported name changes.
- Neon's look at it was clean, and what it saw beside it is #104.
- **Next:** the tag `v0.13.1` on the merge commit.

## 2026-12-23: a form that was read stays on the request

- **Fixed:** `forms.FromRequest` read an urlencoded body and left nothing on
  the request. Whatever looked at it later, with `r.ParseForm` or
  `r.PostFormValue`, saw a blank form and no error. A form kept to be sent
  again after a confirmation would come back blank, and one whose fields are
  all optional would go through with none of them. `r.PostForm` holds the form
  now, as `r.MultipartForm` did.
- **How it got in:** the multipart branch keeps its form so that net/http
  removes the files, and nothing said that the other must keep its own. The
  reverse, a form that net/http parsed before ui, was found in D7.2 and has a
  test. **Why nothing caught it:** each test reads a request once.
  `TestFromRequestLeavesTheForm` reads it again with net/http, both kinds.
- **Next:** a look by the other model family, then the tag v0.13.1.

## 2026-12-23: v0.13.0

- **In it:** A22 to A26 (#89, #91, #92, #93, #96) and the pager's size box
  (#101), on models v0.8.0. Each was decided by epistemer on 2026-12-23, or
  approved the day before. Releases need no question of their own: "I never want
  to be asked about neozp releases, just release" (epistemer, 2026-12-23).
- **The nested modules** have no change of their own, so no tag: `palette` stays at
  v0.10.1 and `theme/themeschema` at v0.2.0.
- **Next:** the tag `v0.13.0` on the merge commit.

## 2026-12-23 — The pager's size box

- **Fixed:** the "Rows a page" box cut off "10". How it got in: it was 6
  characters wide, but that width holds the input's padding, border and spin
  buttons too, which left room for about one digit. Why nothing caught it: the
  goldens compare markup, not pixels. It was seen in the browser try of A22. A
  test now ties the box's width to the input's padding. **Not seen in a browser yet.**

## 2026-12-23 — A26: a fact has a name of its own

- **Decided by epistemer:** asked whether a record's page takes `tables.Col` or
  a column type of its own, "Reused but aliased". So `components.FactColumn[R]`
  is an alias of `tables.Column[R]`, and `components.FactCol(c)` what a page
  writes. The two names are Claude's pick.
- `ActionTabs` says that it has no label for a viewer without tabs too (the last
  note of Neon's review of #96).
- **Next:** a look by another model at the new head, then #91, #92, #93 and
  models#33, which #96 stands on.

## 2026-12-22 — A26: a record's page, declared

- **Claude's pick, then waiting on epistemer:** `components.FactsOf`, `Fact`,
  `Facts`, `Section`, `AllowedLink` and `ActionTabs`, with the hook
  `tables.Column.Fact` ([facts-interface.md](facts-interface.md)). Without
  them, a record's page lays out its Card and rows by hand and asks the gate
  itself. It takes a view's columns, not a table, so it isn't what ui#81 turned
  down.
- **Decided for epistemer, overturnable:** F1 to F4 there.
- The toy shop's order has a view of its own now, with the note its list
  never showed. Its page changed: the section has a heading, the actions moved
  to the page's header, and an order with no note shows a dash. Customer,
  status and total are drawn as before.
- The story `components/detail-list` is `components/facts`.
- **Not checked in a browser:** this session had none.
- **Next:** the cross-model review.

## 2026-12-22 — A25: a remote source with a text key (ui#90)

- **Decided by epistemer on 2026-12-23** ("Take text keys"): `remote.New` takes a text column as
  its key, for a `Text` field and a text or array column's filter. W4 had left
  other keys for later.
- A key that is no text in PostgreSQL (invalid UTF-8, a NUL) names no row and
  isn't asked for. A uuid is cast to text in the view: models doesn't say that
  a column is one, and the database refuses text that is no uuid.
- **Fixed in review, both older than A25:**
  - The addresses that `tables` (v0.3.0) and `remote`'s next page (v0.7.0)
    build held the request's path without its escapes, so `%23` or `%3F` in it
    ended the path. How it got in: `r.URL.Path` is decoded, and it was joined
    to a query as if it weren't; `remote` copied `tables`. Why nothing caught
    it: every path in the tests and the shop is plain words, since ids were
    integers. Both now use `links.Local`, tested on every such character, and
    each has a test on its own addresses.
  - A text `Scope` value or a search text that isn't UTF-8, or holds a zero
    byte, reached PostgreSQL, whose refusal is a 500 (v0.7.0). How it got in:
    a text was taken as always fit for the database, and the text key of A25
    checked only itself. Why nothing caught it: the tests' listing is a slice
    of rows, which takes any text. One helper checks all three now, and a test
    fails when such a text reaches the listing.
- **Left, found with it:** a table's own search and text filters, and a form's
  `Text`, still pass such a text on. What a form says of it is a new message
  for the reader, so it isn't part of this fix.

## 2026-12-22 — A24: a filter on an array

- **Landed:** `Filter()` on a hidden column of many values, with models' A12
  ([many-filter-interface.md](many-filter-interface.md)): a remote select for
  ids, a select for an enum. It is for a filter by a record
  that another table links to. The toy shop's orders filter by product.
- **Decided by epistemer on 2026-12-23** ("The feature is welcomed"): it stays in
  ui. M1 to M4 there were decided for him. Such a column is
  never shown, and ids need `Remote`.
- Needs models v0.8.0, which has A12.
- **Not checked in a browser:** this session had none. The control is the
  remote select that other filters use.
- **A test made to fail, in review:** the chip of an enum's array was tested
  with an option whose label is its value, so a chip of the raw value passed.
  The chip was right: it reads the column's options, whatever the kind.
- **Next:** the cross-model review.

## 2026-12-22 — A22: an export that is an action

- **Approved by epistemer** (2026-12-22), and then that the file is saved
  first. **Landed:** `ExportAs`, `ExportItem` and `WriteFile`
  ([export-interface.md](export-interface.md), [ADR
  0023](adr/0023-export-actions.md)); the toy shop's toys export this way.
- **Decided by epistemer on 2026-12-23** ("Keep both"): a table has this or
  `Exportable`, not both; the action has to post, so no `Dialog` before an
  export yet.
- **`WriteCSV` and `WriteFile` share their code**; `WriteCSV`'s tests passed
  unchanged.
- **Fixed in review, before it merged:** the toy shop gave a saved export to
  whoever had its address, and kept each for good; the document didn't say
  that guarding it is the app's; and a PUT or DELETE link was taken, which
  posts to the wrong place without script. How it got in: a random key
  in the address was taken for enough, and the panic checked the action's
  kind but not its method.
  Why nothing caught it: the test asked for the file only as who made it. It
  now asks as others too, and after its time.
- **Not checked in a browser:** this session had none. That the page stays
  when it is led to a file is how browsers treat an attachment.
- **Next:** a try in a browser, before the release that holds it.

## 2026-12-22 — A23: a menu's actions, and a code (ui#90)

- **Decided by epistemer on 2026-12-23** ("Take both"):
  `components.MenuActions` and `elements.Code`.
- An account menu that signs out needed a form of the page's own, since a
  `MenuItem` takes a link or a form's id. `ActionMenu` renders its items with
  `MenuActions` now, so there is one way an action becomes a menu item.
- A code had no element, so a page wrote `<code>` by hand. It is inline only:
  a block of preformatted text is still not offered.
- **Fixed in review, before it merged:** the story of the account menu set a
  gate of its own that allows everything, so it showed links that the page's
  gate refuses, and an app copies stories. How it got in: `Resolve` panics with
  no gate, and the menu brought one instead of taking the page's. Why nothing
  caught it: every story's gate allows everything. A test now gives it one that doesn't.
- **Tests of A17 made to fail:** `Serve`'s missing functions, its rejected
  export and a day's end with no zone were tested in ways that passed without
  the code they were for.
- **Next:** points 1 to 3 of ui#90; point 2 (a filter on a column with
  several values) is A24.

## 2026-12-22 — A link on a column that isn't text, and a QR code's key

- **Fixed:** a cell of a linked integer, number, bool, date, time or enum
  column was a dash. How it got in: the link took the value's `Text`, which
  only a text column fills; why nothing caught it: every linked column in the
  tests, the stories and the shop is a text one. The new test links a column
  of every kind, and fails without the fix (checked).
- **Fixed in review, before it merged:** a date out of range (`infinity`) lost
  its link, an enum or a date with no value was a link holding a dash, and a
  searched text column lost the search's marks in its link. How it got in: the
  link was one case of a list, in the middle of the values' own; why nothing
  caught it: the first test looked for each value in the link, not for the
  same cell as without one, which it does now.
- **Fixed:** the key beside a QR code had no `dir`, and its one-click select
  no Safari prefix. How it got in: both were seen only when `Secret` (A20)
  drew the same kind of value; why nothing caught it: the stories hold a
  left-to-right page's key alone, and no check knows which CSS properties
  Safari still wants a prefix for. The markup is tested now. Not checked in
  Safari.

## 2026-12-22 — A21: text in Markdown

- **Approved by epistemer** (2026-12-22). **Landed:** `elements.Markdown`
  ([markdown-interface.md](markdown-interface.md)). goldmark reads the text
  and ui writes the markup ([ADR 0022](adr/0022-markdown.md)).
- **Decided for epistemer, overturnable:** goldmark in the root module, not a
  nested one: an app that never calls `Markdown` pays 96 KiB and a line in
  its go.mod. Limits on hostile texts, which stock goldmark takes seconds or
  hundreds of megabytes over. Images are links. Headings have no ids.
- **Fixed after A18's review:** the same two faults, words run together
  around `U+2028` and a `lang` of any string. How it got in and why nothing
  caught it: as A18 below says; `Markdown` copied `Prose`'s code for both.
  They share it now.
- **Fixed in review, before it merged:** the limit on a link's address held
  for `[a](/b)` alone, not for a definition or an address in brackets; a wide
  table in a list or a quote was as wide as its words instead of scrolling;
  and four of the hostile texts closed what their names said they left open.
  How it got in: the limit was put where goldmark was slow, though the
  document gives it for every link. Why nothing caught it: its test had one
  way to write a link, and no test measures a page. A test now has every way
  to write one, on both sides of the limit; the table's width is still only
  read from the CSS.
- **Not checked in a browser:** this session had none.
- **Next:** the cross-model review.

## 2026-12-22 — A20: a secret shown one time

- **Approved by epistemer** (2026-12-22). **Landed:** `components.Secret` and
  its `<ui-secret>` script ([secret-interface.md](secret-interface.md)); the
  toy shop's "New store key" shows how a handler treats one.
- **Decided for epistemer, overturnable:** the copy button's name stays the
  same while its word changes, so "Copied" is said once; a spec printed in a
  log shows an address, not the value.
- **Left alone, for `QR(…).Secret`:** its one-click select may do nothing in
  Safari, which needs `-webkit-user-select`, and its `<code>` has no
  `dir="ltr"`. Neither was seen in a browser.
- **Fixed in review, before it merged:** taken out of the page between a copy
  and its announcement, the element wrote "Copied" into itself after it had
  been reset. How it got in: `say` puts its words off by a task, and nobody
  could cancel one; why nothing caught it: the test ran that task before it
  took the element out. It now takes it out first, too.
- **Not checked in a browser:** this session had none. The script is tested in
  `internal/jstest`.
- **Next:** the cross-model review.

## 2026-12-22 — A19: a table's totals

- **Approved by epistemer** (2026-12-22): `Total()` on a column and
  `Totals(sum)` on the page's view. **Landed** as
  [totals-interface.md](totals-interface.md) and [ADR
  0021](adr/0021-totals.md) say; the toy shop's orders total their amount.
- **Decided for epistemer, overturnable:** a forgotten `Totals` panics at
  render; `Foot` holds the row of sums beside its cells, since a custom cell
  is a function of a row; the foot doesn't stick.
- **A trap for the app, written down:** a state is a listing source with the
  page's limit and offset. A query of sums built from it has to clear both.
- **Fixed in review, before it merged:** a null sum, as SQL gives over no
  rows, reached the page's `Amount`, which may not expect one; a total before
  the word "Total" had no name for a screen reader; the shop's refund left
  the total of a list filtered by status as it was, and the shop read its
  rows and their sum at two moments. How it got in: a cell asked its
  functions first and its null was seen only when drawn, harmless while they
  were given rows alone. Why nothing caught it: the null test's `Amount`
  takes any row, and the shop's refund was tested on a list without filters.
  Tests now fail when a null reaches a page's function, and when a leading
  total has no name.
- **Not checked in a browser:** this session had none.
- **Next:** the cross-model review.

## 2026-12-22 — A18: long text

- **Approved by epistemer** (2026-12-22, "Yes, all eight"), on the terms that
  each piece is first checked against what neozp has.
- **Landed:** `elements.Prose` ([pages-interface.md](pages-interface.md)
  §4A), with a story in two languages, and a customer's note on the toy
  shop's order page.
- **Checked against A17:** `Paragraph` doesn't cover it. It takes the page's
  own words as a translation key, in one `<p>`, where line breaks are lost.
  `Prose` draws its paragraphs with `Paragraph`'s own markup and class.
- **Not needed after the check: an amount filter in money.** A view that
  gives the amount as a `numeric` in the currency's own unit has it already:
  a number column's `Filter` is typed as it is shown. Tried on PostgreSQL 16
  through `Bind`, `listing.Build` and pgx, for currencies of 0 to 6 decimal
  places: filter, sort and CSV are exact up to 15 significant digits. The
  filter's ends are a float64, so past that they can be off by the last
  digit; sort and CSV stay exact.
- **Fixed in review, before it merged:** words on both sides of a `U+2028`,
  `U+2029`, `\v` or `U+0085` ran together; `Lang` wrote any string into
  `lang`; `ar-Latn` took Arabic's direction; the toy shop drew an empty row
  for a note of spaces. How it got in: the line ends were those a browser
  posts for typed text, and the code was taken as the app's own locale code,
  though the text and the code are both data somebody else wrote. Why nothing
  caught it: the tests held only text and codes that a careful writer types.
  They now hold every line end Unicode has, and codes that aren't language
  tags.
- **Not checked in a browser:** this session had none.
- **Next:** the cross-model review of these fixes.

## 2026-12-22 — A17: pages without HTML (ui#79)

- **Picked by epistemer** (2026-12-22, "Yes, your way", to ui#79): an app
  holds no HTML, and what ui lacks for that goes into ui.
- **Landed:** `components.Form`, `TableView.Rows`,
  `Table.Serve`/`Rows`/`Empty`, `elements.Paragraph`/`List`, `ui.Zone`
  ([pages-interface.md](pages-interface.md), [ADR
  0020](adr/0020-pages-without-html.md)). The toy shop's pages hold no HTML
  element: its forms and headings are declared.
- **Then picked by epistemer** (2026-12-22, ui#81, "Do 1 & 3 since the detail
  page is assumed to contain more *details* than the table columns"):
  `Table.Serve`, a cell's link that asks the gate, `ui.Zone`. Turned down: a
  record's page from its list's columns.
  Neon's review of #82, before it merged: where the clocks change at midnight,
  a filter's day began an hour off (Havana, Amman). How it got in: `time.Date`
  was taken for the first moment of a day; why nothing caught it: the test's
  zone had no change of the clocks. The test now walks each day by quarter
  hours in seven zones.
- **Decided for epistemer, overturnable:** a form's submit is an action, not
  a label; no preformatted-text element.
- **Fixed:** the search box of a table with nothing searchable. How it got
  in: the tools bar was written for tables that all search; why nothing
  caught it: every table in the stories and the shop has a searchable column.
- **Fixed before it merged:** `elements.List` first took the class `ui-list`,
  which a form's list field has had since A12, so each took on the other's
  spacing. It is `ui-bullets`. How it got in: the name was chosen without
  searching the other stylesheets; why nothing caught it: the CSS checks read
  one declaration at a time and the goldens hold markup, not looks. A check
  now refuses a class with rules of its own in two places.
- **Neon's review of #80, before it merged:** eight findings held, each fixed
  with a test that failed first. A field's error stood above the form as well;
  Enter submitted a form that was unavailable; a replaced row lost its
  checkbox; Enter in the page size did nothing once the Search button was gone;
  `Attrs` could move a dialog's post; `List(nil)` panicked; a missing row label
  showed only once there were rows; one record in two tables gave ids twice.
  Added for the third and the last: `RowsSpec.Row` and `RowID`, overturnable.
  How they got in: the pieces were tested one state at a time (an error of the
  form and of a field together, a row alone, a mouse), and nothing pressed
  Enter. The golden of the form's field error even held the wrong alert, and
  was accepted when it was written.
  A test now has one with none.
- **Not checked in a browser:** this session had none. The markup is covered
  by goldens and the ticking by a script test.
- **Next:** the cross-model review, then tag v0.12.0.
- **Brought together with A18 to A21** (2026-12-22): v0.12.0 holds them all.
  A cell's link asks the gate and its time takes the zone in one place,
  `Column.asSeen`, for a linked column of any kind.

## 2026-12-22 — No Arabic written in the repository

- **Asked by you:** no Arabic letter in the code, and the English written
  beside one goes with it (2026-12-22).
- **Landed:** twelve lines. Tests take text in Arabic letters from
  `internal/testtext`, which makes it from another text. The gallery's locale
  menu names Arabic in English, and its goldens changed with it. The
  byte-order mark of a CSV file is a named constant, with the same bytes.
- **How it got in:** each test that needed text in another script wrote some
  by hand, and nothing looked for it. neozp's `tools/agents/check` has that
  check now.
- **Again, the same day:** the prose and Markdown work, merged meanwhile, had
  brought 20 lines more: two stories' texts, their goldens, the toy shop's note
  and an escape in a test. The stories take theirs from `testtext` too, in
  Hebrew letters, since a golden keeps what a story shows.
- No change to the exported API.

## 2026-12-20 — A table row id with a hyphen

- A base64url id begins with `-` one time in 64:
  `Table.RowID` kept hyphens, the id held `--`, and `components.Menu` refused
  it, so a page with such a row answered 500. `RowID` now escapes a
  hyphen of the key like any other byte. Postmortem: how it got in: the
  escape was written to keep ids readable, and every key of the tests was a
  number or an email; why nothing caught it: no test used a key a person
  didn't choose. The test now has a key that starts and holds hyphens, and
  fails without the fix (checked).
- Next: tag v0.11.1.

## 2026-12-16: project skills for Claude and Gemini (docs and CI only)

- **Asked by you:** "Add skills to the repos" (2026-12-16): the neozp skills
  lived only in `~/.claude/skills` on one computer, so cloud sessions and agy
  never loaded them.
- **Landed:** `.claude/skills/ui/SKILL.md`, brought up to this repository's
  current release, plus neozp's design rules (`.claude/skills/neozp/`,
  vendored from epistemer/neozp); identical copies in `.agents/skills/` for
  agy; `AGENTS.md` with a Skills section, which `CLAUDE.md` and
  `GEMINI.md` import; a `Skills` CI job running neozp's `tools/agents/check`
  (copies identical, the skill changed with the API, release tags listed).
- **Next:** update the skill in the same pull request as any public API
  change.

## 2026-12-14 — CSV export fixes from the cross-model review

- Gemini's review of A16 (checked by Claude) found that `SafeCell` looked at
  the first character only, so `a;=HYPERLINK(...)` became a formula cell
  where the spreadsheet separates on `;`, and that a failure mid-export was
  never logged. Both fixed before v0.11.0 is tagged, with tests written
  first: each part after a `;` or a tab is escaped like a cell, and the
  abort logs with `slog`.
- Decided for epistemer, overturnable: the escape inserts an apostrophe after
  the separator rather than refusing or rewriting the text; logging uses
  `slog`'s default logger (no new option).
- Not changed (minor, from reading): a leading `+` before digits still passes
  as a number; `Column.CSV` runs before the Null check; HEAD runs the export.
- Next: tag v0.11.0 on the merge commit.

## 2026-12-11 — A16: a table as a CSV file (neozp#28)

- Built as an additive amendment, ui's call under neozp D19
  ([export-interface.md](export-interface.md), [ADR 0019](adr/0019-csv-export.md)):
  `Exportable`, `Column.CSV`, `State.Exporting` and `WriteCSV`,
  `View.Export`, rendered as a link under the pager; `CSVWriter` and
  `SafeCell` for lists that aren't ui tables.
- The export answers from the page's own handler (`export.as=csv`), so it
  passes the page's permission check; it pages `List<Type>` a thousand
  rows at a time with `NoTotal`; a failure after the first bytes aborts the
  response.
- Decided for epistemer, each overturnable: UTF-8 with a byte-order mark
  and CRLF; header, enum and boolean words in the reader's language,
  numbers, dates and times in fixed formats; an integer `Amount` needs
  `CSV`.
- The toy shop's orders table exports, tested end to end.
- Next: release in the next minor version.

## 2026-12-11 — A15: `forms.TimeIn` (forms Q7)

- epistemer revised forms Q7 on 2026-12-10: `Date` stays UTC; `Time` takes a
  location when the form is declared, UTC if none. An app whose people all
  work in one zone needs it, since a datetime-local input carries no zone.
- Built as an additive constructor, `TimeIn(name, layout, loc)`: the codec
  parses and formats in `loc`, and a hook gives the field's time rules the
  location for their attribute and message. `Time` calls it with UTC, so
  nothing existing changes. Tests use a fixed zone, not tzdata.
- epistemer locked A15 on 2026-12-11 (neozp D18). Next: release it in
  the next minor version.

## 2026-12-05 — v0.10.1: three bugs from Confab

- Fixed in the stylesheet, each checked in headless Chrome (the catalogue
  and the toy shop; LTR and RTL; the drawer at 500 px) and pinned by a test
  of the rule: the palette's chip inside the bar (the form is the box; the
  script anchors the popup to the form); the select's chevron inset one
  spacing unit; the table scroller isolating its stacking context so sticky
  headers stay under the navigation drawer.
- No amendment: nothing in the contracts changes. The script grew by a few
  bytes (the popup's anchor); the budget test passes.
- Next: v0.10.1 with `palette/v0.10.1`; Confab moves to it.

## 2026-12-02 — A14: neozp D13

- epistemer decided the 19 Ready Decisions on 2026-12-02 (neozp D13); four
  are ui's, and all are additive.
- Built ([d13-interface.md](d13-interface.md)): `Reply.Success`/`Warning`/
  `Error` (F34); `catalog.Variant.Context` and `Locales`, with `catalogtest`
  rendering each (F46); `remote.Source.Label` (F78); `components.QR` with
  `rsc.io/qr` ([ADR 0018](adr/0018-qr-code-encoder.md), F54).
- `ui/remote` sets models' `NoTotal` on both queries (X5), and ui requires
  models v0.6.0, which released it.
- Review [0033](reviews/0033-a14.md) (Gemini 4 Carbon High): six findings, four
  fixed (QR under forced colours, `catalogtest`'s locale checks and its single
  `Context` call, the frame's `lang`), two answered.
- Next: v0.10.0 with `palette/v0.10.0`; Confab moves to it (F34, F46, F78,
  F54's QR).

## 2026-11-30 — A13: neozp D10–D12

- epistemer answered the progress report's questions on 2026-11-30 (neozp
  decisions D10–D12), taking the recommendations on every item.
- Built: `actions.Resolve` panics for a `Danger` or `Confirm` action, other
  than a `Dialog`, bound to a GET link (D9 U1); theme gzips its release
  files once and serves them with `Vary` and an `ETag` per encoding; the
  script's budget is 36 KiB; server-state-interface §2 says a non-POST
  action needs script (H6 dropped, F18).
- Measured: a first visit's script went from 168 kB raw to about 50 kB
  gzipped (ui's modules 32.7 kB, htmz 17.6 kB).
- Next: v0.9.0 with `palette/v0.9.0`; Confab moves to it and closes F18.

## 2026-11-29 — v0.8.0 released

- **Tags:** `v0.8.0` and `palette/v0.8.0`, for amendment A12 alone (F36);
  `theme/themeschema` stays at v0.2.0. Confab moved to it in
  [epistemer/example#4](https://github.com/epistemer/example/pull/4),
  which deleted its request-in-context workaround and closed F36.
- **Against the batching rule:** neozp's roadmap batches amendments, one
  minor release per round of findings. v0.8.0 shipped a single amendment
  hours after v0.7.0; noted by the neozp progress report of 2026-11-29.
- **Waiting on epistemer:** W19 (chips with errors on a rejected table
  state) and the D9 audit's U1 (guard `Danger` and `Confirm` on a GET
  link), both on the neozp board.
- **To watch:** `TestScriptBudget` reads 32,697 of 32,768 bytes gzipped.
  The next behaviour must make room, or the budget comes back to
  epistemer.

## 2026-11-29 — A12: `palette.Page` takes the request (F36)

- epistemer decided F36 on the default (2026-11-29): the shell is
  `func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component`.
  It breaks A10's locked signature, so it ships in the next `palette` tag.
- Built: `palette.Page`, its test (the shell reads `r.URL.Path`),
  docs/palette-interface.md, the CHANGELOG and the `ui` skill.
- Next: Confab drops its request-in-context workaround (F36 closes when it
  does), once `palette` is tagged.

## 2026-11-29 — W5: the release

- **W4's CI caught a templ failure** that my local runs hid, because I sent
  templ's output to /dev/null. A comment inside a `switch` in table.templ
  stopped generation, so TableOf's EmptyState was never generated and the
  goldens matched old code. It is fixed on W4 (ui#64, merged), and I now
  read templ's exit status.
- **The API review** (Gemini 4 Argon, High, about 50k tokens,
  [0031](reviews/0031-v070-api.md)): 11 findings; 8 fixed (doc comments,
  `Pagination`'s fallback parameters, the CHANGELOG's callouts), 2 out of
  scope or kept, and 1 question.
- **W20, for epistemer.** W10 locks `DetailRow(…).Zoom()`. A row can't wrap
  its own children, so it could only be the script's: mouse only, with no
  keyboard or no-script path. `ImageOf(…).Zoom()` as the row's value has
  both. Default: drop `DetailRow.Zoom` and amend W10.
- **Ready:** the CHANGELOG for v0.7.0 and the `ui` skill. `theme/themeschema`
  (v0.2.0) and `palette` (v0.6.0) need no new tag.
- **W20 answered** by epistemer on 2026-11-29: `DetailRow(…).Zoom()` is
  dropped, and W10 is amended so that a detail row zooms through its value,
  `ImageOf(…).Zoom()`.
- **Next.** Tag `v0.7.0` and check the proxy.

## 2026-11-29 — W4: the other gaps

- **elements:**
  - `ID`;
  - `ImageOf` with `Zoom`, a link to the full image that the script opens
    in a dialog with a download link;
  - `Card().Href`, a tile whose header holds the stretched link;
  - an avatar's picture over its initials, removed by the script when it
    fails to load;
  - `Button().Busy()`, with `hx-disabled-elt="this"`, and disabled a task
    after a submit that htmz didn't take.
- **components:**
  - `EmptyState`, which TableOf's empty states now render;
  - `Next` and `Page` for any list;
  - `RowForm` with `Buttons` (Save and Undo, shown only while the row has
    changed);
  - `Tab().Disabled(why)`;
  - `tables.Col(…).Image(…).Zoom()`.
- **layout:**
  - `LocaleMenu`, a POST form: one button for two locales, else a menu of
    radios;
  - the `AppLocale` and `AuthLocale` slots;
  - `NavSection(…).Collapsible()`, a `<details>` that is open when it
    holds the current item.
- **forms and inputs:**
  - `Field[T].SameAs` with `ErrSame`, checked after every field has its
    value, and skipped when either field is inactive;
  - `data-ui-same` for the live check, which `<ui-repeat>` rewrites in
    clones;
  - Clear all on a list whose minimum is 0.
- **Scripts:** a new `extras.js` and Clear all in repeat.js; 32.6 of
  32.8 kB gzipped, which leaves W5 almost no room.
- **Stories:**
  - new: `elements/id`, `elements/image`, `elements/card` tiles,
    `elements/button` busy, `inputs/field` same-as, `components/tabs`
    disabled, `components/empty-state`, `components/next`,
    `components/row-form`, `layout/app` gaps (collapsible sections, the
    locale menu, an account menu), `layout/auth` locale;
  - the stories have their own Translator with three locales;
  - demo routes: `POST /demo/locale` and `GET /demo/toys`.
- **Found in the pane:**
  - Next outside its `Page` was dropped by the select, so page 3 never
    loaded. Next is now `Page`'s last item, and the swap ignores the
    answer's title;
  - Undo hid itself with focus on it, so focus now moves to the row's
    first control.
- **Clarifications in A11 §6:**
  - without script, the locale menu's `back` is empty and the handler
    uses the Referer, since ui has no request at render;
  - DetailRow's zoom is an `ImageOf(…).Zoom()` value;
  - the avatar's markup;
  - Next inside Page.
- **Checked in the pane:**
  - Next pages 1 to 3 by click (the hidden pane runs no
    IntersectionObserver), keeping the title and the address;
  - zoom by keyboard: Enter opens it, Esc removes it, and focus returns;
  - a broken avatar picture shows its initials;
  - SameAs mismatch, match and re-check;
  - Clear all removes, announces and focuses Add;
  - a dirty row's buttons show, then hide on Undo;
  - the collapsible sections are open as expected;
  - the locale menu by keyboard sets the cookie and goes back with a 303;
  - `//evil` goes to `/`, and a GET changes nothing.
- **Review** (Gemini 4 Argon, Medium, about 50k tokens): 15 findings,
  11 fixed, 4 wrong or left as they are.
  - Fixed:
    - the locale menu's `back` is set in the capture phase, before htmz
      reads a boosted form;
    - after Save swaps a row, its new buttons are marked;
    - Busy checks again whether the submit was prevented, and its spinner
      also shows while htmz disables it;
    - the live SameAs check is strict, as the server is, and re-checks on
      reset;
    - SameAs compares with `Equal` first;
    - a tile's link is described by its body, and its focus ring shows
      only for keyboard focus;
    - a collapsible section's `open` belongs to the caller unless it holds
      the current item;
    - the avatar's picture is `aria-hidden`, and a picture that failed
      early is found by `decode()` (an SVG without a size has no
      `naturalWidth`);
    - `Tab` both Current and Disabled panics;
    - a zoomed image without alternative text isn't zoomed (a row's data
      mustn't panic);
    - Clear all does nothing on an empty list and tells the form.
  - Wrong or kept:
    - SameAs inside a list item works (new test);
    - the zoom dialog's MutationObserver stays: its `close` event waits
      for rendering;
    - `<details>` is the disclosure pattern, so it has no group role;
    - bbolt is a direct requirement of `internal/stories`.
  - ui's scripts are at 32.7 of 32.8 kB.
- **Next.** W5: release v0.7.0.

## 2026-11-29 — W3: tables as one form

- **`tables`:**
  - `Bind` takes any size from 1 to the largest of `Sizes`, clamped;
  - a `size.was` that differs goes back to page 1;
  - `size.was` is owned and never written into links;
  - `Pager` gains `PageParam` and `SizeParam`;
  - `Sizes` always lists the sizes, with a bound size between them as
    `Current`.
- **`TableOf`:**
  - the tools bar holds the search, Search (the form's first submit
    button), a Filters button with its count, and the chips and Clear,
    which now swap the whole table;
  - the filter dialog sits inside the `novalidate` state form, with Apply
    and Cancel;
  - a rejected state renders it with `data-ui-open`;
  - the results keep only the sort's hidden input, plus the size's when
    the page has no pager.
- **`Pagination.Form(id)`** (W9) renders the pages as submit buttons of
  that form, a disabled button at each end, and the size as a number
  input with a hidden `size.was`. Without `Form` it renders links as
  before.
- **Scripts:**
  - `<ui-table>` restores the dialog's controls when it closes without
    Apply, then sends `ui-restore` to the combobox and the tri-state
    toggle, which answer it;
  - a changed size submits, once even on Enter;
  - focus returns to Filters after Apply, goes to the first error of a
    reopened dialog after htmx settles, and goes to Filters when a
    script-opened dialog closes;
  - the clean address replaces the pushed one in history.
- **Clarifications in A11 §5:**
  - the address is fixed client-side, not by `HX-Replace-Url`, which
    would turn the push into a replace;
  - restoring watches the dialog's `open` attribute, because its `close`
    event waits for rendering, which a hidden page never does (found in
    the pane);
  - the error focus rule;
  - `Sizes` with a bound size.
- **Open for epistemer (API):**
  - §5 says a rejected state shows its chips with their errors;
  - `tables` builds chips only for a valid state, and a `Chip` has no
    field for an error, but §5 also says `tables`' Go API is unchanged;
  - W3 shows the errors inside the reopened dialog. Chips with errors need
    a field on `Chip` (W19).
- **Review** (Gemini 4 Argon, Medium, about 36k tokens): 9 findings, 6
  fixed, 3 not changed.
  - Fixed:
    - the size was lost on an empty or rejected page;
    - focus in a closed dialog now counts as lost;
    - the Filters focus runs only while connected;
    - the size input's id has a fallback;
    - Enter submits once.
  - Wrong: htmx missing `form=` controls (checked in the pane: `page`,
    `size` and `size.was` travel); `replaceState` losing other
    parameters (T10's merge adds them to the request).
  - Kept: a one-size table also gets the number input, as A11 says.
- **Checked in the pane:**
  - by keyboard: Filters, then a status, then Apply gives one request,
    `?status=paid`, focus on Filters, and a chip;
  - Esc after editing the status and the customer restores both, and
    Search sends only the applied filter;
  - Next keeps the filters;
  - size 5 goes to page 1; Enter in the size sends once;
  - a backwards date range gives a 422, the dialog reopens, and focus is
    on From;
  - a search with no match keeps the size;
  - without script, the dialog opens natively and Apply and the page
    buttons are GET submissions;
  - RTL and dark render correctly.
- **Next.** W4: the other gaps.

## 2026-11-29 — W2: remote sources

- **`ui/remote`** (A11 §3): `New(list, key, label)`, with `Search`,
  `Sort`, `Scope`, `LabelOf` and `Serve`, and `ErrScope` (400).
  - A source is the type's `listing.Labeler` and its whole search
    handler.
  - `Serve` reads `q`, `offset` (0 to 2³¹−1, with no next link past it)
    and the scope.
  - It answers `SuggestionPage` with a local next link holding only `q`,
    `offset` and the scope.
  - Declarations panic on a key that isn't an integer, on a column that
    isn't text, an integer or an enum, on an empty or repeated `Scope`,
    on an enum scope without options, and after first use.
- **`components.SuggestionPage`** (W17) ends the list with `<li hidden
  data-ui-next>`. `Suggestions` renders no more item, and the
  `ui.inputs.combobox.more` key is deleted.
- **The toy shop:**
  - its listings take the generated signature `(ctx, src) ([]R, int64,
    error)`;
  - it gains `CustomerListView` and its column set;
  - its two search handlers are one line each, and its two Labelers are
    gone.

  22 customers page as 20 + 2, by scroll and by Down, checked in the pane.
- **`listbox.js`** holds what the combobox and the palette shared:
  - `fmt`, `say`, `anchors` and `textsOf`;
  - the option navigation.

  ui's scripts went from 30.3 to 29.5 kB gzipped. The goja loader inlines
  a script's local imports. The palette was checked in a CSP frame.
- **Review** (Gemini 4 Argon, Medium, about 43k tokens): 8 findings, 6
  fixed, 2 wrong.
  - Fixed:
    - the offset bound now matches §3;
    - an enum scope must have options;
    - `Scope` panics when empty or repeated;
    - an enum label without a value is empty;
    - the goja loader's import pattern is broader and deduplicates;
    - tests cover sort, bounds, label kinds and scope panics.
  - Wrong: `listbox.js` under the hashed directory (every module shares
    the hash, and it loads); a data race in the seal (the same seal as
    `tables`, which catches use before declaration ends, not concurrent
    misuse).
- **Next.** W3: tables as one form.

## 2026-11-29 — W1: theme serves htmz

- `theme.Head` renders ui's htmx-config meta, ui.css, the theme
  stylesheet, htmz (`github.com/epistemer/htmz/embed` v0.1.0, deferred)
  and ui.js, under one hash (A11 §2). The config is tested as JSON, with
  422 ahead of the other 4xx. htmz gets its own line in the size test
  (17.6 kB gzipped); ui's scripts are 30.3 kB of their 32 kB.
- The scripts drop their workarounds:
  - layout.js loses the lang/dir and history code (about 100 lines), and
    its goja tests go with it; htmz's `boostDocumentAttributes` covers it;
  - actions.js no longer forces 422 to swap; repeat.js no longer calls
    `htmx.process`; palette and table assume htmz.
- `<ui-combobox>` is the spike's, on htmz: the `delay:` trigger, the abort
  that clears it, `hx-expect`, and paging, which stays inactive until a
  search answers `data-ui-next` (W2's `SuggestionPage`). Until then the
  `more` key and `data-ui-more` stay.
- **Found in the pane:** a combobox inside a table's state form inherited
  its `hx-push-url`, so a search pushed `/customers/search?q=…` into the
  address bar. The markup was the same before W1, so this bug predates
  it. The combobox now sets `hx-push-url="false"`, and A11 §4 lists it.
- **Review** (Gemini 4 Argon, Medium, about 237k tokens): 7 findings, 6
  fixed, 1 wrong.
  - Fixed:
    - `changed` in the trigger could leave the combobox stuck after a
      restore, so the trigger drops it (A11 §4 says why);
    - the sentinel is observed again after each page and failure;
    - the observer is disconnected when the combobox is removed;
    - a stale `want` is cleared;
    - a search answers 200 or is refused;
    - §2's diagram lists the theme stylesheet.
  - Wrong: that htmz covers fewer lang/dir cases than layout.js did.
- **Checked in the pane:**
  - htmz and its config load from theme;
  - two keys send one search, and Esc in the delay sends none;
  - type, Esc and the same letter again searches;
  - a 422 swaps without an error;
  - a boosted page sets `dir` and Back restores it;
  - no new CSP report in the catalogue's frames.
- The catalogue's own htmx copy, the toy shop's `Scripts` and the W0.2
  spike are gone. The spike's findings live in A11 §10.
- **Next.** W2: `ui/remote`, `SuggestionPage`, the toy shop's one-line
  searches.

## 2026-11-29 — W0.3: A11 locked

- epistemer locked A11 ([w-interface.md](w-interface.md)) after review
  0030: W1, W4, W7, W8, W13 and W15 as answered on 2026-11-28, the rest
  (W2, W3, W5, W6, W9–W12, W14, W16, W17, W18) on their defaults, with
  the spike's findings of §10. ADRs 0016 and 0017 are accepted; 0005 is
  superseded in part and 0011 amended. interface.md §10 and
  visual-interface.md §13.7 record it, and the amended contracts point
  to it.
- **Next.** W1: theme serves htmz and the scripts drop their
  workarounds. W3 and W4 need only the lock.
- **Waiting on epistemer.** The D9 audit's A1, A2, H1 and U1
  (neozp `docs/audits/2026-11-28-get-state.md`).

## 2026-11-29 — W0.3: Argon's review of A11

- epistemer locked A11, then withdrew the lock the same day so that the
  review runs first. The lock commit is reverted on the branch.
- Gemini 4 Argon (High), about 151k tokens, reviewed A11 after the spike
  ([0030](reviews/0030-a11-argon.md)). Of 14 findings, 12 changed the
  draft; two parts were wrong (models searches every column as text, and
  `Link.With` already scopes a link). Review 0029's fix of `Next`
  rendering per context was wrong; `SuggestionPage` replaces it.
- New questions: W17 (`SuggestionPage`) and W18 (the new keys), both with
  defaults.
- **Next.** epistemer's lock of A11, then W1.

## 2026-11-28 — W0.2: the spike of A11 on htmz

- htmz `embed/v0.1.0` is out (Z0–Z2, in htmz). ui requires it now, for
  the spike only.
- `internal/spike`, at `/spike/combobox` and `/spike/table` in the
  catalogue, checked in the pane with real keys. A11 §10 lists fifteen
  checks. All but four held as drafted; those four changed the draft:
  - a newer search during a slow page lost its `q` (fixed);
  - focus after Apply returns at `htmx:afterSettle`, not on connect;
  - the pushed address is normalised through `HX-Replace-Url`;
  - the combobox's next-page sentinel is its own, fed by a hidden
    `data-ui-next` item, instead of a server-rendered sentinel with
    `hx-partial`.
- With script off (a sandboxed iframe), the filter dialog opens by
  native invoker commands, and Apply and the page buttons are GET
  submissions.
- Earlier the same day: epistemer answered W1, W4 (keys are 64-bit
  integers for now), W7, W8, W13 (the locale menu is a POST: neozp D9,
  a GET never changes state) and W15. The D9 audit found four questions
  for epistemer (auth A1, A2; handlers H1; ui U1).

**Next.** W0.3: the formal review of A11 (Gemini 4 Argon, High), then
epistemer's lock. htmz's Z1 is already locked.

## 2026-11-28 — v0.7.0 planned: htmz, remote sources, tables as one form

- epistemer forked htmx 2.0.11 as `epistemer/htmz` and answered the
  board's "fork htmx v2? (H6, U2)" (neozp D8):
  - htmz is neozp's twelfth package, owned by Claude;
  - it is additive;
  - `theme` serves it;
  - with script on, ui assumes it.

  H6 (handlers' `_method`) is now a Decision item of its own.
- The remote select: epistemer's complaint is the search handler and
  `Labeler` per field. The answer is a source per record type that is the
  `Labeler` and serves its suggestions from a one-line handler.
- The inventory has an addendum (ui-inventory.md). epistemer put every group of
  gaps in, and reversed three locked decisions:
  - the combobox scrolls for more (R6);
  - table filters sit in a submitted dialog form, with the three-state
    toggle for booleans;
  - the pager's controls are buttons of the state form.
- The plan is roadmap section W, with htmz's Z milestones beside it. The
  contract is amendment A11,
  [w-interface.md](w-interface.md), drafted next (W0.1).

**Waiting on epistemer:** A11's questions once drafted and reviewed;
htmz's Z1 interface; H6 in handlers; F36 (palette.Page and the request),
still open.

**Next.** W0.1: the A11 draft. htmz's Z0 bootstrap is proposed as its
own session.

## 2026-11-28 — v0.6.0 released

- `v0.6.0` was tagged on #56's merge.
- `palette/v0.6.0` is tagged on #57, which moves the module from its
  development replace onto the tagged ui v0.6.0.
- `theme/themeschema` stays at v0.2.0.
- The skill is current for v0.6.0.

**Open, for epistemer** (API design): Confab's F36. `palette.Page` gives
the shell no request, so Confab puts the request in the context to read
it back. The proposed fix is `Page(func(r *http.Request, title, body))`.

**Next.** Confab moves onto the palette (F13).

## 2026-11-28 — A10 built: the command palette and `ui/palette`

epistemer locked A10 with every default. It is built on #56:
- **Element:** `components.Palette`, `PaletteItems` and `PaletteLinks`.
- **Script:** the `<ui-palette>` module, with its CSS.
- **Stories:** the palette in the App shell's story, and two stories of
  its own.
- **Module:** the nested module `ui/palette`, on handlers v0.5.0 (released
  the same day), and in CI's module loops.

**Decided for you** (recorded in palette-interface.md §3.1):
- The palette's script doesn't share code with the combobox, because the
  script tests load one module at a time.
- Its search is a `fetch` sent with `HX-Request: true`. Its forms load
  through htmx.

**Tests:**
- Root: uitest renders of the element and both answers, with every panic;
  goja tests of `parseQuery` and `withParam`; the catalogue checks.
- `ui/palette`:
  - modes, chips and forms per route;
  - a refused source left out of `@` mode and given its kind's field;
  - 404 for unknown, hidden, refused and POST routes;
  - each kind's field;
  - redirects with and without htmx, a view's `q`, 422s;
  - the page wrapper.

**Reviewed:** Gemini 4 Argon (High), review 0028; all 16 findings fixed.

**Next.** v0.6.0. After that, `palette/go.mod`
requires ui v0.6.0 without its replace and is tagged `palette/v0.6.0`.
Then Confab.

## 2026-11-28 — A10 drafted: the command palette

Docs only, for epistemer's lock. It follows neozp's decision of 2026-11-28
(H5, neozp ADR 0002), taken after a review of what a global search needs:
`//h:search` stays opt-in, a parameter names its source
(`//h:param <name> from <key>`), and the glue is a nested ui module.

[palette-interface.md](palette-interface.md) and
[ADR 0015](adr/0015-command-palette.md) propose:
- `components.Palette` and `PaletteItems`, and the script's
  `<ui-palette>`, which shares the combobox's keyboard and search;
- `ui/palette` (`New`, `Labels`, `Search`, `Form`, `Go`), which maps
  handlers' parameter kinds and sources to forms fields and builds links
  with handlers' `Table.Link`.

It builds on handlers' A9 draft
([epistemer/handlers#29](https://github.com/epistemer/handlers/pull/29)).

**Waiting on epistemer** (API design): the lock of P4–P8, P10 and
A10.1–A10.5.

**Next.** A Gemini review with handlers' A9, the lock, then the build once
handlers v0.5.0 is out: ui v0.6.0 with `palette/v0.6.0`.

## 2026-11-24 — C3–C7: A9 built, v0.5.0

**Landed:** C3 (#52: `NavItem` and the gate, `PostCode`/`HasPostCode`,
`AssertLabelled`), C4 (#53: the switches, `Control.TwoState`,
`<ui-tristate>`, the 32 kB script test), C5 (#54: every Lucide 1.77.0
icon generated, `IconSpec`, ADR 0014), C6 (#55: `Reply` and the flash,
`components.Flasher`), and the release v0.5.0. Gemini 3.8 Flash (High),
Gemini 4 Neon (High) and Gemini 4 Hydrogen (High) built C3, C4 and C5;
Claude built C6, reviewed every diff, and checked the switches and icons in
the pane. Review [0026](reviews/0026-a9-build.md).

**Decided for epistemer (clarifications):** flashed toasts render right
after the toast region, not inside it, so they're announced; LI's post code
pattern had GB's bug and is fixed with it.

**Next.** Confab moves to v0.5.0. U2 (serving htmx) waits for the htmx v2
fork discussion. A post-release Gemini review of C4–C6 when its quota is
back (GPT-OSS 120B stood in).

## 2026-11-24 — C2: amendment A9 drafted

**Landed** (Claude): [confab-1-interface.md](confab-1-interface.md), the
exact signatures and markup of U1, U3 and U5–U8, reviewed by Gemini 4
Carbon (High) ([0025](reviews/0025-a9-draft.md), 18 findings, 15 valid
or partly, all taken in), then checked by Claude against Lucide 1.77.0's
files (all 2,410 pass the allowlist; the 22 current icons are unchanged)
and against the GB post code pattern (it accepts junk around a code).
U1 mirrors handlers' flash as epistemer locked it today (handlers A7).

**Locked** by epistemer on 2026-11-24 with the defaults of Q1–Q10 (Q7:
icons as plain Go; Q8: the script's budget is 32 kB gzipped, measured
by a test). Next: C3–C6 build it, then v0.5.0.

## 2026-11-24 — C1: Confab iteration 1, fixes within the terms

**Landed** (Gemini 4 Neon (High) wrote the code in a worktree; Claude
reviewed it, removed a late `htmx.process` call the contract forbids, and
wrote the docs): F23, F24, F27, F6's combobox part, recorded as
clarifications A8; docs for F10, F26 and U4 (F11). The `ui` skill says to
answer 422 whenever htmx may be involved (F17). Checked in the pane: a
combobox that connects before htmx upgrades on `htmx:load`; a boosted
switch from an RTL page to an LTR one sets `dir`, and Back puts it back.

**Review** [0024](reviews/0024-c1.md), Gemini 4 Carbon (High): 9
findings, 7 valid and one partly, all fixed by Claude; the history
handling moved to sessionStorage and htmx 2's real event order.

**Next.** Amendment A9 (U1, U3, U5–U8), drafted for epistemer's lock.

## 2026-11-23 — U5: v0.4.0

**Landed** (Claude): the API checked both ways against
rich-inputs-interface.md (every new identifier is there; `View[R].Err`
recorded as a clarification); CHANGELOG `[v0.4.0]`, the README, the `ui`
skill; the release, checked through the proxy. `theme/themeschema` stays
at v0.2.0.

**Next.** The roadmap after U: nothing planned in the D track; the
backlog's items wait on epistemer or a second user.

## 2026-11-23 — v0.4.0 release review

Review [0023](reviews/0023-v0-4-0.md), Gemini 4 Neon (High) (Argon was
out of quota): 17 findings, 14 valid and one valid the other way round,
all fixed by Gemini 4 Neon (High) in a worktree; the script's fixes
checked in the pane. `Upload` now keeps the last posted file, as `File`
does.

## 2026-11-23 — U4: tables (`Column.Remote`) and the toy shop

**Landed**, to rich-inputs-interface.md §5 and rich-inputs-design.md §3.5, §4.2 and §4.5:
- `tables`: `Column.Remote(search ui.Link, l listing.Labeler)` panics at
  once on a nil link or `Labeler`; `Table.Check` (and so the first
  `Bind`/`Row`) reports `Remote` without `Filter()` or on any kind other
  than `column.Text` or `column.Integer`. The filter form builds a `Text`
  or `Number[int64]` field with `forms`' `Remote(search, l)`, emitting
  `listing.Eq` on the typed value (`string` or `int64`) and owning the
  single parameter `<col>` (or `<table-name>.<col>` when prefixed) in
  `View.Own` / `data-ui-own`, `Clear` and chip `Remove` links.
- Chip resolution and error path: `State` resolves chips once per active
  link filter per request (cached on `State`, and only for `Page` on a
  valid state — `Rejected` never computes chips). Found shows the name,
  miss shows the id, and a `LabelOf` error is recorded in `View.Err`
  (exported on `tables.View[R]`); `components.TableOf.Page` returns
  `v.Err` from `Render` before writing markup, failing the request (500)
  without altering `State.Page`'s locked signature.
- `internal/toyshop`: added `OrderListViewColumns.CustomerID` (`customer_id`,
  `Hidden().Filter().Remote(...)`) to `Orders`, customer and product search
  handlers (`GET /shop/customers/search`, `GET /shop/products/search`,
  fetching `components.SuggestionLimit+1`), stored-file route
  (`GET /shop/files/{key}` serving `receipt-pdf` and `box-png`), and the
  new order page (`GET/POST /shop/orders/new`, wrapped in
  `http.MaxBytesHandler` at 1.5 MiB returning 413 on `*http.MaxBytesError`,
  422 on invalid input preserving keep states and showing the lost note,
  and a success alert on valid submission), linked from the shop nav and
  rendered with `inputs.WithLabelCache` and the shop's gate.
- Tests covering `Column.Remote` panics, `Check`, typed `Eq` filters,
  found/miss/error chips, single `LabelOf` call per request, `TableOf.Page`
  error propagation, and the toy shop's search handlers and order page
  (GET, 422, 200, 413). Updated orders table goldens for the new filter.

**Next.** U5: release v0.4.0.

## 2026-11-23 — U3: the ui script for A7

**Landed**, to rich-inputs-interface.md §6 and rich-inputs-design.md §3.3–§3.4, §4.3–§4.5 and §5.2–§5.3:
- `theme/js/combobox.js`: `<ui-combobox>` upgrades when `data-ui-search`
  and `globalThis.htmx` exist, reusing the server-rendered popup, listbox,
  status, live region and clear button; debounces typing (250 ms) and
  dispatches `ui-search` (at once on Down/Alt+Down), adds `q` in
  `htmx:configRequest` keeping the link's query, aborts in-flight requests
  with `htmx:abort` on commit/restore/blur, verifies status 200,
  `responseURL` origin+pathname and `data-ui-suggestions` in its own
  `htmx:beforeSwap` listener (stopping propagation), numbers option ids and
  announces after swap, and handles the keyboard table and form reset;
- `theme/js/repeat.js`: `<ui-repeat>` rewrites the detached clone's own
  path prefix in `name`, `data-ui-path` and `data-ui-when` at every depth
  (including nested `<template>.content`), suffixes this level's ids and
  rewrites references token by token at every depth, appends and runs
  `globalThis.htmx?.process(item)`, evaluates conditions before focusing,
  renumbers legends and Remove buttons, and marks bounds with
  `aria-disabled` and a visually hidden reason;
- `theme/js/upload.js`: keep cards over checkboxes, chosen list with Remove
  via `DataTransfer` and opt-in `data-ui-previews` object-URL thumbnails,
  size and case-insensitive `accept` checks (untyped files deferring to the
  server) with `setCustomValidity` and a capturing `submit` guard, drop
  highlight, upload progress from `xhr.upload` in `htmx:beforeSend`, and
  413 handling on upload fields with files;
- `theme/js/actions.js`: `isAction` ignores `ui-combobox`, and the
  `htmx:beforeRequest` listener that drops `pending` ignores
  `e.defaultPrevented`;
- `.ui-combobox-clear` in `theme/css/components.css`, with the clear button
  rendered server-side `hidden` in `inputs/field.templ` so `TestStories`'s
  reverse selector check sees it while script-off markup keeps it hidden;
- `GET /demo/customers/search` (and `/demo/products/search`) in
  `stories.Demo`; `internal/spike` removed; script tests in
  `internal/jstest` for single-pass `fmt`, path/condition rewriting, size
  formatting and `accept` matching.

**Found in the pane** (Claude): in htmx 2.0.11 the swap events'
`detail.elt` is the swap target (the listbox), not the element that asked,
so the first version never ran its after-swap step; the requester is
`detail.requestConfig.elt` (fixed, with a comment). Also: htmx reads
`hx-get` when it processes an element, so a test that changes it must
call `htmx.process` again.

**Checked in the pane** (catalogue frames, with htmx): search, ids, count
and announcement; Down and Enter choosing with `change` on the hidden
input; typing then Esc within the debounce leaves the popup closed; more
than 20 results; a 200 page that isn't an answer and a 404 both say the
search failed, with the link's query kept; a nested list's clone with its
remote select searching (`htmx.process`), unique ids, no broken
references; upload keep cards, the size check refusing the submit, its
error cleared; real keys in RTL dark (type, Down, Enter, Tab).

Gemini 4 Argon (Medium) wrote it in a worktree, about 338k tokens; Claude
fixed the swap-event check, ran the pane checks and every Go check.

**Next.** U4: tables (`Column.Remote`) and the toy shop.

## 2026-11-23 — U2: inputs and components for A7

**Landed**, to rich-inputs-interface.md §3, §4 and §7:
- `inputs.Field` renders the remote select (with its htmx attributes,
  popup and live region), the upload shape for all four file kinds, and
  lists with `<ui-repeat>` and their template row;
- `inputs.WithLabelCache`, `FieldSpec.Previews`; the gate asked for the
  search link and stored files' links;
- `components.Suggestion`, `SuggestionLimit`, `Suggestions`;
- the keys of §7; the CSS moved from the spike into components.css;
  stories and goldens for a remote select, an upload, a list and a
  nested list.

Choices where the contract is silent: the server-rendered listbox is
named by the field's label; the clear button's CSS waits for U3, whose
script creates it; `tooLarge` is filled with `MaxSize`'s value formatted
as rule formats sizes.

Gemini 4 Argon (Medium) wrote it in a worktree, about 313k tokens;
Claude reviewed the goldens and ran every check.

**Next.** U3: the script.

## 2026-11-23 — U1: forms for the remote select, uploads and lists

**Landed**, to rich-inputs-interface.md §2:
- `ui/forms/files` (`Stored`, `Upload`); `Form.Upload`/`Uploads` with the
  stored files, their binding, presence and panics;
- `Field[T].Remote` and `KindRemote`, `KindUpload`, `KindUploads`;
  `Control.Remote`, `Stored`, `Lost`, `Bounds`; `inputmode` for an
  integer remote field;
- a new list's control yields `MinItems` blank items; `List`'s doc
  comment says which rows bind drops (L7);
- `rule.Files`, `MinFiles`, `MaxFiles`, `ErrMinFiles`, `ErrMaxFiles`;
  `MaxSize` gives `data-ui-max-size`;
- an oversized body's `*http.MaxBytesError` is found through `f.Err()`.

One choice the contract left open: `Form.List` builds its template row at
declaration, so `Upload` in a list panics there (I10); a build function
runs once at declaration and mustn't read the list's own handle
(CHANGELOG).

Gemini 4 Argon (Medium) wrote it in a worktree from a brief naming
contract §2, about 323k tokens; Claude reviewed the diff and ran build,
vet, race tests, tidy and staticcheck.

**Next.** U2: inputs and components.

## 2026-11-22 — A7 locked

**Locked** by epistemer: [rich-inputs-interface.md](rich-inputs-interface.md),
amendment A7, with the answers recorded before and every other default
(R3, R5, R6, R8, R10–R14, R17–R22, R25, R26, R28; L2–L6). handlers' A5
accepted with H5 and H7–H9 on their defaults.

Recorded in interface.md §10, visual-interface.md §13.6 and
server-state-interface.md; ADRs 0012 and 0013 accepted; the roadmap's U
milestones planned (U1 forms, U2 inputs and components, U3 the script,
U4 tables and the toy shop, U5 v0.4.0).

**Next.** handlers A5 built and released as v0.3.0, then U1.

## 2026-11-22 — D8: epistemer's first answers

**Decided** by epistemer:
- R1: a remote select is declared on the forms field (`Remote`);
- R2 and R9: only `inputs` calls the `Labeler`, at render; whether an id
  may be picked is the app's check;
- R4: the search goes through htmx, not the script's own `fetch` (the
  draft's default, which the spike tried). The design (§3.3), ADR 0011 and
  the contract are rewritten for it: `hx-get` on `<ui-combobox>`,
  triggered by the script's `ui-search` event, stale requests vetoed by
  htmx's events, ids given after the swap, no upgrade without htmx,
  `htmx.process` on cloned rows. Not spiked in that form;
- R7: a refused search link leaves the text input of the id;
- R15 and R16: `Upload`/`Uploads` take the stored files at declaration;
- R23: "Item %d" for every list; R24: adding and removing rows needs
  script; R27: a new list's control yields `MinItems` blank items;
- L1: the upload types live in `ui/forms/files`;
- L7: no item marker; forms §5.8 stays as locked, and a row that could
  post nothing uses `Bool` or a field that always posts;
- H6 (handlers): a route's limit replaces the registration's.

**Next.** The lock of A7 and acceptance of handlers' A5, with the rest
on their defaults.

**Waiting on epistemer**: the remaining R, L and H questions, or the
lock with their defaults.

## 2026-11-22 — D8.3 and D8.4 drafted: the handlers amendment and the contract

**Landed** (Claude), docs only, plus the spike:
- Three facts the spike hadn't settled, now in the design:
  - with a route capped below two files, a 413 that htmx doesn't swap
    showed nothing, so the spike's script now puts a message on the
    form's upload fields and keeps the files (§4.5);
  - the `LabelOf` memo needs an owner: an opt-in `inputs.WithLabelCache`
    (R10);
  - a remote field with no gate panics, as actions do.
- The record: D8.2's row and §8.1 say the spike has no goldens and
  checked the shape without script in markup only.
- D8.3: handlers' [ADR 0006](https://github.com/epistemer/handlers/pull/18),
  `//h:body` and `x-max-body`, questions H5–H9.
- D8.4: [rich-inputs-interface.md](rich-inputs-interface.md), amendment
  A7, questions L1–L7; `StoredFile` and `Upload` move to a leaf package
  `ui/forms/files` (L1), since `rule` can't import forms.
- Review [0021](reviews/0021-d8-4-contract.md) (Gemini 4 Argon High,
  with handlers' 0007): 18 findings, 17 valid and one in part, all folded in.

**Next.** On epistemer's answers: handlers A5 built and released, then
the build milestones of A7.

**Waiting on epistemer** (API design): R1–R28 (design §9), L1–L7
(contract §8), H5–H9 (handlers' ADR 0006).

## 2026-11-22 — D8.2: the slice spike of the remote select, uploads and list fields

**Landed** (Claude):
- `internal/spike` again, mounted by the catalogue at `/spike/order` and
  `/spike/table`: the toy order form with a customer remote select, a
  receipt upload with two stored files, and lines (a list holding a
  remote select, a file and a nested list); a filter form inside a
  `<ui-table>`; a remote select in the action dialog. The design's forms
  shapes are declared locally, keyed by path; nothing in forms or inputs
  changed. Go tests check ids, names, selectors, the `Labeler` rules and
  the keep keys.
- Checked in the pane by script, and with real keys for Esc, Enter and
  Tab, in LTR and RTL, light and dark. Seven findings amended the design
  (§8.1): R5's suggestion becomes a ui struct (models' option label is a
  key), `Control.Bounds()`, an Add button named for its list, count-free
  bound texts, announcements through a timer, htmx's progress events
  telling upload from download only by order, and a remote filter owned
  by its table.
- Review [0020](reviews/0020-d8-2-spike.md).

**Next.** D8.3, the handlers amendment (a per-route body limit), then
D8.4, the contract.

**Open for epistemer** (API design): R1–R28, unchanged in number; R5's
default changed with the spike.

## 2026-11-22 — D8.1: the design of the remote select, uploads and list fields

**Landed** (Claude), docs only:
- [rich-inputs-design.md](rich-inputs-design.md), with ADRs 0011 (remote
  select), 0012 (uploads) and 0013 (list fields). §1 lists
  the needs.
- Questions R1–R28, each with a default and an alternative (§9). The
  defaults that reverse accepted text, each named in its question:
  - R1 and R16 put the search link, the `Labeler` and the stored files on
    the forms field, against forms-design §10.3, because `inputs.Field`
    renders groups, list rows and table filters generically;
  - R4 has the remote select fetch with the ui script instead of htmx,
    which takes it off ADR 0005's `hx-*` list.
- Review [0019](reviews/0019-rich-inputs-design.md): Gemini 4 Argon (High),
  about 69k tokens, 18 findings, all valid, all folded in.
- The roadmap splits D8 into D8.1–D8.4. The neozp project board caught up:
  D7.2, the actions and tables milestones and T4 marked Done, and D8 In
  progress.

**Next.** D8.2, the slice spike (design §8). The questions stand on
their defaults until epistemer answers or the lock (D8.4) takes them.

**Open for epistemer** (API design, not blocking the spike): R1–R28,
above all R1, R4, R15 and R16.

## 2026-11-22 — T4: v0.3.0

**Landed** (Claude):
- The API review. Every exported identifier of `actions`, `tables`, their
  test kits, `components`, `elements` and `layout` is checked both ways
  against server-state-interface.md and visual-interface.md. One gap was
  found: `tables.ErrRange`, now named in the contract's §8 as a
  clarification. `Unavailable` and `Menu.ID` are in the contract's §5 as
  prose.
- CHANGELOG `[v0.3.0]`, the README, the `ui` skill.
- The release: ui `v0.3.0`, checked through the proxy. `theme/themeschema`
  is unchanged at v0.2.0.

**Next.** D8, the second round: the remote select, uploads and list
fields (design §13).

## 2026-11-22 — T3: the table's rendering

**Landed** (Claude), to server-state-interface.md §4.1, §6 and §7:
- `TableOf` and `Pagination` in `ui/components`:
  - the state form, results, grid, cells by kind, `<mark>`ed hits, chips,
    empty states;
  - the bulk bar of keyed submit buttons of the selection form;
  - row menus keyed `<table>-row-<key>-actions`, named with the row's
    label.
- The table's CSS in components.css, the spike's draft under ADR 0004's
  checks. The filter row is aligned (finding 17).
- `theme/js/table.js`: `<ui-table>`, the live-address merge, the refresh.
- `internal/toyshop`, the spike's shop on the real packages, mounted by
  `cmd/catalog` at /shop/orders, with goldens, checks and every answer
  tested.
- Stories `components/table` and `components/pagination`.
- `internal/spike` removed.

**Review** ([0018](reviews/0018-t3-table-view.md)): Gemini 4 Argon
(Medium), about 36k tokens. Nine of 13 findings fixed:
- status and focus after a whole-table swap;
- only state requests mark the results busy;
- keyed ids on chips, clear, size, empty and Apply links;
- a status region that is never hidden;
- `marked` checking the query and invalid UTF-8.

**Checked in the pane**, at /shop/orders:
- two tables keeping each other's state through a filter, a search and a
  sort;
- the size kept by a search;
- a rejected search taking the whole table;
- a row's refund replacing its row, the trigger named with the row;
- Reassign's focus coming back to the keyed trigger after the refresh;
- a bulk Mark shipped, with focus falling back to the scroll region once
  the selection cleared.

## 2026-11-22 — T2: tables

**Landed** (Claude), to server-state-interface.md §3:
- `ui/tables` on models v0.4.0's `column`:
  - declaration panics, and a table sealed at its first `Bind` or `Row`,
    which also panics on what `Check` reports;
  - ids escaped from text keys;
  - the selection under `selected` (T6), read back by `Selected`;
  - `Answer`'s retarget and reselect, and `Targeted`;
  - a hidden size beside the sort;
  - chips that format their values: an option's label, a bool's word, a
    date as `Date` renders it;
  - every address local, and the pager named after its table.
- `tablestest`, with `actionstest`'s options.
- Two clarifications of the locked text, in the contract:
  - `selected` is a reserved filter name;
  - ids escape `_` too, so an escape is never ambiguous.

**Review** ([0017](reviews/0017-t2-tables.md)): Gemini 4 Argon (Medium),
about 35k tokens. Ten findings, all fixed:
- an empty text key;
- a capped page;
- chips from bound values;
- a query normalised once, so junk never travels on in links;
- a cloned slice of columns, and sealing before checking;
- `View.Selection` removed, since it isn't in the locked text.

## 2026-11-22 — T1: actions

**Landed** (Claude), to server-state-interface.md §2, §4.2–§4.4 and §5:
- `ui/actions` and `actionstest`. Every builder call is a new identity
  for `Is`. Panics:
  - a blank label or question, `Dialog` with `Confirm`, `Primary` with
    `Danger`;
  - no gate, or a nil one;
  - a `Dialog` action bound to a link that isn't a GET.

  A `Request` or `Open` item with an address that isn't local is absent.
- `ButtonSpec.Unavailable` (in a Tooltip, inert: its href, form, request
  and confirmation attributes dropped). `MenuItemSpec.Unavailable` (named
  by its label, described by its reason). `MenuSpec.ID`.
- `ActionButtons`, `ActionMenu`, `ActionForm`, `ActionDialog`,
  `ActionTitle`, `InActionDialog` and `Reply`, with every change's
  headers. Panics: two changes, `Fail(nil)`, `Go` after a change or a
  toast.
- The shells render the action form and dialog.
- `theme/js/actions.js`: the 422, the dialog, focus back to its opener.
  `menu.js`: arrow keys stop on unavailable items.
- Stories `components/actions` (buttons, menu, in a card, htmx), with demo
  endpoints, `stories.Demo`, which `cmd/catalog` mounts.

**Review** ([0016](reviews/0016-t1-actions.md)): Gemini 4 Argon (Medium),
about 64k tokens. Four valid findings fixed:
- unavailable controls drop htmx's `data-hx-*` aliases and commands;
- focus is remembered for every action's request, not only the dialog's;
- a stale opener is forgotten;
- the dialog is emptied before focus moves.

Three findings were rejected against the goldens and the pane.

**Checked in the pane** (LTR light and RTL dark):
- the Open action: the dialog named by its title, a 422 kept open, then
  success with the dialog emptied, a toast, and focus back;
- a confirmed request's toast, and `Fail`'s danger toast;
- arrow keys stopping on an unavailable menu item, which is named by its
  label, described by its reason, and inert.

## 2026-11-22 — D7.3, D7.4 released; D7.5 drafted

**Released** (Claude), as epistemer accepted them with their defaults:
- models v0.4.0, column sets for views (its amendment A4, ADR 0007,
  review 0013);
- handlers v0.2.0 with `authguard`, `openapi` and `cmd` v0.2.0: builders
  return `handlers.Link`, and `handlers.Gate` (its A4, ADR 0005,
  review 0006).

Both were checked through the proxy, and both skills are updated.

**Drafted** for epistemer's lock:
[server-state-interface.md](server-state-interface.md), the contract of
`ui/actions`, `ui/tables`, their test kits, and what components,
elements, layout, the CSS and the script gain. It is built on the spike's
findings and the two releases.

**Review** ([0015](reviews/0015-d7-5-contract.md)): Gemini 4 Argon
(High), about 71k tokens. 20 findings; 19 changed the draft:
- `Reply`'s headers for every change, and the combinations it refuses;
- `Answer`'s reselect;
- the bulk bar's markup, `Selected` and `RowID`;
- local addresses for `Request` and `Open` items;
- the size kept on a search;
- ids escaped from text keys;
- a focus fallback;
- the declaration panics.

The reviewer recommended `selected` for the selection's parameter (T6),
now the default.

**Locked** by epistemer the same day, with the defaults of T1–T11:
amendment A6 (interface.md §10, visual-interface.md §13.5). D7 is done; the
T milestones are planned in the roadmap.

## 2026-11-22 — D7.2: the slice spike of links, actions and tables

**Landed** (Claude), in `internal/spike`:
- the column shape models would generate (`col`);
- `actions` and `actionstest`, `tables` and `tablestest`;
- `tableui`: what `ui/components` would gain (`TableOf`, `Pagination`,
  `ActionButtons`, `ActionMenu`, `ActionForm`, `ActionDialog`,
  `InActionDialog`, `Reply`);
- a stylesheet and script of its own;
- the toy shop: orders and toys in memory, their handlers, `cmd/shop`.

Run it with `go run ./internal/spike/cmd/shop` (localhost:7332).

**Checked in the browser pane**, with htmx and without (`/plain`), every
item of design §12:
- search, filters, sort, paging and sizes;
- the 422, Back, two tables;
- row actions in a menu and a card: a link, a confirmed request, an
  `Open` action failing once then succeeding, one the gate refuses, one
  disabled by a state rule and still reachable;
- two bulk actions, one of them `Open`;
- `Reply`'s replace, remove, refresh, toast and close.

**Tests:**
- goldens, `CheckIDs`, `CheckNames` and `CheckSelectors` on seven table
  states and an order's card;
- both test kits;
- every answer over HTTP, with and without htmx.

The spike ran in its own server, not the catalogue as D7.2's row said,
because a table needs handlers and an address (finding 14).

**Findings** ([server-state-design.md](server-state-design.md) §12.1):
20 of them. Those that reach D7.5's contract:
- the live address merged into a table's state requests;
- `HX-Trigger-After-Settle` for `Reply`;
- keyed ids for action triggers and bulk buttons, which asks `Menu` for
  an id;
- `Reply.Fail`;
- the action dialog's own markup and name;
- S21's shapes, and a menu item named by its label alone;
- pagers named after their tables;
- the selection's parameter name;
- enum filters as strings;
- a number renderer.

**Review** ([0014](reviews/0014-d7-2-spike.md)): Gemini 4 Argon (High),
about 246k tokens. 17 findings:
- twelve changed the spike or a fix, among them the redirect check, a
  rejected search taking the whole table, focus after a refresh, and the
  toast fix's second modal;
- four were rejected, after checking the pane and htmx's behaviour;
- three are new findings, 18–20.

**Fixed on the way**, outside the spike:
- forms' `FromRequest` read a spent body as a blank form;
- `toast.js` lost a toast that arrived as its dialog closed.

**Next.** D7.3 and D7.4 are drafted and wait for epistemer:
- handlers' [ADR 0005](https://github.com/epistemer/handlers/pull/15),
  with questions H1–H4;
- models' [ADR 0007](https://github.com/epistemer/models/pull/14), with
  questions M1–M5.

D7.5, the contract of actions and tables, follows their answers.

## 2026-11-22 — V7: v0.2.0

**Landed** (Claude):
- An API review of every exported identifier, checked both ways against
  the contracts:
  - Every function, type and method in theme, icons, elements, inputs,
    components, layout, catalog and catalogtest is in visual-interface.md.
  - Every function the contract names is in the code. The one exception,
    `Group`, is themeschema's, in its own module.
  - Run again after A5: the kernel's `Link` and `URL` are in interface.md
    §4A.
- CHANGELOG `[v0.2.0]`, with A5; a README section on building a page; the
  `ui` skill covers the visual packages and links.
- Released, in the roadmap's order:
  - ui `v0.2.0` was tagged on #28's merge;
  - #31 pointed `theme/themeschema` at it and dropped its `replace`;
  - `theme/themeschema/v0.2.0` was tagged on #31's merge.
- Checked through proxy.golang.org from a new module: `go get` of both
  works, a Button renders with a `ui.URL` link, and themeschema pulls ui
  v0.2.0.
- Merged on the way: #29 (D7.1's design, from another session) and #30
  (A5), both before the tag.

**Defaults taken** (epistemer's rule: an unanswered question takes its
default):
- §5.2 and §6.2 said the level words carry their own space, while §11 and
  the code render the space. The wording now follows §11. No behaviour
  changes.
- V15, forms' `Placeholder`: no change.
- D7.1's S7–S20 and S22 stand on their defaults.

**Next.** D7.2: the slice spike of the orders table (server-state-design
§12).

## 2026-11-22 — A5: links

**Landed** (Claude), to interface.md §4A and visual-interface.md §2.7 and
§13.4:
- `ui.Link` and `ui.URL` in the kernel, which still imports only templ and
  the standard library.
- `internal/links.Href` resolves a link: through `templ.URL`, and `""` for
  no address (nil, empty, or refused).
- The eight signatures take a `ui.Link`. Every golden is unchanged.
- Callers pass `ui.URL("…")` for literal addresses: stories, tests,
  examples, doc comments.
- No address keeps what an empty `templ.SafeURL` did before, with tests
  for each case:
  - Button and MenuItem stay buttons;
  - Link and Image render `Empty`;
  - Avatar shows the initials;
  - the last Crumb is the current page as text;
  - NavItem panics, as it did on an empty href.
- One addition the contract doesn't name: `Tab` with no address now panics,
  as `NavItem` does, under §2's rule that programmer mistakes panic at
  render. Before, it rendered `href=""`.

**Review** ([0013](reviews/0013-a5-links.md)): Gemini 3.8 Flash (High),
about 207k tokens. Five findings; four changed the code: typed nil
pointers are nil links, crumbs and value links resolve once, and more
no-address tests. Rejected: keeping `data:` and `blob:` images, which A5
gives up on purpose (ADR 0008); review 0008's allowance is superseded.

**Next.** V7: the release, on top of this.

## 2026-11-22 — D7.1: the design of links, actions and tables

A design session with epistemer: the needs of a server table and its
actions, a brainstorm, then the draft. No code.

**Landed** (Claude):
- [server-state-design.md](server-state-design.md): what the needs
  are, links, `ui/actions`, `ui/tables`, filters as a form, the
  pager, selection and bulk actions, transport, accessibility, the two
  test kits, and the spike's list.
- ADRs [0008](adr/0008-links.md) (an address is a link),
  [0009](adr/0009-actions.md) (actions are a logic layer, gated by their
  route) and [0010](adr/0010-tables.md) (generated columns, state in the
  URL, one response).
- The roadmap: D7 split into D7.1–D7.5, D8 for the second round, A5
  before V7, and the T milestones in outline.
- The inventory's "rows streamed over SSE" is withdrawn (ADR 0010).

**Decided by epistemer** (design §9): the permission comes from an
action's route (S1); models generates each view's columns (S2), as a kind
and plain values (S3); one handler and one response, no SSE for rows
(S4); handlers' builders return a link and every href in ui takes
`interface{ URL() string }` (S5); this round is tables and actions, and
v0.2.0 is tagged after it is reviewed (S6).

**Review** ([0012](reviews/0012-server-state-design.md)): Gemini 4 Argon
(High), about 93k tokens, and about 94k more on Argon (Medium) to repeat
three findings its answer had cut. Sixteen findings; fifteen changed the
draft. The largest: request attributes inherit, so they sit on the
table's controls and never on its region; a request action without
script needs a form, so the shells get one; a search box must not sit in
its own swap target; an answer retargets itself at a row instead of
sending rows out of band.

**Decisions taken for epistemer, on defaults** (S7–S22, design §9). The
ones most worth a look:
- S7: ui doesn't import handlers. It owns `Link` and the gate's type.
- S8: `Src` and `Image` take a link too.
- S22: a column's page options sit on `tables.Col`, not on models'
  column. This differs from the brainstorm's sketch
  (`c.Email.Searchable()`); the review argued it and Claude agrees.
  Either way the table a page declares decides which columns show and
  which are searched, sorted or filtered, which is what epistemer asked
  for; S22 is only which package's type carries the options.

**S21, decided by epistemer** later the same day: a disabled action must
be reachable to say why. At D7.5, after the spike, the lock gains a
second Button state that is `aria-disabled` and focusable (`Disabled`
stays native), and menus stop on disabled items.

**Amendment A5 is locked** (epistemer, the same day): the kernel's
`Link` and `URL`, and eight signatures of the visual packages, with
`Src` and `Image` in on S8's default. It is written into interface.md
(§4A, §10) and visual-interface.md (§2.7, §13.4). The code still takes
`templ.SafeURL` until the roadmap's item A5 is built, so **V7 waits for
it**; release PR #28 is open, and its API review will not match the
contract before then.

**Waiting on epistemer:** S7, S9–S20 and S22, or their defaults.

**Next**, in a coding session: build A5; then the slice spike
(D7.2), whose findings amend the design; then the handlers and models
amendments (D7.3, D7.4) and the contract (D7.5).

## 2026-11-22 — V6: ui/layout

**Landed** (Claude):
- `ui/layout` per §8:
  - Document, with lang and dir from `i18n.Code`, and `ColorSchemeOf`
    reading the cookie;
  - App, with the drawer toggle, NavItem, NavSection and ColorSchemeMenu
    (menuitemradio items under a Sun/Moon trigger);
  - Auth;
  - PageHeader: breadcrumbs, and actions only when they write something.
- `layout.css`: breakpoint 60rem; sizes in `em`, because the checker
  rejects `rem` outside media queries; a 3.5em bar that the drawer, the
  sticky column and the scroll padding start below.
- `layout.js`: the drawer, and the colour scheme with its cookie.
- Stories: `layout/app` (shell, dark-picked, no-nav, toast), `layout/auth`
  (sign-in, with errors), and `layout/page-header`. The app shell is the
  roadmap's full page of the toy shop.
- Kept from §8.2's list without fixing an order: the toggle sits before
  the brand, at the drawer's edge. The app renders the toggle and the nav
  only when `AppNav` is filled, and the brand and bar-end only when
  theirs are.

**Review** ([0011](reviews/0011-v6-layout.md)): Gemini 4 Argon (Medium),
about 63k tokens. Nine findings; eight changed the code.

**Checked in the browser pane**, at narrow widths through a 500px iframe,
because viewport emulation doesn't reach a hidden pane:
- the drawer: from the start edge in RTL, below the bar, focus on the
  first item; Esc returns focus to the toggle; an outside click, or a
  plain click on an item, closes it; a ctrl-click doesn't;
- Esc goes to an open menu before the drawer;
- the scheme menu: `<html>`, the cookie, `aria-checked`, the trigger's
  icon, and the sync on `pageshow`.

Not checked: closing the drawer when the screen widens. A hidden pane
fires neither `resize` nor `matchMedia` change events. The layout itself
is right either way, since the wide grid is CSS alone.

**Merged:** #25 (V4) and #26 (V5), after green CI and review 0010.

**Next.** V7: the v0.2.0 release.

## 2026-11-22 — V5: components

**Landed** (Claude):
- `ui/components`, moved from the spike and cut to §7:
  - Dialog: an outline default trigger, a required body, scroll
    containment, and an `Attrs` that keeps `id` and `aria-labelledby`;
  - the confirmation, with `autofocus` on Cancel;
  - Menu: `Attrs` on `<ui-menu>`, and `MenuItem.Submit(form)`;
  - navigation tabs, toasts and the detail list.
- The anchored menu CSS sits behind `@supports` and can be switched off
  with `<html data-ui-no-anchor>`. The catalogue's `anchor=off` uses that
  to test the script's placement.
- htmx 2.0.11 (Zero-Clause BSD) is vendored into the catalogue's assets
  for its stories only. `cmd/catalog` answers two demo requests with
  `ToastSwap`.
- The exception for `ToastSwap`'s `hx-swap-oob` (V18) is written into
  ADR 0005.

**Checked in the browser pane:**
- The htmx confirmation: a click asks before any request, then sends one;
  a select's change asks through `htmx:confirm`. Both answer with a toast
  out of band.
- Toasts: the timeout, closing, and focus moving to the next toast.
- The menu's own placement, running in a browser for the first time: RTL
  start edge, flipping above near the bottom, clamping in the viewport.
- The detail list's container query.

**What the check §7.5 asked for found:** a toast shown above an open modal
dialog is visible but inert, because the modal makes the rest of the page
inert, a later popover included. As §7.5 allowed, toasts now go into a
region inside the open dialog and move back when it closes. The script
notices the close through the dialog's `open` attribute (a
MutationObserver), not its `close` event, which waits for rendering
(finding 13).

The confirmation's click listener now skips fields that take input, so a
select that confirms its change isn't asked when clicked.

**Review** ([0010](reviews/0010-v5-components.md)): Gemini 4 Argon
(Medium), about 40k tokens. Twelve findings; eight changed the code, mostly
the toasts around modals (toasts already shown move into a modal that
opens, live regions are shown before they're filled, no pause flag), the
menu's own placement (clean measurement, inline flip, one per frame, the
gap from `--ui-space-1`), blank names, and checkboxes in the confirmation.
Checked again in the pane: toasts move into the confirmation and back and
still time out; the menu flips near either edge in RTL.

**Next.** V6: `ui/layout`, and `internal/spike` removed (already empty).
## 2026-11-22 — V4: inputs

**Landed** (Claude):
- `ui/inputs`, moved from the spike and cut to §6:
  - keys renamed to `ui.inputs.field.*` and unexported;
  - help above the control;
  - errors led by the `CircleX` icon and a hidden "Error:";
  - `ui-field-row` for checkboxes and passwords;
  - the password reveal, with `data-ui-reveal` in the script, hidden until
    `data-ui-ready`;
  - groups carry `aria-describedby`, help and error on their fieldset, and
    take `Attrs`.
- Conditions refresh on `pageshow`.
- Sign-in stories: a password, its errors, and a checkbox's help.

Checked in the browser pane: the reveal switches the input and
`aria-pressed`, swaps its icons, and a form reset puts both back.

The spike now holds only the components (V5).

**Review 0009** (Gemini 4 Argon (Medium), about 23k tokens): 7 findings.
Five changed the code:
- a hidden field takes `Attrs`;
- a group's error is described by its fieldset;
- passwords are hidden on `pagehide`;
- the reveal ignores a disabled input;
- the reveal button's styles.

Two were rejected: the space after "Error:" is the §6.2 versus §11 question
already flagged, and the `context` import is used.

**Next.** V5: `ui/components`.
## 2026-11-22 — V3: icons and elements

**Landed** (Claude):
- `ui/icons`: 22 icons, Lucide's paths with its licence (ADR 0007), and
  `Labelled`.
- `ui/elements`, built to §5:
  - Button moved from the spike, with `Label` and tones resolved against
    each component's default, so `Neutral` renders `data-tone="neutral"`
    and `Brand` on a button renders nothing;
  - Badge, Alert (four message tones, with an icon and a hidden level
    word; any other tone panics), Card with three slots, Avatar (initials
    or a picture, decorative or named), Spinner, Tooltip (a required
    trigger, Esc through the script), separators, Heading;
  - the value renderers, which fall back to `Empty`;
  - `Merge`, which now also joins `aria-controls`.
- Stories for every element: 26 goldens pass the ids, names and selector
  checks, and the reverse check on ui's CSS. The reverse check caught one
  dead rule (`.ui-button[data-tone="brand"]`).

Checked in the browser pane:
- the tooltip shows on focus, is named by `aria-describedby`, hides on Esc
  and comes back after focus leaves;
- `data-ui-ready` is set;
- the alerts are right in RTL and dark mode.

The spike's own elements and icons are gone. The spike's inputs and
components use ui's now.

**Review 0008** (Gemini 4 Argon (Medium), about 223k tokens): 14 findings.
Twelve changed the code:
- `data:` URLs in `Image`;
- tooltip Esc against open menus, and tooltips shown on keyboard focus
  only;
- a hoverable tooltip;
- `Merge` deduplicating one-sided lists;
- visible neutral hovers;
- validation of variants, sizes and tones;
- blank texts;
- initials with combining marks.

One was declined (keys differing by case in one map). One was rejected
against §11, which points to a contradiction in the locked text, below.

**For epistemer (locked text):** §5.2 says the alert's hidden level word
"carries its own punctuation and space". §11 says the words end with their
punctuation and that ui renders the space after them. The code follows §11,
so translators write "Erreur :" without a trailing space. The default is to
correct §5.2's wording to match.

**Next.** V4: `ui/inputs`.
## 2026-11-22 — V2: the catalogue and the checks

**Landed** (Claude):
- `ui/catalog`, moved from the spike and cut to §9:
  - `New` panics on bad names, duplicates and empty stories.
  - The theme is the app's to mount.
  - URLs are relative, and the index writes its relative Location itself,
    because `http.Redirect` would make it absolute from the path
    `StripPrefix` left.
- `ui/catalog/catalogtest`.
- uitest's `CheckNames` and `CheckSelectors` (A4), on `ui/internal/a11y`,
  which now takes class prefixes.
- ui's stories moved to `internal/stories` and run through
  `catalogtest.Check`, with the reverse check on ui's CSS.
- `cmd/catalog`.

Checked in the browser pane: relative links, 20 frames, and the token panel
with themeschema's key names.

**Clarification of §1 (not API):** the catalogue's token panel reads the
derived tokens through `ui/internal/themehook`, as catalogtest reads the
stylesheet. Review 0006 noted that §1's import table names the hook only
for catalogtest.

**Review 0007** (Gemini 4 Argon (Medium), about 42k tokens): 13 findings.
Twelve changed the code:
- `title` counts as a name;
- uitest's `Prefix` replaces the default;
- golden-safe variant names;
- the selector parser handles comments in strings, `:is`, `:where` and
  attribute operators;
- a trailing-slash mount works;
- pages are buffered;
- catalogtest has tests of its own.

**Next.** V3: `ui/icons` (Lucide, with an ADR) and `ui/elements`.
## 2026-11-22 — V1: `ui/theme`

**Landed** (Claude):
- `ui/theme`, moved from the spike and cut to visual-interface.md §3.
  - Everything but §3's identifiers is unexported: the token table, the
    colour maths and the derivation.
  - `Config`'s getters carry the `Theme` prefix.
  - The checks return declared errors, and a font check refuses CSS-wide
    keywords.
- `theme/themeschema`, a nested module, so cfgx stays out of ui's go.mod.
  - A toy shop's generated settings satisfy `theme.Config`, load the token
    table's defaults, and refuse a bad colour, font list or radius.
  - It builds against the repository's ui through a `replace` until
    v0.2.0 is tagged.
- `ui/internal/themehook` hands the joined stylesheet and the derived
  tokens to ui's own packages. The catalogue's token panel now asks it,
  with themeschema's key names. It is internal: the module table in
  visual-interface.md §1 names it for catalogtest, and the catalogue's use
  is the same kind.
- The spike now uses `ui/theme`, so there's one copy. jstest reads
  `theme/js/cond.js`, and CI runs themeschema in every per-module step.

**Review 0006** (Gemini 4 Argon (Medium), about 70k tokens): 10 findings.
Nine changed the code:
- a nil `Config` is refused;
- `//` and control characters are refused in the prefix;
- the cache key and stylesheet come from one snapshot of the config;
- the bundle is built once;
- `CheckFont` matches §3.2's five keywords exactly;
- boundary tests for fonts and radius;
- themeschema tests all eight keys and mutability.

The tenth is themeschema's `replace`: V7 now spells out the order for
tagging it after ui.

**Next.** V2: `ui/catalog`, `catalogtest`, and uitest's `CheckNames` and
`CheckSelectors` (A4).
## 2026-11-22 — D6: the visual packages' interface is locked

epistemer locked [visual-interface.md](visual-interface.md) with the
defaults of V1–V18. Those include:
- `…Spec` builders;
- `popovertarget` menus;
- keys `ui.<package>.<component>.<name>`;
- no `Action` type until D7;
- `Neutral` plus five accent tones;
- Lucide icons;
- the drawer for narrow screens;
- the `ToastSwap` exception to ADR 0005, still to be written into the ADR
  (V5).

uitest's `CheckNames` and `CheckSelectors` are amendment A4. The document
stays separate from interface.md, whose §10 points to it.

The roadmap gains milestones V1–V7: theme, catalogue and checks, icons and
elements, inputs, components, layout, release v0.2.0.

**Next.** V1, `ui/theme`.
## 2026-11-22 — Interface draft of the visual packages (D5)

**Landed** (this PR):
- docs/visual-interface.md: the interface of theme (with the nested
  `themeschema` module), icons, elements, inputs, components, layout and
  the catalogue, the ui script's contract and ui's i18n keys, for
  epistemer to lock at D6. On lock it folds into interface.md;
  interface.md itself is unchanged;
- review 0005;
- the roadmap's D5 ticked.

**What the draft settles** (each open choice is a question, V1–V18, with a
default):
- builders return `…Spec` values (finding 7);
- `theme.Config`'s getters carry the group prefix (`ThemeBrandColor()`),
  pinned with `GoName("Theme")`, and theme exports `CheckColor`,
  `CheckFont` and `CheckRadius` for cfgx's `.Validate`;
- ui's keys are `ui.<package>.<component>.<name>`; the spike's keys are
  renamed;
- no `Action` type in this lock (Q6): confirmation is attributes, and the
  table (D7) brings one action description with placements;
- uitest's `CheckNames` and `CheckSelectors` are amendment A4, proposed;
- forms' `Placeholder` fallback: no change proposed (V15).

Every piece the spike didn't prove is marked, and §14 lists them: tabs,
toasts, the detail list, layout, most elements, `themeschema` and
`catalogtest` among them.

**Review 0005** (Gemini 4 Argon (High), about 97k tokens, the milestone's
one Argon (High) run; Gemini 3.8 Flash (Low) restated three cut findings):
18 findings, 5 blocking. All handled, two answered rather than taken
(file kinds are forms' file input, not D7's uploads; V15's default stays).
The ones that changed the design:
- the toast region is a manual popover, so it shows above a modal
  dialog, and each toast is a `<ui-toast>` element;
- the app shell's narrow-screen drawer is driven by the ui script through
  `aria-expanded`, not a popover;
- an unknown asset release is a 404 again, as spiked: serving the current
  files would mix modules of two releases;
- a `Neutral` tone, so a neutral Cancel button can be expressed;
- a required slot left unfilled panics.

**Waiting on epistemer:** the D6 lock of visual-interface.md, with
answers to V1–V18 or their defaults.

## 2026-11-22 — Guidance cross-check of the spike

epistemer upgraded Node to 24, so the `modern-web-guidance` tool now runs.
Its guides for menus, dropdown placement, dialogs, dark mode, validation
and toasts were checked against the spike (visual-design.md §11,
finding 20). Most of the spike's choices hold. Four corrections go to D5:
- Browser support: anchor positioning has limited availability (Firefox
  lacks it), and popover is only newly available. ADR 0004's figures are
  amended.
- Menus: `commandfor` triggers and native `focusgroup`, and a fallback
  placement that flips and clamps.
- Fields: hints above the control, and an "Error" text alternative on
  error messages.
- Dialogs: scroll containment, and `autofocus` on the confirmation's
  Cancel.

## 2026-11-22 — Design of the visual packages (D1–D3)

**Landed** (this PR):
- docs/ui-inventory.md (D1);
- ADR 0004 (ui's own CSS) and ADR 0005 (client behaviour, proposed);
- docs/visual-design.md (D3 draft);
- review 0002;
- the roadmap's D track (D1–D7).

**Decided by epistemer (2026-11-21).** After a brainstorm on four axes
(volume, atomic granularity, splitting logic from UI, a configurable
theme), ui ships its own CSS, written in modern CSS, with no CSS
framework. Claude's reading of the other axes is in visual-design.md §2:
- coverage instead of volume;
- layers with one dependency rule instead of atomic design's vocabulary;
- splitting logic from the view only where there is logic;
- only tokens as configuration.

**Storybook or our own catalogue.** templ ships `templ/storybook`, which
runs Storybook's server mode. Claude recommends our own catalogue
(visual-design.md §8, Q8):
- `templ/storybook` brings Node back (`npx sb init`, `npm run
  build-storybook`).
- Its arguments are only text, booleans, ints, floats and objects. ui's
  components take `i18n.Ter`, enums, slots and context values, so every
  story would need a hand-written wrapper anyway.
- It adds `rs/cors` and `x/mod` to go.mod.
- Storybook's server mode is a less maintained corner of Storybook:
  `@storybook/server-webpack5` is at 9.1.x, with no word on version 10.
- Our own registry drives goldens, id and name checks inside `go test`.

**Review 0002** (Gemini 4 Argon (High), about 71k tokens; Argon was out of
cooldown): 19 findings. Two were rejected after checking:
- Generated ids are process-wide, so htmx swaps don't collide.
- Depending on models' interfaces is epistemer's chosen direction.

Six blocking findings changed the design:
- Tailwind v4's Preflight would beat ui's layers unless ui sits after
  `base`.
- A CSS-only popover fallback can't anchor in the top layer.
- HTML keeps the first of two duplicate attributes, so behaviour
  attributes are merged in Go.
- A rendered `aria-expanded` goes stale.
- Per-row confirm dialogs break inside menus and forms; one shared dialog
  replaces them.
- `embed` can't reach sibling packages, so all CSS lives in `theme/css/`.

Q2's default moved from variadic options to builders, as in forms.

**Tools.**
- The `modern-web-guidance` skill can't run here: its package needs Node 22
  or newer, and this machine has Node 20.20.2 (snap). The browser-support
  claims in ADR 0004 come from web searches: invoker commands reached
  Baseline in December 2025, anchor positioning in January 2026 (Firefox
  147).
- `templ/storybook` was read in the module cache (v0.3.1118).

**Decided by epistemer (2026-11-22),** each on its default:
- Q2: components take options through builders, as in forms;
- Q3: variants in markup are data attributes;
- Q4: the accent colours, font families and radius scale can change at run
  time;
- Q7: ADR 0005 is accepted.

Q1, Q5, Q6, Q8 and Q9 stand on their defaults, open to change until the
D6 lock.

**D4 part 1** (PR #17, Claude):
- **theme:** the token table; OKLab and WCAG maths; accent partners derived
  for contrast; the stylesheet joined in layers under one hash; the
  run-time theme stylesheet; ADR 0004's CSS checks.
- **elements:** the Button builder and attribute merging.
- **a11y:** the names and selector checks.
- **catalog**, and Button stories.

Findings are in visual-design.md §11. The two that changed the design:
- Shades are derived in Go, away from the on-colour.
- Mixing is in OKLab, not OKLCh.

Checked in the browser pane:
- LTR, RTL, light and dark;
- RTL mirroring;
- live re-theming under a strict CSP, with no violations.

**Review 0003** (Gemini 4 Argon (Medium), about 71k tokens): 20 findings,
all handled. The main ones:
- the catalogue's unescaped URLs;
- a possible panic in `Derive` on admin input, now replaced by a stepping
  loop and proven by a sweep of 5,832 colours;
- disabled links still reaching htmx;
- gaps in the CSS checker and the names check;
- the selector check comparing classes and attributes separately.

**D4 part 2** (PR #18, Claude):
- **inputs:** a field rendered from `forms.Control`: label, help and error
  wired by generated ids, `aria-invalid`, `dir="ltr"` for email, the
  condition handed to the script.
- **components:** Dialog with slots and `DialogClose`, the shared
  confirmation, Menu with `<ui-menu>`.
- **ui script:** the condition evaluator, the menu, the confirmation.
- **internal/jstest** (ADR 0006): runs the evaluator against forms' 21
  vectors through goja, in a module of its own.

Checked in the browser:
- conditions showing and hiding fields;
- the menu's keyboard, focus and anchoring in LTR, RTL and inserted rows;
- Dialog's open and close, with focus returning to the trigger;
- the confirmation: cancel; and confirm, which submits once.

Bugs found that way, all fixed (visual-design.md §11): `this.popover` on a
custom element, a select without an empty option, and a confirmation
waiting on a deferred `close` event.

**Review 0004** (Gemini 4 Argon (High), about 80k tokens): 14 findings,
plus a verdict that §11's conclusions needed correcting before D5. Two
were rejected after checking:
- htmx forms don't double-confirm;
- relative units are allowed by ADR 0004.

The rest were fixed and checked again in the browser:
- the confirmation rebuilt as one capture-and-replay path;
- `refresh` no longer enabling what the app disabled;
- an htmx swap inside a form now refreshed;
- groups as fieldsets that carry their conditions;
- a three-state toggle as a Yes/No select;
- `multiple` for files, and the server's ticked rule for checkboxes;
- a textarea's leading newline kept;
- disabled menu items, arrow keys on the trigger, and typeahead.

Claude's own reading of forms' bind code found one more gap, which the
reviewer missed: the client read `["fixed", " "]` as absent and the server
as "fixed". Two vectors were added, and both evaluators pass them.

D4 is done.

**For epistemer (API):** forms' `Control.Placeholder` falls back to the
label (finding 12), so a renderer can't tell an explicit placeholder from
none. ui works around it by comparing texts. Exposing whether one was set
would be a forms amendment.

**Next.** D5: interface.md sections for what Q9 locks, built from the
spike, with a cross-model review.

## 2026-11-21 — v0.1.0

**Landed.** PR #13 (F6.1), PR #14 (R.1), PR #15 (release review fixes),
the CHANGELOG, the tag, and the global `ui` skill. Every roadmap item to
v0.1.0 is done.

- **F6.1** (Gemini 3.8 Flash High, about 205k tokens; reviewed by Claude,
  one snippet fixed): forms godoc examples that run as tests, the README
  guide for declaring and handling a form, `forms/rule/CONTRIBUTING.md`.
- **R.1** (Claude): docs/api-review.md. All 228 exported identifiers are in
  interface.md, every func signature matches, every identifier is
  exercised by a test; a new test pins §5.10's default kinds.
- **Release review** (Gemini 4 Neon XHigh, about 261k tokens; Argon was in
  cooldown, so the strongest available ran): 19 findings, two rejected
  after checking (flushing does reach templ's buffer; the root package has
  its doc.go). The rest fixed with tests and recorded as **amendment A3**:
  junk list keys at any depth, a POST whose query net/http refuses,
  checkbox state before Bind, an unreadable Submit and sub-forms, Enum with
  foreign options, Options kinds, root When, NaN and negative bounds,
  `*/*`, `Matches`' pattern portability, `URL` host names, uitest on whole
  pages and ids with white space, the `-update` flag, collect-pass order.
- **Models this session** (agy): Gemini 3.8 Flash (High and Medium) for
  delegated leaf items and small reviews, Gemini 4 Neon (Medium, High,
  XHigh) standing in for Argon, which was in quota cooldown all session.

**Waiting on epistemer.** Amendments A1–A3 (§10) are clarifications Claude
made as owner; epistemer may overturn any of them. Nothing else.

**Next.** v0.1.x fixes as they come; the next ui packages (icons,
elements, inputs, components, layout) start from their own designs.

## 2026-11-21 — Forms F5 (nesting, Control, formstest) and kernel M5.1 (docs)

**Landed.** PR #11 (F5) and PR #12 (M5.1). The kernel is feature-complete
for v0.1.0 (M1–M5.1); forms has F1–F5.

- **F5** (Claude). A form is a tree of fields, groups and lists. Groups
  and lists post under paths; lists bind sparse indices, renumber, honour
  limits, and expose a template row at `__i__`. Activity and cycle checks
  follow container chains; conditions can't reach into a list's items
  from outside. `Control` is the typed-free view for renderers; formstest
  has `Submit`, `Errors`, `AssertLabelled`. examples/shop has the
  promotion form of forms-design §11.2 (conditions, two groups, a list
  with conditions inside items).
- **F5 review** (Gemini 4 Neon High, about 86k tokens): junk list indices
  could trigger `ErrMaxItems` and push out real items; the building flag
  that lets a list declare items after Bind covered the whole form; list
  items accepted `When` and ignored it; an inactive group kept its error;
  `AssertLabelled` skipped empty lists; a template row inherited its
  list's inactivity, so a renderer would emit it disabled. All fixed with
  tests, recorded as **amendment A2** (clarifications; epistemer may
  overturn them). staticcheck caught an unused test variable in CI.
- **M5.1** (Gemini 3.8 Flash High, about 277k tokens; reviewed by
  Claude): godoc examples that run as tests for Provider, ID, slots and
  uitest; the package overview; README guides for writing and filling a
  slotted component, with HTML from a real run. Claude corrected one name
  (`Provider.Provide`).

**Next.** F6 (forms docs: godoc examples, README guide, the rule
contributor note), then R.1 (API review against interface.md) and R.2
(CHANGELOG, v0.1.0, the `ui` skill).

## 2026-11-21 — Kernel M4 (slots) and forms F4 (conditions)

**Landed.** PR #9 (F4) and PR #10 (M4). The kernel's milestones M1–M4 are
complete; forms has F1–F4.

- **M4** (Claude: M4.1–M4.4). `NewSlot`, `NewSlotOf`, `Slotted`, `Place`,
  `Filled`, `Value`; lexical lookups in fill content (rule 5); the five
  errors, each naming the slot's declaring line; `ErrInBlock` from
  `Provide`, `Scope` and `Place` in a block. Go reports a package-level
  initializer's line as `<autogenerated>:1` when a cross-package call is
  inlined into it, so `NewSlot` and `NewSlotOf` are `//go:noinline`.
- **M4.5–M4.6** (Gemini 3.8 Flash High, about 278k tokens; reviewed by
  Claude): shop components with goldens and `CheckIDs` (cart modal,
  dropdown, an order table whose rows put their actions in a dropdown's
  fill and target their own keyed ids, a product card dropping an empty
  footer), and benchmarks below. Allocations per render do not grow with
  the fill: 26 for a small fill and for one 100× larger.
- **M4 review** (Gemini 4 Neon High, about 77k tokens): templ buffers a
  block's output, so stray content before another collect-pass error was
  never seen, against §9.1's first-error rule. The kernel now flushes the
  block's buffer before reporting its own errors. Also: the sink's first
  stray content and a block that drops a write error, nil and zero slots,
  the declaring frame matched by import path. All fixed with tests.
- **F4** (Claude). `Cond`, `When`, cycle detection, the wire format, 21
  conformance vectors in `forms/testdata/cond` for a client evaluator.
- **F4 review** (Gemini 4 Neon High, about 60k tokens): a rule could read a
  later inactive field's stale value (now every inactive field is cleared
  before any rule); a checkbox's `Eq` disagreed with `Filled` for an "on"
  submission (both now read its value); cycle checks were exponential on
  chains of `In` (now linear). All fixed with tests.

**M4.6 benchmarks** (2026-11-21, Intel(R) Core(TM) i5-5300U CPU @ 2.30GHz)

```
goos: linux
goarch: amd64
pkg: github.com/epistemer/ui
cpu: Intel(R) Core(TM) i5-5300U CPU @ 2.30GHz
BenchmarkThreeSlots-4   	  403431	      4749 ns/op	    1833 B/op	      40 allocs/op
BenchmarkThreeSlots-4   	  307603	      3820 ns/op	    1833 B/op	      40 allocs/op
BenchmarkThreeSlots-4   	  367142	      3088 ns/op	    1833 B/op	      40 allocs/op
BenchmarkNestedFive-4   	  104952	     14609 ns/op	    5468 B/op	     118 allocs/op
BenchmarkNestedFive-4   	   96424	     15421 ns/op	    5468 B/op	     118 allocs/op
BenchmarkNestedFive-4   	   77715	     16352 ns/op	    5469 B/op	     118 allocs/op
BenchmarkFillSize/small-4         	  457353	      2311 ns/op	    1208 B/op	      26 allocs/op
BenchmarkFillSize/small-4         	  564014	      2783 ns/op	    1208 B/op	      26 allocs/op
BenchmarkFillSize/small-4         	  527125	      2556 ns/op	    1208 B/op	      26 allocs/op
BenchmarkFillSize/100x-4          	  349038	      3696 ns/op	    1208 B/op	      26 allocs/op
BenchmarkFillSize/100x-4          	  329400	      3462 ns/op	    1209 B/op	      26 allocs/op
BenchmarkFillSize/100x-4          	  341342	      4285 ns/op	    1209 B/op	      26 allocs/op
PASS
ok  	github.com/epistemer/ui	16.413s
```

**Next.** Kernel M5.1 (docs and README guides) and forms F5 (groups,
lists, Control, formstest), then F6 and the v0.1.0 release items.

## 2026-11-21 — Kernel M3 and forms F3

**Landed.** PR #7 (F3, conversion) and PR #8 (M3, the test kit).

- **F3.** `Conv`, `As`, `Number`, `Parsed`. Rules run stage by stage, and
  an earlier stage's rule wins over a later conversion error. `Number`
  picks its parser once per field (no reflection per call). examples/shop
  wraps `Parsed` as `money.Decimal`; 0.10000000000000000001 binds exactly.
- **M3.** `Render`, `RenderErr` and `Context` (Claude); ADR 0003 accepts
  golang.org/x/net/html for uitest only, and a test checks the kernel
  still links none of it. `Golden` with its normaliser and `CheckIDs` were
  delegated to Gemini 3.8 Flash (High), about 327k tokens; Claude reviewed
  them and made the normaliser escape text, so text that looks like markup
  never reads as an element.
- **Review** of F3 and M3.1: Gemini 4 Neon (Medium), about 33k tokens. A
  nil interface value between conversion stages could panic on user input;
  `As` after `Set` desynchronised value and text. Both fixed, with the
  tests it asked for; `Render` now derives from `t.Context()`.

**Next.** Kernel M4 (slots), the kernel's largest milestone, and forms F4
(conditions).

## 2026-11-21 — Kernel M2 and forms F2

**Landed.** PR #5 (M2, element ids) and PR #6 (F2, the forms core).

- **M2.** `NewID`, `Scope`, `Get`, `Part`, `Key`, injective escaping,
  `IDSource`, `Sequence`, `WithIDs` and the process source (6 random
  base-36 characters, rejection-sampled, and a base-36 counter). 640,000
  ids from 64 goroutines without a duplicate under -race. An exported
  `ErrBadToken` was drafted and removed before review: the locked
  interface has none, so a bad token is a plain error naming the source.
  M2.3's fuzz tests were written by Gemini 3.8 Flash (Medium, about 110k
  tokens) and strengthened by Claude after review (strict decoding, two
  independent parts, hyphenated names).
- **M2 review**: Gemini 4 Neon (Medium), about 36k tokens. No critical
  finding; a duplicate id drew tokens before it was refused, the random
  prefix had a modulo bias, and tests lacked K3/K8 cases. All fixed.
- **F2.** `Form`, `Field[T]`, `Source`, the non-generic constructors, and
  `Enum` and `Options`, pulled forward from F3.2 because the store example
  needs them. `examples/shop` has a hand-written stand-in for generated
  models and the store form of forms-design §11.1, tested through its
  create, invalid, service-error and edit paths and in two locales. The
  handlers in the example redirect by hand: wiring them to handlers'
  generated routes is for the F6 example.
- **F2 review**: Gemini 4 Neon (High), about 93k tokens. Ten findings, all
  valid. The serious one: `Options()` with an empty list switched
  membership checking off, so any value passed. Also: conversion errors
  appeared only at Validate, an `Enum` let rules read an unchecked value,
  `Submit` didn't refuse a second call when the request was unreadable.
  All fixed with tests.
- A force-push after a rebase was blocked by the session's safety checks;
  branches now take main by merge.

**Models.** Argon stayed in quota cooldown all session; Neon (High) and
Neon (Medium) stood in for Argon (High) and Argon (Medium).

**Next.** Kernel M3 (test kit) and forms F3 (conversion: `Conv`, `As`,
`Number`, `Parsed`).

## 2026-11-21 — Forms F1: rules

**Landed.** PR #3 (F1.1) and PR #4 (F1.2). `ui/forms/rule` is complete for
v0.1: `Rule[T]`, `New`, `Err`, `Check`, `Attrs`, the twenty declared
defaults, and the whole catalogue of interface §6.2.

- **Amendment A1** (clarification, Claude): error texts follow errors'
  convention, lower case with no final period. epistemer may overturn it.
- `NotBefore`/`NotAfter` were written by Claude with an internal hook
  (`forms/internal/hook.DateOnly`) through which forms makes them compare
  calendar dates on a Date field and emit date attributes (§9.4).
- F1.2 was delegated to Gemini 3.8 Flash (High) in a worktree outside the
  repository, about 229k tokens. Claude reviewed it: correct;
  Claude tightened the no-compile test so each case names the
  compiler error it expects.
- F1.1's review (Gemini 3.8 Flash High, about 187k tokens; Argon still in
  cooldown): the date-only hook kept datetime attributes, errors showed the
  bound in its own zone, and `run` used a type assertion. All fixed, with
  tests for every default error.

**Next.** Kernel M2 (element ids) and forms F2 (the core), in parallel.

## 2026-11-21 — M1: context values

**Landed** (PR #2). `Provider[T]` (NewProvider, Provide, With, Value) and
the internal `block` helper that every kernel component uses for K3.

- Values are boxed in the context, so a provided nil interface value wins
  over the default (found by review).
- A padding byte keeps providers of zero-sized types distinct (K8).
- Review: Gemini 3.8 Flash (High), about 193k tokens (Argon in cooldown).
  Five findings: the nil-interface bug and three missing tests were fixed;
  "missing package" was wrong (it is on main); `ErrInBlock` in `Provide` is
  M4.4's, once the collect pass exists.

**Next.** Forms F1 (rules), then kernel M2 (element ids).

## 2026-11-21 — M0: the repository, the designs, the interface draft

**Before starting.** The two designs existed only as Google Docs ("neozp ui
kernel roadmap", 2026-11-17; "neozp forms API design", 2026-11-16). Checked
against neozp as it stands:

- Still true: Go 1.27.4 is installed and its spec allows type parameters on
  methods; templ v0.3.1118 is the latest release; auth's CSRF needs no token
  on a form (auth D13); errors' `Key`/`Key1`, `Invalid` (400), `T`, `All`,
  `KindOf` are as forms uses them; nothing in neozp carries a time zone.
- Drift, now fixed in the docs (brief §9, forms-design §15): forms moves
  into this module; forms adopts models' `option.SelectOption` (models
  ADR 0006); error keys follow `errors.<area>.<name>`; the forms examples use
  handlers' `net/http` admin handlers instead of echo; the JSON source is
  dropped (handlers' API validates through oapi-codegen); the kernel's
  v1.0.0 is gated on neozp alone; the kernel's claim that `net/http` turns
  a panic into a 500 was wrong (it aborts the connection).
- The forms design's examples use the toy shop.

**Decided by epistemer (2026-11-21).**

1. One module, `github.com/epistemer/ui`, Go 1.27: kernel = root package
   `ui` (+ `ui/uitest`), forms = `ui/forms` (+ `rule`, `formstest`).
2. The repository is delegated to Claude until v1.0.0 on the terms of
   ownership.md; interface.md's lock and API design stay epistemer's.
3. Catalogue rules carry declared errors, overridable with `.Err(err)`.
4. forms consumes `option.SelectOption`; its own `Option[T]` goes.
5. The other defaults of both designs are accepted (brief §8,
   forms-design §14).

**Landed.**

- M0.1: go.mod (Go 1.27, templ v0.3.1118), LICENSE, doc.go, CLAUDE.md, CI
  (gofmt, `templ generate` drift, build, vet, staticcheck, tidy,
  `go test -race` on Linux, macOS and Windows), `examples/shop` module.
- M0.2 (docs): brief.md, forms-design.md, roadmap.md (kernel M1–M5 and
  forms F1–F6 as independent tracks after M0), ADR 0001 (kernel primitives),
  ADR 0002 (forms model), ownership.md, interface.md (draft).
- M0.3: `internal/templcontract` pins K3 (a Go component that renders its
  block without `ClearChildren` leaks it to a children-rendering component
  inside; one that clears does not) and the collect pass's premise (a block
  of only calls, `if` and `for` writes only white space). Both pass on
  v0.3.1118.
- M0.3 compiler spike (Go 1.27.4, throwaway module, not committed): all
  compile — `As[U]` on `Field[T]`; `f.Number[int32]("n")` promoted through
  an embedded `*Form`; `PT` inferred in `Parsed[Dec]`; `Int().Is(Min(0))`;
  `is := f.Type.Eq`; `Enum` over `~string` + SelectOption; `Group` inferring
  `G`. Refused as intended: `Bool().Is(MaxLen(5))`. Also refused:
  `Number[int32]().Is(Min(0))` — a bound's type comes from its argument, so
  int32 fields write `rule.Min[int32](1)`. No fallback needed; interface §5.3
  records it.

- Cross-model review of interface.md ([review 0001](reviews/0001-interface-draft.md)):
  Gemini 4 Neon (High), about 71k tokens — Argon was in quota cooldown for
  4.6 hours, so the strongest available Gemini ran. 18 findings, all valid;
  resolved as interface §9 (behaviour in detail) plus fixes in §1, §5.1,
  §5.3, §5.7, §6.2 and §8. Two claims confirmed by a second spike: `Parsed`
  needs the wider constraint to accept `big.Int`, and `rule.MinItems(1)`
  cannot infer `T`.

**Lock.** epistemer locked interface.md on 2026-11-21, including the items
marked *(new)*, §9 and `Parsed`'s wider constraint. From here, a change to
what an app writes is an amendment (interface §10).

**Next.** Kernel M1 and forms F1, in parallel.

**Was waiting on epistemer** (now done): the lock of interface.md. Its new items, not in
either design, are marked *(new)*: formstest's API (§7), the error keys and
texts of the catalogue and of forms (§5.9, §6.3), and the condition
operator names on the wire (§5.7). Also new since the designs: §9's
behaviour in detail, and `Parsed`'s wider constraint (§5.3).
