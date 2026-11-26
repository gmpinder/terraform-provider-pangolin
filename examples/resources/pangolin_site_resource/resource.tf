resource "pangolin_site_resource" "example" {
  org_id      = "your-org-id"
  site_ids    = [pangolin_site.example.id]
  name        = "Example Site Resource"
  mode        = "host"
  destination = "example.internal"
  alias       = "example.your-domain.com"
  enabled     = true
}

resource "pangolin_site" "example" {
  org_id = "your-org-id"
  name   = "example-site"
}
