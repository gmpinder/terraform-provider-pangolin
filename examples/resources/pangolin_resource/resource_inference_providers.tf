# AI provider attachments on an inference resource, declared as a list
# attribute. Each entry is {provider_id, access_mode, enabled}: inherit uses
# the provider's own allow/block model lists, select uses the resource's own
# ai_models selection, and enabled = false stores the attachment without
# serving it. The whole list is written in one set-endpoint call, so entries
# need no depends_on serialization between them — but the providers must
# exist and be enabled in the same org, and the resource must be inference
# mode.
resource "pangolin_resource" "with_providers" {
  org_id    = "your-org-id"
  name      = "Providers Example"
  mode      = "inference"
  subdomain = "providers-example"
  domain_id = "your-domain-id"

  ai_providers = [
    {
      provider_id = pangolin_ai_provider.providers_inherit.id
    },
    {
      provider_id = pangolin_ai_provider.providers_select.id
      access_mode = "select"
    },
    {
      provider_id = pangolin_ai_provider.providers_disabled.id
      enabled     = false
    },
  ]
}

resource "pangolin_ai_provider" "providers_inherit" {
  org_id  = "your-org-id"
  name    = "Inherit provider"
  type    = "openai"
  api_key = "sk-..."
}

resource "pangolin_ai_provider" "providers_select" {
  org_id  = "your-org-id"
  name    = "Select provider"
  type    = "openai"
  api_key = "sk-..."
}

resource "pangolin_ai_provider" "providers_disabled" {
  org_id  = "your-org-id"
  name    = "Disabled provider"
  type    = "openai"
  api_key = "sk-..."
}