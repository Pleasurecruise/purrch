# ADR-0002: X11 Input Through RECORD With xgb

## Context

`app/internal/inputhook` reads global input on X11 with the RECORD extension through
`jezek/xgb`. RECORD answers one `EnableContext` request with a stream of replies; xgb
expects one reply per request.

## Decision

The data connection is an xgb connection over a `net.Conn` wrapper, `recordTap`. xgb does
set-up, authentication and the extension's requests. Once recording starts, the wrapper
frames what the server sends: replies go to `inputhook`, which keeps only edges and
special keys; errors and events go on to xgb.

## Consequences

- No hand-written X11 protocol, no cgo, no libXtst.
- The wrapper depends on X11's framing (32-byte units plus reply lengths), which the
  protocol fixes.
- RECORD sees only X clients, so under Wayland `inputhook` reads `/dev/input` instead.
