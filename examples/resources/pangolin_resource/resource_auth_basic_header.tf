# Write-only basic header auth credential.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example Basic Header Auth Resource"
  mode      = "http"
  subdomain = "example-basic-header"
  domain_id = "your-domain-id"

  basic_auth_wo = {
    user                   = "example-user"
    password               = "example-secret"
    extended_compatibility = true
  }
  basic_auth_wo_version = 1
}