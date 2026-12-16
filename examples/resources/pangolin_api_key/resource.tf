# An Integration API key with no granted actions. Keys are created inert: the
# API grants nothing at creation and rejects an empty action set, so leaving
# `actions` out keeps the key without permissions until actions are added.
resource "pangolin_api_key" "inert" {
  org_id = "your-org-id"
  name   = "Deployment automation"
}

# The same kind of key with actions granted up front, so its bearer token can
# drive the granted endpoints through the Integration API — the bootstrap
# example shows the two-provider pattern that consumes it. When `actions`
# changes, the apply POSTs the whole set and the server replaces the key's
# entire grant with it, so any id left out is revoked; the set must hold at
# least one id.
resource "pangolin_api_key" "ai_gateway" {
  org_id = "your-org-id"
  name   = "AI gateway automation"

  actions = [
    "createAiProvider",
    "listAiProviders",
    "createAiModel",
    "listAiModels",
  ]
}