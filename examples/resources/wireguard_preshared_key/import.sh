# The import ID is the preshared key. Read it from a file rather than writing it in the
# command: Terraform shows the import ID in its output.
terraform import wireguard_preshared_key.laptop "$(cat laptop.psk)"
