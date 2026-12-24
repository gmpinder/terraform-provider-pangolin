---
name: pangolin-site-resource
description: Terraform `resource "pangolin_site_resource"` — `site_ids`, inference mode, `ai_providers`, `Failed to get roles for site resource`.
metadata:
  provider-object: pangolin_site_resource (resource form)
---

# pangolin_site_resource resource

Manages a Pangolin site resource (the ingress/egress thing attached to a site). Implemented in `provider/resource_site_resource.go`, registered at `provider/provider.go:89`. `Schema()` serves `schemaV1` (`:359`); the frozen `schemaV0` (`:32-155`) migrates forward through `UpgradeState` (`:796-834`), which wraps the old `site_id` scalar into a one-element list (`:810-812`) and seeds `ai_providers` with typed `SetNull` (`:827`).

## Attributes (schemaV1)

Required: `org_id` (String, RequiresReplace), `name` (String), `mode` (String, `OneOf("host","cidr","inference")`). Optional, mode-conditional: `site_ids` (List of Int64, RequiresReplace) and `destination` (String) — required for host/cidr, inference carries neither (§Inference mode). Optional set: `ai_providers` — entries `{provider_id, access_mode?, enabled?}`, inference-only (§AI gateway attribute). Optional+Computed: `enabled`, `user_ids`, `role_ids`/`client_ids`, `tcp_port_range_string`/`udp_port_range_string`, `disable_icmp`; Optional only: `alias`; Computed: `id` (API `siteResourceId`), `nice_id`. Full table: `reference/internals.md`.

## Inference mode

Inference site resources are the AI-gateway endpoints: the server requires neither `site_ids` nor `destination` (create refines skip inference, `createSiteResource.ts:177-196`, `:200-213`).

- **Plan-time diagnostics**: host/cidr null `site_ids`/`destination` fails the plan in `ModifyPlan` (`:650-704`) — `site_ids is required when mode is "host" or "cidr"...` / `destination is required when...` (`:687-697`). Inference passes both through; the server is the arbiter.
- **Server coercion**: inference forces `tcp_port_range_string` to `"443,80"` and `disable_icmp` to `true` on BOTH create and update (`createSiteResource.ts:590-592`, `:612-623`; `updateSiteResource.ts:584-586`, `:608-618`). `coerceInferencePortControls` (`:739-750`) forces the planned values only when the CONFIG value is null — the framework applies schema defaults BEFORE ModifyPlan, so planned-side nullness is not the omitted signal. Explicitly-set non-coerced values pass through and drift — server arbitration; the descriptions carry the forced-value facts, the drift rationale lives in `reference/internals.md` and the coercion comment. `udp` needs no coercion (the server forces `""` = schema default).

## AI gateway attribute (`ai_providers`)

The site twin of `pangolin_resource`'s `ai_providers` — same set semantics (order-insensitive, server list order, whole-set replace, last-wins dedupe) and the same load-bearing `ModifyPlan` reconstruction against the framework set-defaults bug (#783/#867/#1036; full chain in the `pangolin-resource` skill). Site-specific:

- **The set endpoint is the only write path honoring `access_mode`/`enabled`**: the create body coerces every `aiProviders` entry to inherit/true (`createSiteResource.ts:334-352`); the update body is strict without the key (`updateSiteResource.ts:45`, `:97`) — the client's create projection carries no field for it (`SiteResource` doubles as the update body — strict-object hazard).
- Create writes when non-null (`:447-455`); Update on change (`:621-631`); Read reflects the list (`:557-567`). Replacing attachments prunes model rows; leaving inference clears the AI config (`updateSiteResource.ts:654-660`). No site `ai_models` surface — future work (ledger).

## Operations and endpoints

Create: `PUT /org/{org}/site-resource` — the client projects onto a flat `SiteResourceCreate` (`internal/client/site_resource.go:35-47`) omitting `enabled`/`siteResourceId`. Read: `GetSiteResource` scans `GET /org/{org}/site-resources` (`:91-103`) — no single-object endpoint — then fetches roles/users/clients and the AI-provider list. Update: `POST /site-resource/{id}`. Delete: `DELETE /site-resource/{id}`. Import: `org_id/<numeric id>`.

## Pitfalls

- Missing on Read removes state: the scan miss raises `NotFoundError` "failed to find site resource %d for org %s" (`internal/client/site_resource.go:102`); Read's `IsNotFound` branch warns and removes state (`:470-490`).
- All three sub-fetch errors share the title `Failed to get roles for site resource` (`:525`, `:534`, `:544`), added without `return`.
- `user_ids` is a list of strings; `role_ids`/`client_ids` lists of numbers.
- `site_ids` is state-aware on the empty side: inference returns an empty `siteIds`; omitted config converges null, explicit `site_ids = []` converges `[]` (`:505-520`). Update re-sends `site_ids` — `[]` for inference, server-safe (refine passes `updateSiteResource.ts:199-216`; handler forces `updatedSiteIds = []` `:664-676`).
- **`enabled` is create-blind**: the create body forbids it, so the projection drops it and `enabled = false` is ignored on create; only `POST /site-resource/{id}` accepts it (`updateSiteResource.ts:67`).
- Import errors: `Expected import identifier with format: org_id/id` / `Expected id to be an integer. Got: %q`.

## References

- `reference/internals.md` — attribute table, ModifyPlan/coercion detail, client endpoints (incl. `site_resource_ai_provider.go`), error strings, upgrade path, acceptance tests, doc/code discrepancies; all cited `path:line`.

## See also

- `pangolin-resource` — the org-resource twin of `ai_providers`; the framework set-defaults bug chain lives there.
- `pangolin-site` / `pangolin-site-data-source` — supply `site_ids`. `pangolin-ai-provider` — supplies `provider_id`. `pangolin-target` — attaches via `resource_id`.