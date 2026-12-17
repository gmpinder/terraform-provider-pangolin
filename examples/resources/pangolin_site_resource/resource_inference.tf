# Inference-mode site resource: the AI gateway endpoint. Inference site
# resources need neither site_ids nor destination — the server serves them
# directly — and they are the only site resources that can carry AI provider
# attachments, declared here as the ai_providers list attribute (entries
# {provider_id, access_mode, enabled}). The whole list is written in one
# set-endpoint call. (The create endpoint also accepts an aiProviders array,
# but coerces every entry to inherit mode and enabled — the attribute's
# set-endpoint write is authoritative for select and disabled entries.)
resource "pangolin_site_resource" "inference" {
  org_id = "your-org-id"
  name   = "example-inference"
  mode   = "inference"

  ai_providers = [
    {
      provider_id = pangolin_ai_provider.inference.id
    },
  ]
}

resource "pangolin_ai_provider" "inference" {
  org_id  = "your-org-id"
  name    = "Inference provider"
  type    = "openai"
  api_key = "sk-..."
}