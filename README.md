# Terraform Provider WireGuard

`terraform-provider-wireguard` is a small Terraform provider that generates WireGuard keys for use in Terraform configurations:

- Resource `wireguard_private_key`: generates a private/public key pair
- Resource `wireguard_preshared_key`: generates a preshared key (PSK)
- Function `public_key(private_key)`: derives a public key from a private key

## Requirements

- Terraform >= 1.0 (provider-defined functions require a Terraform version that supports them)
- Go >= 1.24

## Example

```hcl
terraform {
  required_providers {
    wireguard = {
      source = "eyebrowkang/wireguard"
    }
  }
}

resource "wireguard_private_key" "server" {
  rotation = "2025-12"
}

resource "wireguard_preshared_key" "psk" {}
```

## Development

- Build: `go install`
- Test: `make test`
- Generate docs: `make generate`

