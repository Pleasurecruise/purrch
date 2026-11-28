# Plugins

Purrch's plugin system: the process model, the wire protocol (version 1), the manifest,
the capabilities, the view model and the signed catalog. The protocol has a Rust
reference SDK; a plugin written against protocol version 1 speaks the same frames and
messages to Purrch. The host and the Go SDK are written in Go.

When Purrch diverges, record it in "Divergences" below.

## Process Model

- A plugin is a separate executable. It is never loaded into the Purrch process.
- The host starts it with stdin and stdout as pipes. Stdout carries only protocol frames;
  a plugin logs to stderr.
- A crash or hang in a plugin cannot take down Purrch. The host stops a plugin that
  breaks the protocol.
- Plugins can be written in any language. Purrch provides a Go SDK; the Rust reference
  SDK produces compatible plugins.

## Wire Format

- Each frame is a 4-byte little-endian length followed by that many bytes of UTF-8 JSON.
- A frame is at most 262,144 bytes (256 KiB). Larger frames are an error.
- The host sends a `Request { sequence, message }`; the plugin answers each request with
  exactly one `Response { sequence, result }`, where `result` is either a `PluginOutput`
  or an error string.
- The JSON is what Rust's serde writes, and Purrch's matches it byte for byte (tested
  against frames recorded from the reference SDK):
  - A request is `{"sequence":7,"message":{"type":"tick","elapsed_ms":1000}}`: host
    messages are tagged inside, with their fields next to `type`.
  - A response is `{"sequence":7,"result":{"Ok":{…output…}}}` or
    `{"sequence":7,"result":{"Err":"handshake required"}}`.
  - View nodes are tagged inside too (`{"type":"button","id":…}`); config values,
    plugin icons and status icons are tagged beside (`{"type":"text","value":"…"}`).
  - Byte fields (`state`, RGBA icons) are arrays of numbers, maps are sorted by key,
    and nothing is HTML-escaped.

## Handshake

1. The host sends `handshake { protocol_version, id }`.
2. The plugin accepts only if it has not handshaken yet, `protocol_version` is `1`, and
   `id` equals its own id. Otherwise it returns `"incompatible plugin handshake"`.
3. Any message before a successful handshake is answered with `"handshake required"`.

## Host Messages

| Message | Value | Meaning |
|---|---|---|
| `handshake` | `protocol_version`, `id` | See above |
| `start` | `config`, `state` (bytes) | Start with saved configuration and state |
| `tick` | `elapsed_ms` | Periodic time step |
| `input_events` | `events`, `overflow` | Ordered physical input edges (capability `input_events_v1`) |
| `input_activity` | `elapsed_ms`, `activity` | Anonymous input counters (capability `input_activity_v1`) |
| `action` | `id` | The user pressed a plugin button |
| `preview` | `key`, `value` | The user is previewing a select option |
| `configure` | `config` | Configuration changed |
| `locale` | `locale` | Resolved locale tag (capability `localized_views_v1`) |
| `reset` | | Reset plugin state |
| `pause`, `resume` | | The cat was hidden or shown from the tray |
| `stop` | | The plugin answers, then exits |

## Plugin Output

Every response carries a `PluginOutput`:

| Field | Type | Limit |
|---|---|---|
| `model` | `PluginView` shown on the pet | 16 nodes |
| `settings` | `PluginView` shown in settings | 16 nodes |
| `config` | map of key → `ConfigValue` | 64 entries; text values ≤ 4096 bytes |
| `state` | bytes, persisted by the host | ≤ 65,536 bytes |
| `errors` | list of `{ id, message }` | ≤ 8; unique ids; message ≤ 1024 bytes, no control characters |

`ConfigValue` is one of `boolean`, `integer` or `text`.

## View Model

A `PluginView` is `{ anchor, nodes }`. `anchor` is one of `top_left`, `top_right`
(default), `bottom_left`, `bottom_right` around the pet.

| Node | Fields | Limits |
|---|---|---|
| `text` | `text` | ≤ 1024 bytes |
| `icon_text` | `icon`, `text` | text ≤ 512 bytes, no control characters; capability `icon_text_v1` |
| `button` | `id`, `label`, `icon`, `loading` | label ≤ 128 bytes |
| `toggle` | `key`, `label`, `value` | label ≤ 128 bytes |
| `integer` | `key`, `label`, `value`, `min`, `max` | `min ≤ value ≤ max` |
| `select` | `key`, `label`, `value`, `options`, `preview` | ≤ 64 options; option value and label ≤ 128 bytes |

- Button ids and setting keys are unique within a view and must be valid keys.
- `icon` on `icon_text` is a 32 × 32 RGBA image (exactly 4096 bytes) or a short badge
  string.
- Button icons are `play`, `pause`, `restart` or `volume`.

Plugins cannot change the cat itself: no poses, no layer transforms, no motion. They can
only place these nodes around it and in settings. This is intentional.

## Capabilities

