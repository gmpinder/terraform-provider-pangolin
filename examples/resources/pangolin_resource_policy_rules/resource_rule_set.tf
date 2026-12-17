# Ordered rule set: an explicit ACCEPT for the office network sits above a
# geo DROP, and a PASS-to-auth rule stays disabled until needed. Rules
# evaluate in ascending priority and the first match decides. Entries omit
# fields that take their defaults (enabled = true). Changing any entry
# replaces the whole set server-side.
resource "pangolin_resource_policy_rules" "ai_gateway" {
  resource_id = pangolin_resource.ai_gateway.id
  apply_rules = true

  rules = [
    {
      action   = "ACCEPT"
      match    = "CIDR"
      value    = "100.64.0.0/16"
      priority = 1
    },
    {
      action   = "DROP"
      match    = "COUNTRY"
      value    = "CN"
      priority = 2
    },
    {
      action   = "PASS"
      match    = "PATH"
      value    = "/v1/models"
      priority = 3
      enabled  = false
    },
  ]
}

resource "pangolin_resource" "ai_gateway" {
  org_id    = "your-org-id"
  name      = "Example AI Gateway"
  mode      = "inference"
  subdomain = "example-ai-gateway"
  domain_id = "your-domain-id"
}