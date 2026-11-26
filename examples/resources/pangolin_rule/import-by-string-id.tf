# Import the parent resource as well: the rule's resource_id refers to it, so an
# unimported parent makes the next plan recreate the rule. The parent's config
# below must describe the real resource, or the plan shows updates to it.
import {
  to = pangolin_resource.example
  id = "22"
}

import {
  to = pangolin_rule.example
  id = "22/1"
}

resource "pangolin_rule" "example" {
  resource_id = pangolin_resource.example.id
  action      = "DROP"
  match       = "CIDR"
  value       = "100.0.0.0/24"
  priority    = 1
}

resource "pangolin_resource" "example" {
  org_id      = "your-org-id"
  name        = "Example App Resource"
  mode        = "http"
  subdomain   = "example-app"
  domain_id   = "your-domain-id"
  apply_rules = true
}
