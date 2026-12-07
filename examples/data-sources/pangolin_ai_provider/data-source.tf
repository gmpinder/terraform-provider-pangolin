# Look up an AI provider by its organization-scoped readable ID.
data "pangolin_ai_provider" "example" {
  org_id  = "your-org-id"
  nice_id = "brave-dolphin"
}
