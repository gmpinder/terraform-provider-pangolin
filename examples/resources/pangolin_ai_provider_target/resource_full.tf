# A target with the full option surface: path matching, rewrite, priority,
# and a health check. method is limited to http or https for provider targets;
# the server defaults it to https when unset.
resource "pangolin_ai_provider_target" "full" {
  provider_id = pangolin_ai_provider.full.id
  site_id     = pangolin_site.full.id
  ip          = "llm.internal.example.com"
  port        = 443
  method      = "https"
  enabled     = true

  path           = "/v1"
  path_match_type = "prefix"

  rewrite_path      = "/backend/v1"
  rewrite_path_type = "prefix"

  # Higher priority wins when several targets match a request.
  priority = 200

  health_check = {
    enabled  = true
    hostname = "llm.internal.example.com"
    port     = 443
    path     = "/health"
    scheme   = "https"

    headers = [
      {
        name  = "X-Health"
        value = "probe"
      }
    ]
  }
}

resource "pangolin_ai_provider" "full" {
  org_id       = "your-org-id"
  name         = "Full-option gateway"
  type         = "custom"
  routing_mode = "target"

  capabilities = ["openai_chat"]
}

resource "pangolin_site" "full" {
  org_id = "your-org-id"
  name   = "example-site"
}