# Terraform Provider for WireGuard Keys

English | [简体中文](README.zh-CN.md)

Generate [WireGuard](https://www.wireguard.com/) keys with Terraform: private keys with their
public keys, and preshared keys, the same as `wg genkey`, `wg pubkey` and `wg genpsk` make
them. The configuration that sets up WireGuard (cloud-init, `templatefile`, an Ansible
inventory, a router's provider) then takes them from Terraform.

It supports Terraform 1.8 or later. The
[documentation](https://registry.terraform.io/providers/eyebrowkang/wireguard/latest/docs)
describes each resource and the function; the [design document](docs/design.md) describes how
they behave and what the provider leaves out.

## Usage

```terraform
terraform {
  required_providers {
    wireguard = {
      source  = "eyebrowkang/wireguard"
      version = "~> 0.2"
    }
  }
}

resource "wireguard_private_key" "server" {}
resource "wireguard_private_key" "laptop" {}
resource "wireguard_preshared_key" "laptop" {}

# The server's side of the tunnel to the laptop.
locals {
  server_conf = <<-EOT
    [Interface]
    PrivateKey = ${wireguard_private_key.server.private_key}
    ListenPort = 51820

    [Peer]
    PublicKey    = ${wireguard_private_key.laptop.public_key}
    PresharedKey = ${wireguard_preshared_key.laptop.preshared_key}
    AllowedIPs   = 10.0.0.2/32
  EOT
}
```

The keys are generated once, when the resources are created, and kept in the state. The
private and preshared keys are sensitive, so plans and outputs hide them, but the state holds
them in plain text: store it encrypted.

`provider::wireguard::public_key(private_key)` returns the public key of a private key that
Terraform didn't generate, as `wg pubkey` does.

### Rotating keys

Replacing a resource generates a new key. Change `keepers` to rotate it:

```terraform
resource "wireguard_private_key" "server" {
  keepers = {
    rotation = "2026-12"
  }
}
```

Only a change from one map to another rotates the key: adding `keepers` to a resource that has
none, or removing them, keeps it. `lifecycle { replace_triggered_by = [...] }` and
`terraform apply -replace=wireguard_private_key.server` rotate it too.

### Existing keys

Bring keys that already exist, such as the one in a host's `wg0.conf`, under Terraform with
`terraform import`. The import ID is the key itself, and Terraform shows it in its output, so
read it from a file rather than writing it in the command:

```sh
terraform import wireguard_private_key.server "$(cat server.key)"
terraform import wireguard_preshared_key.laptop "$(cat laptop.psk)"
```

### Upgrading from 0.1.0

0.2.0 migrates the state and keeps every key. `rotation` is gone: write `rotation = "x"` as
`keepers = { rotation = "x" }`, merged with the other keepers, and the plan has no changes.
`keepers = {}` isn't allowed any more; remove it. The [changelog](CHANGELOG.md) lists every
change.

## Development

- `make build`, `make test`: build, and run the unit tests. The compatibility test with `wg`
  runs when wireguard-tools is installed.
- `make testacc`: the acceptance tests, with the Terraform on the `PATH`.
- `make lint`: golangci-lint.
- `make docs`: regenerate `docs/` from the schema, `templates/` and `examples/`.

Releases are built by GoReleaser from a `vX.Y.Z` tag ([CHANGELOG.md](CHANGELOG.md)).

## License

[MPL-2.0](LICENSE)
