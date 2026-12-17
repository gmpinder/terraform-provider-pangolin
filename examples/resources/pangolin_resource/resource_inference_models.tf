# Model selection for an inference resource, declared as a list attribute.
# Each entry is {model_id, list_type}; list_type is pinned by the model's
# provider-catalog entry (the server rejects a mismatch), so the catalog
# model and the selection must agree. Selecting models requires at least one
# attached provider in select mode — the ai_providers entry below carries it,
# and because both attributes live on the same resource the implementation
# orders the attachment write ahead of the model write; no depends_on is
# needed. The whole selection is written in one set-endpoint call.
resource "pangolin_resource" "with_models" {
  org_id    = "your-org-id"
  name      = "Models Example"
  mode      = "inference"
  subdomain = "models-example"
  domain_id = "your-domain-id"

  ai_providers = [
    {
      provider_id = pangolin_ai_provider.models.id
      access_mode = "select"
    },
  ]

  ai_models = [
    {
      model_id  = pangolin_ai_model.models_allowed.id
      list_type = "allow"
    },
    {
      model_id  = pangolin_ai_model.models_denied.id
      list_type = "block"
    },
  ]
}

resource "pangolin_ai_model" "models_allowed" {
  provider_id = pangolin_ai_provider.models.id
  model_key   = "gpt-4o"
  name        = "GPT-4o"
  list_type   = "allow"
}

resource "pangolin_ai_model" "models_denied" {
  provider_id = pangolin_ai_provider.models.id
  model_key   = "o1"
  name        = "o1"
  list_type   = "block"
}

resource "pangolin_ai_provider" "models" {
  org_id  = "your-org-id"
  name    = "Models provider"
  type    = "openai"
  api_key = "sk-..."
}