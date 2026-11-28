# SSH tunnel resource.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example SSH Resource"
  mode      = "ssh"
  subdomain = "example-ssh"
  domain_id = "your-domain-id"
}
