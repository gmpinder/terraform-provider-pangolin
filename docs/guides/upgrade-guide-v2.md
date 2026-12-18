---
page_title: "Upgrading to Version 2"
description: |-
  How to migrate configurations, state, and import workflows from terraform-provider-pangolin 1.x to 2.0.0.
---

# Upgrading to Version 2

Provider v2.0.0 targets the current Pangolin Integration API and requires **Pangolin 1.27.0 or later**. Most of the release is additive — new resources, new resource modes, new attributes — but three changes break existing setups and need your attention:

1. `pangolin_resource` replaces the `http` and `protocol` attributes with a single `mode` attribute.
2. `pangolin_site_resource` replaces `site_id` with a `site_ids` list.
3. `pangolin_rule` is imported with `resource_id/rule_id` instead of the bare rule id.

State written by 1.x is migrated automatically by the provider on the first `terraform plan` with 2.x. Configurations are **not** migrated: a config that still sets the removed attributes fails to plan until you rewrite it as shown below.

## Requirements

| | Provider 1.x | Provider 2.x |
| --- | --- | --- |
| Pangolin server | >= 1.16.1, < 1.18.0 | >= 1.27.0 |
| Terraform / OpenTofu | >= 1.0 | >= 1.0 (unchanged) |
| Provider arguments | `token`, `base_url` | unchanged |

