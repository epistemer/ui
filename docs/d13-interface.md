# Amendment A14: neozp D13

Four additions and one release-time change, decided by epistemer on
2026-12-02 (neozp D13, [decisions](https://github.com/epistemer/neozp/blob/main/docs/decisions.md)),
all from Confab's findings. Each is additive: nothing existing changes.

## 1. Reply's toast has a tone (F34)

`components.ReplySpec` keeps `Toast(text)`, which is information, and gains
`Success(text)`, `Warning(text)` and `Error(text)`. The last call wins. Each
carries its level to the request's `Flash` across a redirect (`Go`, and `Else`
without htmx) at the levels `"success"`, `"warning"` and `"error"` (`Toast`
stays `"info"`), and its tone to the toast written in place (`Else` with
htmx): `data-tone` is `success`, `warning` or `danger`. `Error` is a message
beside a change that happened; `Fail` still refuses the change.

## 2. A catalogue variant has a context (F46)

`catalog.Variant` gains two optional fields:

- `Context func(ctx context.Context, locale string) context.Context`:
  the context the variant renders in, so an app gives it its translator,
  locale, actions gate and flash. Without it a variant renders in a bare
  context, as before.
- `Locales []string`: the locale codes to show the variant in. Empty, it is
  shown once, with locale `""`. Each matches `catalog.LocaleCode` (letters,
  digits and `-`, starting with a letter or digit: `ar`, `pt-BR`), none
  repeated without regard to case, and `Locales` needs a `Context` to give
  them to.

`catalog.New` panics on a violation. The served catalogue shows a block of
frames for each locale (`frame?…&locale=ar`), and a frame for a locale the
variant doesn't show is a 404; the frame's `<html lang>` is the locale.
`catalog.New` copies its stories' `Variants` and `Locales`, so a later change
by the caller can't add a locale it never checked. `catalogtest.Check` also fails a `Locales` without a `Context` and a locale that isn't a `LocaleCode`, as `New` panics on them. It renders each variant in
each locale, in the context it gives, and keeps a golden for each:
`<package>-<name>-<variant>-<locale>.golden.html`; a variant without `Locales`
keeps its golden's name. `Variant.Shown` and `Variant.Rendered` are the two
helpers both use.

## 3. A remote source's label is a function (F78)

`remote.Source.Label(func(R) string)` names a row by a function of it, as
data (`i18n.Static`): `"Name <email>"`. It is what `Serve` shows and
`LabelOf` answers. The label column from `New` still names the default
`Search` and `Sort` columns. It is a builder like `Search`: it panics on a
nil function and after the source's first use.

## 4. A QR code (F54, ui's half)

`components.QR(text).Label(name).Secret(label, key)`: see
[ADR 0018](adr/0018-qr-code-encoder.md). `Label` is required (the picture's
accessible name); `Secret` is optional and shows the key as text beside the
code. `ErrQRTooLong` for a text no code holds. `.Attrs` as the other
components. No script.

## 5. `ui/remote` skips the total (models' `Query.NoTotal`)

`ui/remote` sets `listing.Query.NoTotal` (models v0.6.0, its A6) on the
listing `Serve` and `LabelOf` ask for, so neither pays a `COUNT(*)` whose
answer it never reads; ui requires models v0.6.0. A list function that
doesn't read it is unaffected.
