# A disabled attachment: stored on the resource but serving no models until
# enabled is flipped back to true.
resource "pangolin_resource_ai_provider" "disabled" {
  resource_id = pangolin_resource.disabled.id
  provider_id = pangolin_ai_provider.disabled.id

  enabled = false
}

resource "pangolin_resource" "disabled" {
  org_id    = "your-org-id"
  name      = "Disabled-Attachment Inference Resource"
  mode      = "inference"
  subdomain = "disabled-attachment"
  domain_id = "your-domain-id"
}

resource "pangolin_ai_provider" "disabled" {
  org_id  = "your-org-id"
  name    = "Disabled provider"
  type    = "openai"
  api_key = "sk-..."
}