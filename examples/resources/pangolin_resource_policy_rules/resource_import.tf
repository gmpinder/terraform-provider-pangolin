# Import the rule set keyed on the parent resource's id: the inline policy
# is resolved from the resource and its numeric policy id is recomputed on
# every read (policy ids are reused by the server after deletion). The
# parent's config below must describe the real resource, or the plan shows
# updates to it.
import {
  to = pangolin_resource_policy_rules.ai_gateway
  id = "22"
}

resource "pangolin_resource_policy_rules" "ai_gateway" {
  resource_id = pangolin_resource.ai_gateway.id
  apply_rules = true

  rules = [
    {
      action   = "DROP"
      match    = "CIDR"
      value    = "100.0.0.0/24"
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