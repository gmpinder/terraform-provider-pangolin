# Disabled rule: stored and skipped at evaluation time (enabled = false).
resource "pangolin_rule" "example" {
  resource_id = pangolin_resource.example.id
  action      = "ACCEPT"
  match       = "PATH"
  value       = "/health"
  priority    = 0
  enabled     = false
}

resource "pangolin_resource" "example" {
  org_id      = "your-org-id"
  name        = "Example App Resource"
  mode        = "http"
  subdomain   = "example-app"
  domain_id   = "your-domain-id"
  apply_rules = true
}
