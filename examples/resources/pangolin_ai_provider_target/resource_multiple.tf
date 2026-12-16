# Providers may carry multiple targets; each PUT creates one more (the server
# does not upsert). Priority decides which target wins when several match.
resource "pangolin_ai_provider_target" "primary" {
  provider_id = pangolin_ai_provider.multiple.id
  site_id     = pangolin_site.multiple.id
  ip          = "10.0.1.10"
  port        = 8080
  priority    = 500
}

resource "pangolin_ai_provider_target" "secondary" {
  provider_id = pangolin_ai_provider.multiple.id
  site_id     = pangolin_site.multiple.id
  ip          = "10.0.1.11"
  port        = 8080
  priority    = 100
}

resource "pangolin_ai_provider" "multiple" {
  org_id       = "your-org-id"
  name         = "Multi-target gateway"
  type         = "custom"
  routing_mode = "target"

  capabilities = ["openai_chat"]
}

resource "pangolin_site" "multiple" {
  org_id = "your-org-id"
  name   = "example-site"
}