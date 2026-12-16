# A site target for a custom AI provider. The provider must be type "custom"
# with routing_mode "target" before its targets can be created. Target-routed
# providers take no upstream_url: the server clears it when target routing is
# on, and requests are routed entirely through the targets.
resource "pangolin_ai_provider_target" "example" {
  provider_id = pangolin_ai_provider.example.id
  site_id     = pangolin_site.example.id
  ip          = "10.0.0.1"
  port        = 8080
}

resource "pangolin_ai_provider" "example" {
  org_id       = "your-org-id"
  name         = "Example inference gateway"
  type         = "custom"
  routing_mode = "target"

  capabilities = ["openai_chat"]
}

resource "pangolin_site" "example" {
  org_id = "your-org-id"
  name   = "example-site"
}