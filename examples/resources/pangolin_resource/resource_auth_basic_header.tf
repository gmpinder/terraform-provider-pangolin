# Write-only basic header auth: a username/password pair the Pangolin server
# validates as HTTP Basic authentication on each request (it stores the
# base64-encoded credential, never the values themselves).
# extended_compatibility forces a 401 challenge when credentials are absent;
# it defaults to true when omitted. The API never returns the values, so they
# are never stored in state or plan (Terraform/OpenTofu 1.11+ write-only
# attribute). Bump basic_auth_wo_version to re-apply the credentials after
# editing them, or to clear them by removing basic_auth_wo.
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