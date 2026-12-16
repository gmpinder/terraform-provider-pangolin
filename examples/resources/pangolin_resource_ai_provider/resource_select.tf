# Select-mode attachment: the resource serves its own chosen subset of the
# provider's model catalog instead of the provider's allow/block lists. The
# model subset itself is managed through the resource's AI model list API;
# this attachment only declares the mode.
resource "pangolin_resource_ai_provider" "select" {
  resource_id = pangolin_resource.select.id
  provider_id = pangolin_ai_provider.select.id

  access_mode = "select"
}

resource "pangolin_resource" "select" {
  org_id    = "your-org-id"
  name      = "Select-Mode Inference Resource"
  mode      = "inference"
  subdomain = "select-inference"
  domain_id = "your-domain-id"
}

resource "pangolin_ai_provider" "select" {
  org_id  = "your-org-id"
  name    = "Select-mode provider"
  type    = "openai"
  api_key = "sk-..."
}