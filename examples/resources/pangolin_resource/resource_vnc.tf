# VNC session resource.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example VNC Resource"
  mode      = "vnc"
  subdomain = "example-vnc"
  domain_id = "your-domain-id"
}
