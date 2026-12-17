# Access rules for an AI Gateway resource, declared as a list attribute.
# pangolin_rule is rejected on inference resources ("Cannot create rule for
# non-http resource"); policy rules work for http, ssh, rdp, vnc, and
# inference resources and are enforced before inference authentication.
# Each entry is {action, match, value, priority, enabled}. The whole list is
# written in one set-endpoint call, so any change replaces the entire rule
# set.
resource "pangolin_resource_policy_rules" "ai_gateway" {
  resource_id = pangolin_resource.ai_gateway.id
  apply_rules = true

  rules = [
    {
      action   = "DROP"
      match    = "COUNTRY"
      value    = "CN"
      priority = 1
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