A plugin declares what it handles; the host never sends a message for a capability the
plugin did not declare.

| Capability | Grants |
|---|---|
| `model_ui` | Showing a view on the pet |
| `push_output_v1` | Publishing a latest-value output with the reserved sequence `0` |
| `configuration` | Settings stored and edited by the host |
| `persistent_state` | Opaque state bytes saved across runs |
| `input_activity_v1` | Anonymous input counters |
| `input_events_v1` | Ordered physical input edges |
| `icon_text_v1` | `icon_text` nodes |
| `localized_views_v1` | Receiving the `locale` message and localising its text |

## Input Privacy

Plugins never receive letters, symbols, text, pointer position or mouse button identity
beyond the fields below. This matches Purrch's own input boundary in
[ARCHITECTURE.md](ARCHITECTURE.md#input-privacy-boundary).

`input_activity` carries absolute counters since the host started (plugins compare them
with the last values they saw, so a dropped message cannot be miscounted):

- `keyboard_down`, `keyboard_up`, `mouse_down`, `mouse_up`;
- down and up counters for `space`, `enter`, `backspace`, `tab`, `shift_left`,
  `shift_right` and `ctrl_left` (for example `space_down`, `space_up`). These are the
  only key identities in protocol version 1, and every counter must be present.

`input_events` carries ordered edges `{ control, pressed, captured_ms }`, where `control`
is one of `keyboard`, `space`, `enter`, `backspace`, `tab`, `shift_left`, `shift_right`,
`ctrl_left`, `mouse_left`, `mouse_right`. Ordinary keys share the single `keyboard`
identity.

## Manifest

Each plugin package contains `plugin.json`:

```json
{
  "metadata": {
    "id": "com.example.counter",
    "name": "Counter",
    "description": "Counts keystrokes today.",
    "version": "1.0.0",
    "app_versions": ">=0.1.0",
    "protocol_version": 1,
    "entry": "counter",
    "icon": { "type": "local_image", "value": "resources/icon.png" },
    "capabilities": ["model_ui", "persistent_state", "input_activity_v1"],
    "localizations": {
      "zh-CN": { "name": "计数器", "description": "统计今天的按键次数。" }
    }
  }
}
```

- Unknown fields are rejected.
- `id` is two or more dot-separated parts of letters, digits, `_` and `-`. It names the
  plugin's folder.
- `icon` is `emoji`, `local_image` or `remote_image`.
- `entry` is the executable inside the package.
- `app_versions` is a semver range checked against the Purrch version.
- The default locale is `en-US`.

## Packaging And Catalog

- A plugin is published as one ZIP per platform, plus an icon. The platforms are
  `macos-aarch64`, `macos-x86_64`, `windows-x86_64`, `windows-aarch64`, `linux-x86_64`
  and `linux-aarch64`. A plugin can skip platforms it doesn't support.
- The catalog is a JSON list of entries: id, name, description, localisations, version,
  `app_versions`, `protocol_version`, icon, icon URL, download, the package's SHA-256 and
  an optional homepage. Each entry has one platform's download, so a plugin has one entry
  per platform.
- The catalog is signed with Minisign: the file is
  `{"catalog": {…}, "signature": "<base64 of the signature box>"}`, the signature covers
  the catalog's canonical JSON, and keys are kept as base64 of their Minisign boxes. Purrch's catalog is the `plugins.json` of the `plugins-latest`
  release, made by `tools/plugincatalog` in [plugins.yml](../.github/workflows/plugins.yml). Release builds verify it with the public key
  compiled into Purrch and verify every package against the SHA-256 in the signed
  catalog. There is no unsigned or local-file fallback in release builds.
- Development builds discover plugin ZIPs in `plugins-dev/` of the user data directory
  instead of the catalog.
- Plugin releases are tagged `plugins-v*`, separately from application releases. The
  Plugins workflow is run by hand with a version.

## Lifecycle

- Discovery never installs or enables anything.
- Installing (including reinstalling after uninstall) enables the validated package
  through handshake, `start`, `locale` and persistence. If enabling fails, the package
  stays installed for an explicit retry and an error is shown.
- Updating keeps the user's enable or disable choice and the plugin's config and state,
  replaces the metadata and restarts the plugin. A refused package keeps the previous
  version.
- The catalog is selected per plugin id, not by the newest release overall.
- Startup refreshes the catalog without reinstalling removed packages.

## Divergences

| Area | Reference SDK | Purrch | Reason |
|---|---|---|---|
| Host and SDK language | Rust | Go | Purrch's host is Go; the wire protocol is unchanged |
| Catalog | The reference's catalog and key | Purrch's own plugins and signing key | Plugins are reviewed and signed by Purrch |
| Package platforms | macOS (Apple Silicon, Intel), Windows x64 | Adds Windows ARM64, Linux x64 and ARM64 | Purrch runs on all three; extra keys only, wire protocol unchanged |
| Missing or null members | Refused | Read as zero | JSON v2 has no required members; outputs are still checked against the limits |
