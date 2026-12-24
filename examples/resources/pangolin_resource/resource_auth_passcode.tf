# Write-only passcode: a shared alphanumeric passcode (4-100 characters)
# required to access the resource. The API never returns the value, so it is
# never stored in state or plan (Terraform/OpenTofu 1.11+ write-only
# attribute). Bump passcode_wo_version to re-apply the passcode after editing
# it, or to clear it by removing passcode_wo.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example Passcode Resource"
  mode      = "http"
  subdomain = "example-passcode"
  domain_id = "your-domain-id"

  passcode_wo         = "example-passcode"
  passcode_wo_version = 1
}