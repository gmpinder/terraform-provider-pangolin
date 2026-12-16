# Several providers can be attached to one inference resource; each attachment
# is an independent state entry. Attachments are written through a
# whole-list-replace endpoint, so creates that share a resource MUST be
# serialized (depends_on chains them): parallel read-modify-write creates can
# interleave and silently drop one attachment. The set endpoint also
# deduplicates by provider, so the same provider twice on one resource is not
# a valid state.
resource "pangolin_resource_ai_provider" "primary" {
  resource_id = pangolin_resource.multiple.id
  provider_id = pangolin_ai_provider.multiple_a.id
}

resource "pangolin_resource_ai_provider" "secondary" {
  depends_on = [pangolin_resource_ai_provider.primary]

  resource_id = pangolin_resource.multiple.id
  provider_id = pangolin_ai_provider.multiple_b.id
}

resource "pangolin_resource" "multiple" {
  org_id    = "your-org-id"
  name      = "Multi-Provider Inference Resource"
  mode      = "inference"
  subdomain = "multi-provider"
  domain_id = "your-domain-id"
}

resource "pangolin_ai_provider" "multiple_a" {
  org_id  = "your-org-id"
  name    = "Primary provider"
  type    = "openai"
  api_key = "sk-..."
}

resource "pangolin_ai_provider" "multiple_b" {
  org_id  = "your-org-id"
  name    = "Secondary provider"
  type    = "anthropic"
  api_key = "sk-ant-..."
}