# HTTP app resource (`mode = "http"`).
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example App Resource"
  mode      = "http"
  subdomain = "example-app"
  domain_id = "your-domain-id"
}
