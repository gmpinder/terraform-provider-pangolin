# Models exposed through an AI provider.
resource "pangolin_ai_provider" "openai" {
  org_id       = "your-org-id"
  name         = "OpenAI"
  type         = "openai"
  api_key      = "sk-..."
  upstream_url = "https://api.openai.com/v1"
}

# Allowed by default for resources that inherit this provider's lists.
resource "pangolin_ai_model" "gpt" {
  provider_id = pangolin_ai_provider.openai.id
  model_key   = "gpt-4o"
  name        = "GPT-4o"
  list_type   = "allow"
}

# Explicitly denied model.
resource "pangolin_ai_model" "o1" {
  provider_id = pangolin_ai_provider.openai.id
  model_key   = "o1"
  name        = "o1"
  list_type   = "block"
}
