# Write-only six-digit PIN code.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example PIN Code Resource"
  mode      = "http"
  subdomain = "example-pin-code"
  domain_id = "your-domain-id"

  pin_code_wo         = "123456"
  pin_code_wo_version = 1
}