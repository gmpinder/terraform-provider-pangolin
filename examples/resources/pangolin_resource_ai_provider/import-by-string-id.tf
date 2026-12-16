# Attachments have no server-side id of their own: the identity is the
# (resource, provider) pair, so the import identifier is "<resource_id>/<provider_id>".
# Import the parent resource and the provider as well: an unimported parent or
# provider leaves its id unknown, and the attachment's RequiresReplace
# modifiers would destroy the just-imported attachment on the next plan.
import {
  to = pangolin_resource.example
  id = "22"
}

import {
  to = pangolin_ai_provider.example
  id = "31"
}

import {
  to = pangolin_resource_ai_provider.example
  id = "22/31"
}

resource "pangolin_resource_ai_provider" "example" {
  resource_id = pangolin_resource.example.id
  provider_id = pangolin_ai_provider.example.id
}

resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example Inference Resource"
  mode      = "inference"
  subdomain = "example-inference"
  domain_id = "your-domain-id"
}

resource "pangolin_ai_provider" "example" {
  org_id  = "your-org-id"
  name    = "Example provider"
  type    = "openai"
  api_key = "sk-..."
}