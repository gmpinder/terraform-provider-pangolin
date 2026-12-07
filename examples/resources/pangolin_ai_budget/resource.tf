# A monthly USD budget scoped to one AI provider.
resource "pangolin_ai_budget" "provider" {
  org_id      = "your-org-id"
  provider_id = pangolin_ai_provider.openai.id
  amount      = 100
  unit        = "usd"
  period      = "monthly"
  enforcement = "hard"
}

# A yearly token budget scoped to a role.
resource "pangolin_ai_budget" "role" {
  org_id      = "your-org-id"
  role_id     = pangolin_role.engineering.id
  amount      = 10000000
  unit        = "tokens"
  period      = "yearly"
  enforcement = "soft"
}

# An org-wide lifetime budget (no scope attribute set).
resource "pangolin_ai_budget" "org" {
  org_id  = "your-org-id"
  amount  = 5000
  unit    = "usd"
  period  = "lifetime"
  enabled = true
}
