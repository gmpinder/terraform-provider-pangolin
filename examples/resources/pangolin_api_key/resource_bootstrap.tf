# Bootstrap pattern: mint the Integration API key with a root token, then hand
# its bearer token to a second provider configuration that performs the
# day-two operations. Every key route is root-gated, so only a root token can
# mint the key; the composite token the key hands out is the credential the
# operations provider authenticates with afterwards.

provider "pangolin" {
  alias = "bootstrap"
  # No token attribute: Configure falls back to PANGOLIN_TOKEN, which must be
  # the server's ROOT token — every Integration API key route is root-gated,
  # and this configuration only ever mints the key below.
}

resource "pangolin_api_key" "terraform" {
  provider = pangolin.bootstrap
  org_id   = "your-org-id"
  name     = "Terraform automation"

  actions = [
    "createSite",
    "getSite",
    "deleteSite",
  ]
}

provider "pangolin" {
  # The token references a resource, so the very first run is a two-step
  # bootstrap — the key does not exist yet, so this provider cannot authenticate
  # during a full plan:
  #   tofu apply -target=pangolin_api_key.terraform
  #   tofu apply
  # Every later run resolves the token from state. A full destroy is safe by
  # the same dependency: the key is removed last, after every resource it
  # authenticates.
  token = pangolin_api_key.terraform.api_key
}

# Day-two operations run through the default provider above, authenticated by
# the minted key instead of the root token. Creating a site needs createSite
# (the pick-site-defaults lookup rides the same action); the resource's refresh
# and destroy need getSite and deleteSite.
resource "pangolin_site" "automation" {
  org_id = "your-org-id"
  name   = "automation-site"
}