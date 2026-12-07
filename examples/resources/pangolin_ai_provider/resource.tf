# Managed upstream provider with an API key.
resource "pangolin_ai_provider" "openai" {
  org_id       = "your-org-id"
  name         = "OpenAI"
  type         = "openai"
  api_key      = "sk-..."
  upstream_url = "https://api.openai.com/v1"

  capabilities = ["openai_chat", "v1_models"]
  enabled      = true
}

# Self-hosted / custom gateway with custom auth headers. The API requires an
# explicit upstream_url and at least one capability for custom providers, and
# the URL must be DNS-resolvable and reachable from the Pangolin server.
resource "pangolin_ai_provider" "custom" {
  org_id       = "your-org-id"
  name         = "vLLM cluster"
  type         = "custom"
  upstream_url = "https://llm.internal.example.com/v1"
  auth_type    = "bearer"
  api_key      = "cluster-key"

  capabilities = ["openai_chat"]

  headers = [
    {
      name  = "X-Tenant"
      value = "acme"
    }
  ]

  skip_tls_verification = false
  enabled               = true
}
