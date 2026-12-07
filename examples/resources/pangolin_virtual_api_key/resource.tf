# A virtual API key usable against all resources.
resource "pangolin_virtual_api_key" "all" {
  org_id       = "your-org-id"
  name         = "Team-wide key"
  description  = "Shared key for the AI gateway"
  all_resources = true
}

# A key scoped to specific resources that expires in 30 days. Only resources
# in `mode = "inference"` may be bound; the API rejects other modes.
resource "pangolin_resource" "inference" {
  org_id    = "your-org-id"
  name      = "Inference endpoint"
  mode      = "inference"
  subdomain = "example-inference"
}

resource "pangolin_virtual_api_key" "scoped" {
  org_id            = "your-org-id"
  name              = "CI key"
  resource_ids      = [pangolin_resource.inference.id]
  valid_for_seconds = 2592000

  # Deliver the secret by email as well.
  send_email = true
  emails     = ["team@example.com"]
}
