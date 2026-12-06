terraform {
  required_providers {
    wireguard = {
      source  = "eyebrowkang/wireguard"
      version = "~> 0.2"
    }
  }
}

# The provider has no settings.
provider "wireguard" {}
