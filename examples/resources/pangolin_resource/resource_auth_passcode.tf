# Write-only passcode.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example Passcode Resource"
  mode      = "http"
  subdomain = "example-passcode"
  domain_id = "your-domain-id"

  passcode_wo         = "example-passcode"
  passcode_wo_version = 1
}