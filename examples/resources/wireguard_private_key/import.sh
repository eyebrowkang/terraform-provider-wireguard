# The import ID is the private key. Read it from a file rather than writing it in the command:
# Terraform shows the import ID in its output.
terraform import wireguard_private_key.server "$(cat server.key)"
