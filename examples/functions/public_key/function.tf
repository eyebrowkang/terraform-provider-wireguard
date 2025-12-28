resource "wireguard_private_key" "example" {}

locals {
  derived_public_key = provider::wireguard::public_key(wireguard_private_key.example.private_key)
}

