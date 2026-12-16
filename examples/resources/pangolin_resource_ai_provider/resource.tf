# Attach an AI provider to an inference resource. The attachment inherits the
# provider's own allow/block model lists (access_mode "inherit", the default)
# and is enabled. Attachments exist only on inference-mode resources; the
# server rejects them on any other mode.
resource "pangolin_resource_ai_provider" "example" {
  resource_id = pangolin_resource.example.id
  provider_id = pangolin_ai_provider.example.id
}

resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example Inference Resource"
  mode      = "inference"
  subdomain = "example-inference"
  domain_id = "your-domain-id"
}

resource "pangolin_ai_provider" "example" {
  org_id  = "your-org-id"
  name    = "Example provider"
  type    = "openai"
  api_key = "sk-..."
}