Upgrade the Pangolin server before the provider. Provider 2.x speaks the current Integration API shape — for example, resources report `mode`, and the deprecated `http`/`protocol` pair is no longer returned — so an older server will not work with it. See the compatibility table in the [README](https://github.com/gmpinder/terraform-provider-pangolin#compatibility).

Pin the new major in your root module:

```terraform
terraform {
  required_providers {
    pangolin = {
      source  = "gmpinder/pangolin"
      version = ">= 2.0.0, < 3.0.0"
    }
  }
}
```

Provider configuration itself is unchanged: `token`, `base_url`, `PANGOLIN_TOKEN`, and `PANGOLIN_BASE_URL` all behave the same. Building the provider from source now requires Go 1.26 or later.

## Breaking change: `pangolin_resource` — `http`/`protocol` become `mode`

Pangolin deprecated the `http`/`protocol` pair and replaced it with a single `mode` attribute. Provider 2.x models `mode` only:

| 1.x configuration | 2.x configuration |
| --- | --- |
| `http = true` (with any `protocol`) | `mode = "http"` |
| `http = false`, `protocol = "tcp"` | `mode = "tcp"` |
| `http = false`, `protocol = "udp"` | `mode = "udp"` |

`mode` accepts `http`, `ssh`, `rdp`, `vnc`, `tcp`, `udp`, and `inference`. As before, changing it recreates the resource.

```terraform
# 1.x
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example App"
  http      = true
  protocol  = "tcp"
  subdomain = "example-app"
  domain_id = "your-domain-id"
}
```

```terraform
# 2.x
resource "pangolin_resource" "example" {
  org_id    = "your-org-id"
  name      = "Example App"
  mode      = "http"
  subdomain = "example-app"
  domain_id = "your-domain-id"
}
```

**State:** upgraded automatically (schema version 0 → 1). `http = true` maps to `mode = "http"`; `protocol` maps to `mode = "tcp"` or `"udp"`. No `terraform state` commands are needed.

**Config:** rewrite every `pangolin_resource` block. Until you do, plans fail because `http` and `protocol` are no longer valid arguments.

2.x also enforces cross-attribute rules that 1.x largely left unchecked (1.x's `subdomain` and `proxy_port` conflict validators were empty no-ops, and the mode-conditional requirements are new): `domain_id` is required unless `mode` is `tcp` or `udp`; `proxy_port` is required for `tcp`/`udp`; proxy-mode attributes conflict with HTTP-mode attributes; and `email_whitelist_enabled` must be false for `tcp`/`udp`. The new `users`/`roles` attributes carry their own rules: they require `sso = true` and are invalid on `tcp`/`udp` resources.

## Breaking change: `pangolin_site_resource` — `site_id` becomes `site_ids`

Site resources can now attach to more than one site, so the single `site_id` attribute is replaced by a list:

```terraform
# 1.x
resource "pangolin_site_resource" "example" {
  org_id      = "your-org-id"
  site_id     = 123
  name        = "Example Site Resource"
  mode        = "host"
  destination = "example.internal"
}
```

```terraform
# 2.x
resource "pangolin_site_resource" "example" {
  org_id      = "your-org-id"
  site_ids    = [123]
  name        = "Example Site Resource"
  mode        = "host"
  destination = "example.internal"
}
```

- `site_ids` is optional in the schema but must be present whenever `mode` is `host` or `cidr` (a missing value is rejected at plan time); `inference`-mode resources carry none.
- `destination` is now optional in the schema, but still required for `host`/`cidr` resources.
- `mode` gains the `inference` value, and the resource gains an `ai_providers` attribute (valid only in `inference` mode).
- **State:** upgraded automatically (schema version 0 → 1); each single `site_id` becomes a one-element `site_ids` list.
- **Config:** rewrite every block. Until you do, plans fail because `site_id` is no longer a valid argument.

## Breaking change: `pangolin_rule` import format

A rule is addressed by its parent resource and its own id, so the import identifier changed:

```shell
# 1.x
terraform import pangolin_rule.example "42"

# 2.x
terraform import pangolin_rule.example "7/42"
```

The format is `<parent resource id>/<rule id>`. Existing rule state is unaffected — only imports (and `import` blocks) need the new identifier. The old single-id form is rejected with an `Unexpected Import Identifier` diagnostic.

## Behavior changes you should know about

These require no configuration edits, but they change what the provider does:

- **Out-of-band deletions are tolerated everywhere.** If a resource is deleted outside Terraform, refresh now removes it from state (with a warning in the logs) and the next plan recreates it, instead of failing. Deleting an already-gone resource succeeds.
- **`pangolin_resource` updates clear server-side residue.** Under 1.x, removing an optional attribute from config silently left the old server-side value in place. 2.x converges the resource to the planned state: `headers`, `tls_server_name`, `host_header`, and `post_auth_path` are explicitly cleared when previously set; `roles` and `users` are re-posted on every update (flipping `sso` off clears them); the email whitelist follows the `email_whitelist_enabled` gate.
- **`pangolin_resource` gains `users` and `roles`.** SSO access lists for HTTP-mode resources. Config is the source of truth: the lists are re-posted on every update, so access assigned outside Terraform (for example in the Pangolin UI) is cleared by the first apply after upgrading unless you declare it in config. `roles` must not include the organization's admin role — Pangolin attaches it to every resource automatically, and the API refuses it.
- **`pangolin_target` `health_check.enabled` is fixed.** 1.x read the target's own `enabled` flag into `health_check.enabled`; 2.x reads the health check's flag. Refreshing after the upgrade corrects the recorded value, which resolves plans that never converged on targets where the two flags differed.
- **`pangolin_role` deletion resolves a replacement role.** Pangolin requires a replacement role for the users of a deleted role. 1.x hardcoded role id `2`; 2.x looks one up (preferring `Member`, then `Guest`, then the lowest non-privileged role) and fails with `no replacement role found in organization ...` if there is none.
- **`pangolin_site` `nice_id` accepts multi-character values.** 1.x's validator accidentally allowed only a single character.
- **New `newt` sites get their subnet from the server.** The provider no longer sends the `pick-site-defaults` subnet/address suggestion, so the server allocates them without racing concurrent creates. A newly created `newt` site reports `subnet = null` until the site connector registers; `address` is populated from the server response. Sites created under 1.x keep their values.
- **`pangolin_rule` grows match categories** (`COUNTRY_IS_NOT`, `REGION`, `METHOD`), now pages through a resource's full rule list (1.x saw only the server's first page, up to 1000 rules), and rejects rules whose parent is not `http`/`ssh`/`rdp`/`vnc`. For `inference` resources, manage the inline policy with `pangolin_resource_policy_rules` instead.
- **Diagnostics were normalized** (for example, `pangolin_site` read failures now say `Error reading site` instead of the copy-pasted `Error reading role`). This only matters if you match on error text.

## What's new in 2.x

New resources:

- `pangolin_idp` — the organization's OIDC identity provider configuration.
- `pangolin_api_key` — Integration API keys. The composite bearer `<apiKeyId>.<secret>` is recorded in `api_key` at create time and cannot be recovered afterwards; importing an existing key records `null` for it.
- `pangolin_virtual_api_key` — virtual API keys for inference access.
- `pangolin_ai_provider`, `pangolin_ai_model`, `pangolin_ai_budget`, `pangolin_ai_provider_target` — the AI gateway stack.
- `pangolin_resource_policy_rules` — the inline access-policy rule set of a resource; this is where rules for `inference`-mode resources live.

New data source:

- `pangolin_ai_provider` — looks an AI provider up by `nice_id`. The provider's `api_key` is never exposed; `api_key_last_chars` is the display field.

New on existing resources:

- `pangolin_resource`: the `ssh`, `rdp`, `vnc`, and `inference` modes, plus the `users`, `roles`, `ai_providers`, and `ai_models` attributes.
- `pangolin_site_resource`: the `inference` mode and the `ai_providers` attribute.

## Upgrade checklist

1. Upgrade the Pangolin server to 1.27.0 or later and confirm the Integration API is enabled.
2. Back up your state (`terraform state pull > pangolin-state-backup.json`) — the state migration is one-way.
3. Bump the provider constraint to `>= 2.0.0, < 3.0.0` and run `terraform init -upgrade`.
4. Rewrite `pangolin_resource` blocks: drop `http`/`protocol`, set `mode`.
5. Rewrite `pangolin_site_resource` blocks: `site_id = N` becomes `site_ids = [N]`.
6. Update any rule import scripts or `import` blocks to the `resource_id/rule_id` form.
7. Run `terraform plan`. State upgrades automatically and refresh corrects values 1.x recorded incorrectly (for example `health_check.enabled`), so the plan is usually clean; review whatever updates it does show — for example `users`/`roles` convergence — like any other planned change.
8. Review the plan, then `terraform apply`.

## Rolling back

The state migration is one-way: once a `pangolin_resource` or `pangolin_site_resource` has been upgraded to schema version 1, provider 1.x cannot read it. To roll back, restore the pre-upgrade state backup (for example with `terraform state push`), pin `version = ">= 1.0.0, < 2.0.0"`, and apply with 1.x.

Provider 1.x also supports only Pangolin >= 1.16.1, < 1.18.0, so rolling the provider back means moving the server back out of the >= 1.27.0 window that step 1 moved it into — and anything created under 2.x (for example `inference`-mode resources) has to be dealt with on the older server as well. If a server downgrade is not viable, the practical path is to stay on 2.x and fix forward.