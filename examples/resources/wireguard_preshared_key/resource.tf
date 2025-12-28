resource "wireguard_preshared_key" "example" {
  keepers = {
    purpose = "peer-psk"
  }
}

