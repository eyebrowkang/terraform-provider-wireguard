resource "wireguard_private_key" "example" {
  keepers = {
    purpose = "server"
  }

  # Change this value to force a new keypair.
  rotation = "2025-12"
}

output "wireguard_public_key" {
  value = wireguard_private_key.example.public_key
}

