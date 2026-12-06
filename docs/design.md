# Design

English | [简体中文](design.zh-CN.md)

This document describes what the provider generates, how its resources and functions behave
and what it leaves out on purpose. Read it before adding a resource, a function or an
attribute. A change that contradicts it updates this document first.

## Goal

The provider generates [WireGuard](https://www.wireguard.com/) keys in Terraform, so that the
configuration that sets up WireGuard (cloud-init, `templatefile`, an Ansible inventory, a
router's provider) takes them from Terraform instead of from `wg genkey` run by hand:

- private keys and their public keys;
- preshared keys;
- the public key of a private key, as a function.

It doesn't:

- Configure WireGuard: interfaces, peers, routes and configuration files. `templatefile`
  renders a `wg0.conf`; the host belongs to cloud-init, Ansible or the router's provider.
- Allocate addresses or ports.
- Store keys anywhere else. Putting a key in a secret manager is that provider's resource.

The provider supports Terraform 1.8 or later (provider-defined functions). Its users are its
author's WireGuard networks. A resource, a function or an attribute is added when one of them
needs it.

## Resources and functions

| Name | Generates | `wg` equivalent | Import ID |
|---|---|---|---|
| `wireguard_private_key` | a private key and its public key | `wg genkey`, `wg pubkey` | the private key |
| `wireguard_preshared_key` | a preshared key | `wg genpsk` | the preshared key |
| `provider::wireguard::public_key(private_key)` | the public key of a private key | `wg pubkey` | — |

There are no data sources.

## Principles

### Keys as `wg` makes them

- A key is 32 bytes in standard Base64 with padding: 44 characters. That's what `wg genkey`,
  `wg genpsk` and `wg pubkey` write, and what `wg` and `wg-quick` read.
- A private key is 32 random bytes from `crypto/rand`, clamped for X25519 as `wg genkey`
  clamps it. A preshared key is 32 random bytes. A public key is the X25519 function of the
  private key and the base point.
- A key that the provider reads (a function's argument, an import ID) is checked as `wg`
  checks it: Base64 whose padding bits are zero, decoding to exactly 32 bytes. Trailing line
  breaks are ignored, so `file("server.key")` works as `wg pubkey < server.key` does. A
  private key that isn't clamped is accepted, as `wg` accepts it: X25519 clamps it. The state
  always holds the 44 characters, without line breaks.
- Names are WireGuard's: private key, public key, preshared key.

### Generated once, kept in the state

- A key is generated when its resource is created, and only then. Reading and updating the
  resource never change it. Destroying the resource removes the key from the state and does
  nothing else: the key exists nowhere else for the provider to remove.
- The private key and the preshared key are in the state: it's the only way for Terraform to
  give the same key to everything that needs it, on every run. They're `Sensitive`, so plans
  and outputs hide them, but the state holds them in plain text and has to be stored
  encrypted. The public key isn't sensitive.
- An error message about a key never repeats the key.

### Rotation

- A new key replaces the resource. Changing `keepers`, a map of strings, replaces it, such as
  `keepers = { rotation = "2026-12" }`. `lifecycle { replace_triggered_by = [...] }` replaces
  it when another resource changes, and `terraform apply -replace` replaces it at once.
- Only a change from one map to another replaces the key. Setting `keepers` where there were
  none, or removing them, is an update in place: `keepers` can be added to an imported key, or
  to a key from before they were set, without rotating it. `keepers` can't be an empty map;
  not setting it means none.
- A map that is unknown at plan time, or has unknown values, replaces the key when the state
  has keepers: the new values may differ.
- There's no in-place regeneration, unlike a PBS token's `secret_version`: nothing outside
  Terraform holds the key, so replacing the resource loses nothing.

### Import

- Importing adopts an existing key, such as the one in a host's `wg0.conf`. The import ID is
  the key itself: the private key for `wireguard_private_key`, the preshared key for
  `wireguard_preshared_key`. An imported key has no keepers.
- Terraform shows the import ID in its output, and it's in whatever holds the command or the
  `import` block: shell history, configuration. Read it from a file, such as
  `terraform import wireguard_private_key.server "$(cat server.key)"`, and treat the output as
  secret.

### Functions

- Functions are pure: the same arguments give the same result. So no function generates a
  key; generating a key is a resource.
- An invalid argument is an argument error that says what's wrong without repeating the
  value.

### Versions

- The state is the only copy of a generated key, and losing it rotates the key. So, before
  1.0 too, a release that changes a resource's schema migrates the state of existing
  resources (a schema version and a state upgrader), and upgrading the provider never rotates
  a key. A change that needs a change in the configuration says so in the changelog.
- 0.2.0 removes `id` and `rotation` from both resources. A `rotation` in the state moves into
  `keepers` as `keepers.rotation`: a configuration with `rotation = "x"` becomes
  `keepers = { rotation = "x" }`, merged with its other keepers.

## Guarantees and limits

- A key changes only when its resource is replaced: `keepers` changes, a
  `replace_triggered_by` resource changes, `-replace`, or destroying and creating it.
- Upgrading the provider never rotates a key, once the configuration is changed as the
  changelog says.
- Removing `keepers` in one apply and setting other values in a later one doesn't rotate the
  key: neither change goes from one map to another.
- Destroying a resource doesn't revoke its key from the peers that use it. The provider can't
  tell where a key is used or whether it leaked.
- The state holds private keys and preshared keys in plain text.

## Code layout

```text
internal/wgkey/                  generating, encoding and deriving keys; no Terraform packages
internal/provider/               the provider and the registration of resources and functions
internal/resources/privatekey/   one package per resource: schema, CRUD, import, state upgrade, tests
internal/resources/presharedkey/
internal/resources/keepers/      the keepers attribute that both resources share
internal/functions/publickey/    the public_key function
internal/acctest/                what the acceptance tests share
```

- The provider uses the Terraform Plugin Framework only (protocol 6).
- `internal/wgkey` doesn't import Terraform's packages; its inputs and outputs are Go strings.
  Resources and functions turn them into Terraform values and errors.

## Testing

The tests need Go and Terraform, plus `wg` from wireguard-tools for the compatibility test.
They run the same locally and in CI.

- Unit tests cover `internal/wgkey`: the X25519 test vector of RFC 7748, which `wg pubkey`
  gives too, and invalid keys: bad Base64, nonzero padding bits, a wrong length, characters
  before or after the key.
- The compatibility test runs `wg`: the public keys of keys that the provider generates must
  be what `wg pubkey` gives, and the provider's public keys of keys from `wg genkey` must be
  too. It's skipped when `wg` isn't installed, except in CI (where `CI` is set), which
  installs wireguard-tools.
- Acceptance tests (`TF_ACC`) run Terraform. Each resource tests creating, an empty plan with
  the same keepers, replacing on changed keepers, updating in place when keepers are added or
  removed, importing with the CLI and with an `import` block, and the upgrade from 0.1.0
  (installed from the Registry) without a new key. The `public_key` function must give the
  resource's `public_key`. CI runs them with the oldest supported Terraform and the latest.
- The examples in the documentation run in the tests.

## Documentation

- The Registry documentation is generated by `tfplugindocs` from the schema's descriptions
  and the examples. It says what each resource, function and attribute is.
- This document says why, and what the provider doesn't do. It's in English and in Chinese,
  with the same headings.

## Releases

- Versions follow SemVer, tagged `vX.Y.Z`. GoReleaser builds the release and signs the
  checksum file with GPG, as the Terraform Registry requires. The provider is published as
  `eyebrowkang/wireguard`, for the platforms of 0.1.0: Linux, macOS, Windows and FreeBSD, on
  amd64, arm64, 386 and arm where Go supports them.
- Every change that users can see has a changelog entry.

## Out of scope

- Configuring WireGuard, its hosts and its configuration files ([Goal](#goal)).
- Allocating addresses and ports.
- Functions that generate keys: functions are pure.
- Ephemeral resources. A key that isn't in the state is a new key on every run: it's only
  useful for another provider's write-only attribute, and its public key can't be kept. They
  need a design of their own.
- Other encodings (hex, raw bytes) and the keys of other VPNs.
