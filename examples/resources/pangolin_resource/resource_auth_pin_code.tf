# Write-only PIN code: a six-digit code required to access the resource.
# The API never returns the value, so it is never stored in state or plan
# (Terraform/OpenTofu 1.11+ write-only attribute). Bump pin_code_wo_version
# to re-apply the code after editing it, or to clear it by removing
# pin_code_wo.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example PIN Code Resource"
  mode      = "http"
  subdomain = "example-pin-code"
  domain_id = "your-domain-id"

  pin_code_wo         = "123456"
  pin_code_wo_version = 1
}