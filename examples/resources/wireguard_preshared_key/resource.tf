# The preshared key of a pair of peers, which both peers' configurations use.
resource "wireguard_preshared_key" "laptop" {
  # Change the value to generate a new key.
  keepers = {
    rotation = "2026-12"
  }
}
