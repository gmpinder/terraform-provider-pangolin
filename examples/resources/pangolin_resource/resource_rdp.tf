# RDP session resource.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example RDP Resource"
  mode      = "rdp"
  subdomain = "example-rdp"
  domain_id = "your-domain-id"
}
