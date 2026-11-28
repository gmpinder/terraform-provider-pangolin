# Inference endpoint resource.
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example Inference Resource"
  mode      = "inference"
  subdomain = "example-inference"
  domain_id = "your-domain-id"
}
