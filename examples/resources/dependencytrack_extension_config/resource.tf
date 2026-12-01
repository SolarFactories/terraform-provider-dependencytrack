resource "dependencytrack_extension_config" "internal" {
  extension_point = "vuln-analyzer"
  extension       = "internal"
  config = jsonencode({
    enabled = true
  })
}
