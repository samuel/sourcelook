# Read secrets of one application.
path "secret/data/app/*" {
  capabilities = ["read", "list"]
}

listener "tcp" {
  address     = "127.0.0.1:8200"
  tls_disable = true
  max_size    = 1024 * 32
}
