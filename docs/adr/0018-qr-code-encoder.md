# ADR 0018: a QR code is server-drawn SVG, encoded by rsc.io/qr

| | |
|---|---|
| Status | Accepted by epistemer on 2026-12-02, with the decision of neozp D13 (auth F54: ui ships `components.QR`) |
| Date | 2026-12-02 |
| Roadmap item | X2 |
| Deciders | epistemer decided that ui ships a QR component for an otpauth URI; Claude chose the encoder |

## Context

An authenticator app enrols by scanning a QR code of an `otpauth://` URI.
Confab drew none (F54): the page showed the secret as text. neozp D13 puts
`components.QR` in ui, with the browser script for passkeys in auth.

The component must work without script (ADR 0005), keep ui's one small
script under its budget, and be readable to a screen reader.

## Options

1. **Write the encoder in ui.** A QR encoder needs Reed-Solomon over GF(256),
   mask scoring, format and version information and the alignment patterns:
   about 300 lines that fail silently, as a code that doesn't scan. ui has
   no QR decoder to test against.
2. **`rsc.io/qr`** (chosen). Russ Cox's encoder, BSD-licensed, frozen at
   v0.2.0, no dependencies beyond its own packages, tested against
   libqrencode. `qr.Encode(text, level)` returns the grid (`Size`, `Black`).
   ui keeps the drawing.
3. **`github.com/skip2/go-qrcode`**. The same job with a PNG writer ui
   doesn't use, and a repository nobody has changed since 2020.

## Decision

Option 2. `components.QR(text).Label(…).Secret(label, key)` renders one
`<figure>` holding an inline SVG (`role="img"` with `aria-label`) of one
`<path>`, row runs as rectangles, inside the quiet zone of four modules the
standard asks, and, when a secret is given, a `<figcaption>` with the key in
groups of four, as text. Error correction is level M. A text too long for
the largest code is `ErrQRTooLong`; a missing label panics, as `DetailRow`
does.

The code is dark on light in both colour schemes and under forced colours,
which scanners need: the SVG draws its own white ground (`<rect>`) and black
modules, so it is right alone, printed or saved, and `.ui-qr` sets
`forced-color-adjust: none`. The stylesheet reads no literal colour.

## Consequences

- ui's root module gains one dependency (`rsc.io/qr`), which adds no
  dependency of its own.
- No script and no change to the 36 KiB budget.
- Tests compare the drawn path with the encoder's grid, module for module.
  Whether a phone scans it is checked by hand.
