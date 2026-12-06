# The private key of an existing host, such as the content of its key file.
variable "server_private_key" {
  type      = string
  sensitive = true
}

output "server_public_key" {
  # The result is sensitive because the argument is; a public key isn't secret.
  value = nonsensitive(provider::wireguard::public_key(var.server_private_key))
}
