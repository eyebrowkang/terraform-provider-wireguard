# Changelog

Every user-visible change, by release. A release never rotates a key: a change to a
resource's schema migrates the state, and its notes say what to change in the configuration.

## v0.2.0 (unreleased)

Upgrading keeps every key: the state of 0.1.0 is migrated. Terraform 1.8 or later.

Breaking changes, for both resources:

- `rotation` is removed: `keepers` does the same. Its value moves into the state's keepers as
  `keepers.rotation`, so write `rotation = "x"` as `keepers = { rotation = "x" }`, merged
  with the other keepers, and the plan has no changes.
- `id` is removed: it was a random value.
- `keepers` can't be an empty map: remove `keepers = {}`; the state's empty keepers become
  none.
- No `windows_arm` build: Go no longer supports it.

Changes:

- Only a change from one keepers map to another generates a new key. Setting keepers where
  there were none, or removing them, is an update in place.
- Both resources can be imported, with the key as the import ID.
- `public_key()` checks its argument as `wg` does: Base64 with nonzero padding bits, which
  `wg` rejects, is rejected, and only trailing line breaks are ignored, so
  `public_key(file("server.key"))` works.

## v0.1.0 (2025-12-28)

The first release.

- `wireguard_private_key`: generates a private key and its public key.
- `wireguard_preshared_key`: generates a preshared key.
- `provider::wireguard::public_key(private_key)`: the public key of a private key.
