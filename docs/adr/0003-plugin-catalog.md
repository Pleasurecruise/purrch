# ADR-0003: Plugin Compatibility And Catalog

## Context

Purrch's plugins speak protocol version 1, which has a Rust reference SDK. Plugins built
for other hosts declare those hosts' app versions and carry their own licence notices.

## Decision

- `sdk/protocol` is tested byte for byte against frames recorded from the reference SDK.
  The catalog is signed with Minisign, as the reference signs its catalog.
- Purrch's catalog lists only Purrch's plugins, signed with Purrch's key. Third-party
  plugins are not repackaged or re-signed.
- `tools/plugincheck` runs any plugin package or binary against the protocol, by hand.

## Consequences

- Third-party plugins can't be installed from Purrch's catalog; in a development build
  they run from the `plugins-dev` folder.
- [plugins.yml](../../.github/workflows/plugins.yml) publishes the catalog as the
  `plugins-latest` release.
