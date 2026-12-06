# Changelog

Every user-visible change, by release. A release never rotates a key: a change to a
resource's schema migrates the state, and its notes say what to change in the configuration.

## v0.1.0 (2025-12-28)

The first release.

- `wireguard_private_key`: generates a private key and its public key.
- `wireguard_preshared_key`: generates a preshared key.
- `provider::wireguard::public_key(private_key)`: the public key of a private key.
