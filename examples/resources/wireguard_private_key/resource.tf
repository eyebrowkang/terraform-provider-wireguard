resource "wireguard_private_key" "server" {
  # Change the value to generate a new key.
  keepers = {
    rotation = "2026-12"
  }
}

output "server_public_key" {
  value = wireguard_private_key.server.public_key
}
