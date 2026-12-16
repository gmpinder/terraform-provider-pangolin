# pangolin_resource_ai_provider resource internals

All citations are workspace-relative `path:line`; upstream citations name the pinned reference repo `pangolin@1.28.3`. `openapi.yaml` anchors are against the current worktree copy (`tests/env/config/openapi.yaml`), which the container regenerates on stack bring-up and renumbers — grep fresh before acting. Re-anchored 2026-12-16 against the current worktree.

## Registration and TypeName

- TypeName built at `provider/resource_resource_ai_provider.go:47-49`: `resp.TypeName = req.ProviderTypeName + "_resource_ai_provider"` (`:48`).
- Factory `NewResourceAiProviderResource` at `:27-29`; marker vars `var _ resource.Resource` (`:24`) and `ResourceWithImportState` (`:25`).
- Registered in `Resources()` at `provider/provider.go:99`.
- Model `resourceAiProviderResourceModel` at `provider/resource_resource_ai_provider.go:35-45` — nine fields: `ID`, `ResourceID`, `ProviderID`, `AccessMode`, `Enabled`, and the four provider echoes.

## Attribute table (schema map, `provider/resource_resource_ai_provider.go:51-112`)

`lines` spans each attribute from its declaration line to its own closing brace.

| tfsdk | Go field | Type | req/computed | constraints | lines |
|---|---|---|---|---|---|
| `id` | `ID` | `schema.StringAttribute` (`:55`) | Computed (`:56`) | composite `<resource_id>/<provider_id>`; "Attachments have no server-side id; the pair is the identity of the attachment and the import identifier" (`:57`) | 55-58 |
| `resource_id` | `ResourceID` | Int64 (`:59`) | Required (`:60`) | `RequiresReplace` (`:62-64`); `int64validator.AtLeast(1)` (`:65-67`); description names the `mode = "inference"` precondition (`:61`) | 59-68 |
| `provider_id` | `ProviderID` | Int64 (`:69`) | Required (`:70`) | `RequiresReplace` (`:72-74`); `AtLeast(1)` (`:75-77`); description names the org + enabled preconditions (`:71`) | 69-78 |
| `access_mode` | `AccessMode` | String (`:79`) | Optional+Computed (`:80-81`) | `Default: stringdefault.StaticString("inherit")` (`:82`); `OneOf(inherit, select)` (`:84-86`) | 79-87 |
| `enabled` | `Enabled` | Bool (`:88`) | Optional+Computed (`:89-90`) | `Default: booldefault.StaticBool(true)` (`:91`); distinct from `provider_enabled` (`:92`) | 88-93 |
| `provider_name` | `ProviderName` | String (`:94`) | Computed (`:95`) | echoed from the attachment list (`:96`) | 94-97 |
| `provider_type` | `ProviderType` | String (`:98`) | Computed (`:99`) | echoed (`:100`) | 98-101 |
| `provider_nice_id` | `ProviderNiceID` | String (`:102`) | Computed (`:103`) | echoed (`:104`) | 102-105 |
| `provider_enabled` | `ProviderEnabled` | Bool (`:106`) | Computed (`:107`) | the provider's own enabled flag, distinct from the attachment's `enabled` (`:108`) | 106-109 |

The resource-level `MarkdownDescription` (`:53`) carries the full contract in prose — inference-mode precondition, the two provider preconditions, whole-list-replace sibling preservation, and the concurrent-create race with its `depends_on` guidance — because generated docs render no defaults, validators, or modifiers (ledger §Systemic DOCS-GAP). It renders verbatim at `docs/resources/resource_ai_provider.md:6`/`:11`.

## Identity: the pair, the composite id, and import

- The attachment has NO server-side id; the pair `(resource_id, provider_id)` is the identity. The `id` attribute is the composite string `"<resource_id>/<provider_id>"`, seeded at settle (`provider/resource_resource_ai_provider.go:202`) and at Read (`:296`); the shape is pinned by `resourceAiProviderIDShape = regexp.MustCompile(`^\d+/\d+$`)` (`provider/resource_resource_ai_provider_test.go:27`).
- `ImportState` (`provider/resource_resource_ai_provider.go:365-404`): splits `req.ID` on `/` (`:370`), requires exactly two non-empty parts (`:372-378`, error `Unexpected Import Identifier` / `Expected import identifier with format: resource_id/provider_id. Got: %q` `:373-376`), parses each half through `parseRuleImportPart` (`:384`, `:393`; the rule-import helper reused so the digits-only dialect and its sanctioned `//nolint` stay in one place, comment `:380-383`), seeds both roots `resource_id` and `provider_id` (`:402-403`); the follow-up Read seeds everything else.
- `examples/resources/pangolin_resource_ai_provider/import-by-string-id.tf` documents the identifier with three `import` blocks, parents first (`:6-19`; guidance comment `:1-5` — an unimported parent leaves its id unknown and the RequiresReplace modifiers would destroy the just-imported attachment). The filename is what tfplugindocs hardcodes for the Import section (`tf-plugin-docs@v0.25.0` `README.md:246-247`, `CHANGELOG.md:40`); it renders at `docs/resources/resource_ai_provider.md:159-205`.

## Server-side preconditions (`pangolin@1.28.3`)

All write routes (set/add/remove) enforce the same preconditions; all 400 unless noted:

- The resource must exist: else 404 `"Resource not found"` (`setResourceAiProviders.ts:87-100`; the list route too, `listResourceAiProviders.ts:61-71`).
- The resource must use `mode "inference"`: else 400 `"AI providers can only be attached to inference-mode resources"` (`setResourceAiProviders.ts:95-102` message `:97`; `addAiProviderToResource.ts:95-102`; `removeAiProviderFromResource.ts:95-102`). The LIST route has NO mode check — a non-inference resource lists empty (`listResourceAiProviders.ts:61-73`).
- Every `providerId` must exist in the resource's organization: else 400 `"One or more AI providers were not found in this organization"` (`resolveProviderAttachments`, `aiInferenceResource.ts:137-141`).
- No attached provider may be disabled: else 400 ``"AI provider with ID ${providerId} is disabled"`` (`aiInferenceResource.ts:143-148`).
- Duplicate `providerId`s are not an error: `normalizeAttachments` keeps the last entry per provider (`aiInferenceResource.ts:80-100` — a `Map` whose `set` overwrites, so the final entry wins).
- The set route passes `requireAtLeastOne: false` (`setResourceAiProviders.ts:102-113`, call at `:105`), so an empty list clears every attachment.

## Write path: read-modify-write through the set endpoint

- `plannedResourceAiProviderAttachment` (`provider/resource_resource_ai_provider.go:132-138`) builds this provider's entry from the plan: `AccessMode`/`Enabled` as `ValueStringPointer`/`ValueBoolPointer` — both carry schema defaults so the planned values are always known; a nil pointer would still be harmless because the server defaults match (`:128-131`). Note the `int(...)` narrowing of `ProviderID` at `:134` (ledger §Resource AI provider NIT row).
- `spliceResourceAiProviderAttachment` (`:147-163`, comment `:140-146`) builds the full body from the currently listed attachments: every sibling is resent exactly as listed, this provider's entry is dropped from the list and re-appended last — under the server's last-wins dedupe the drop is what makes the planned entry the winner.
- Create (`:213-240`): list (`:221-225`) → set (`:227-232`) → settle (`:234`). Update (`:307-340`): same through the plan (`:321-325`, `:327-332`); the pair is RequiresReplace so the planned pair equals the prior state's and the composite id stays stable (comment `:316-320`).
- `SetResourceAiProviders` (`internal/client/resource_ai_provider.go:87-97`): a nil slice is normalized to an empty one (`:88-90`) so the body always carries `"providers": []` rather than null, which the server's `z.array` would reject; the response data is empty (`:85-86`).
- **Race**: concurrent creates that share a resource interleave their list→set rounds and the last writer's whole-list body wins, silently dropping the other attachment. Serialize with `depends_on` — `examples/resources/pangolin_resource_ai_provider/resource_multiple.tf:13-14` (secondary depends on primary; comment `:1-7` records the requirement) and the test fixture `provider/resource_resource_ai_provider_test.go:762-767` (and its flip variant `:813-820`).

## The add endpoint (parity-only, deliberately unwired)

- `AddResourceAiProvider` (`internal/client/resource_ai_provider.go:118-125`), `POST /resource/{resourceId}/ai-providers/add` (`openapi.yaml:15013-15069`), body `{providerId}`. No caller in the repo.
- The handler rewrites the whole list around the target: every other attachment keeps its `accessMode`/`enabled`, but the target provider is FORCED to `accessMode "inherit"` and `enabled true` (`addAiProviderToResource.ts:104-118`, forced entry `:113-117`) — it cannot express this resource's attributes, so the shipped resource goes through the set endpoint instead. The method mirrors the API surface for parity; its doc comment (`internal/client/resource_ai_provider.go:106-110`) points at the ledger row, which is why the row lands in the same push as the feature.

## The remove endpoint and its spec drift

- `RemoveResourceAiProvider` (`internal/client/resource_ai_provider.go:140-147`), `POST /resource/{resourceId}/ai-providers/remove` (`openapi.yaml:15070-15125`, 200), body `{providerId}`. An absent attachment yields 404 `"AI provider is not attached to this resource"` (`removeAiProviderFromResource.ts:104-113`), mapped to `NotFoundError` by `doRequest`.
- **Spec drift**: the endpoint description says `"At least one provider must remain"` (`openapi.yaml:15072-15074`), but the handler calls `resolveProviderAttachments` with `requireAtLeastOne: false` (`removeAiProviderFromResource.ts:123-127`, flag at `:126`) — the last attachment CAN be removed and the resource left with none. Delete tolerates the 404 for exactly this reason (comment `provider/resource_resource_ai_provider.go:353-357`).

## access_mode select and the model-list gap

- `access_mode = "select"` attaches cleanly with no model subset: the attachment only declares the mode (`provider/resource_resource_ai_provider.go:83`; `examples/resources/pangolin_resource_ai_provider/resource_select.tf:1-4` records the boundary).
- The models a select-mode resource actually serves ride `GET/POST /resource/{resourceId}/ai-models` (`openapi.yaml:14564` GET `:14565`, POST replace `:14647`), `/ai-models/add` (`:14719`), `/ai-models/remove` (`:14783`) — ActionsEnum-gated (`pangolin@1.28.3` `server/auth/actions.ts:64-65`, wired in `server/routers/external.ts:456-521`) — which have NO client method and NO TF surface (ledger §Resource AI provider). Choosing models for a select-mode attachment is dashboard/raw-API today. The site-resource twin of the whole family (`/site-resource/{siteResourceId}/ai-providers[|/add|/remove]`, `openapi.yaml:27824`, `:27998`, `:28055`) is likewise unmodeled — v1 scoped to public inference resources.

## Operations and client endpoints

- List: `ListResourceAiProviders` — `internal/client/resource_ai_provider.go:51-62`, `GET /resource/%d/ai-providers` (`openapi.yaml:14839-14937`, "Public Resource" tag `:14844-14845`); no pagination, no query parameters; unwraps the `{"providers": [...]}` envelope (`:57-61`). Called at `provider/resource_resource_ai_provider.go:183` (settle), `:221` (Create), `:250` (Read), `:321` (Update).
- Set: `SetResourceAiProviders` — `:87-97`, `POST` same path (`openapi.yaml:14938-15012`, 201); response data empty, so the list is the only read-back path (`:85-86`).
- Add: `AddResourceAiProvider` — `:118-125` (`openapi.yaml:15013-15069`); unwired (above).
- Remove: `RemoveResourceAiProvider` — `:140-147` (`openapi.yaml:15070-15125`); called at `provider/resource_resource_ai_provider.go:350` (Delete) and by the Disappears fixture's out-of-band detach (`provider/resource_resource_ai_provider_test.go:529`).

## Wire types (`internal/client/resource_ai_provider.go`)

- `ResourceAiProvider` (`:18-26`) — the read-only list item: `ProviderID`, `Enabled` (the attachment's flag), `AccessMode`, `NiceID`, `Name`, `Type`, `ProviderEnabled` (the provider's own flag). All seven are spec-required (`openapi.yaml:14868-14921`); the response-only fields (`niceId`/`name`/`type`/`providerEnabled`) must not ride the set body. The list query selects both enabled flags from its INNER JOIN of `resourceAiProviders` and `aiProviders` (`pangolin@1.28.3` `aiInferenceResource.ts:338-355`, join `:350-353`, flags `:345-346`) — a deleted provider makes the attachment vanish from the list, which is the Read list-miss path.
- `ResourceAiProviderAttachment` (`:38-42`) — the set-body entry: `ProviderID` plus `accessMode`/`enabled` as `omitempty` pointers (nil omits and lets the server default apply; a set pointer sends the explicit value). The body schema is `strictObject` with `additionalProperties: false` (`openapi.yaml:14963-14983`; `pangolin@1.28.3` `aiInferenceResource.ts:24-28`).
- `ProviderID` is Go `int` in both wire types and in the add/remove signatures (`:19`, `:39`, `:118`, `:140`) while ids are `int64` elsewhere in the client — theoretical, accepted at review (ledger §Resource AI provider NIT row).

## Settle and Read behavior

- `settleResourceAiProvider` (`provider/resource_resource_ai_provider.go:180-211`, comment `:176-179`): re-lists after the write (the set endpoint answers with empty data), errors with title `Error settling AI provider attachment` (`:185`), or when the written attachment is missing from the fresh list (`:191-199`, message `"AI provider attachment %d/%d was written but is missing from the resource's attachment list."`), and seeds `id`, `access_mode`, `enabled`, and the four echoes from the settled item (`:202-208`).
- Read (`:242-305`): 404 branch (`:252-268`) — the parent resource is gone, so the attachment went with it: `tflog.Warn` `"AI provider attachment %d/%d was deleted out-of-band, removing it from state"` (`:257-260`) then `RemoveResource` (`:266`). List-miss branch (`:273-291`) — detached out-of-band or the provider deleted: warn `"…was detached out-of-band, removing it from state"` (`:280-283`), `RemoveResource` (`:289`). Other list failures add `Error reading AI provider attachment` (`:269`).
- Re-seed (`:296-302`): the pair and composite id are already in state (import seeds the pair; create/update write pair and id); Read keeps them and seeds everything else from the settled item, so ImportStateVerify passes with no attribute ignores (`provider/resource_resource_ai_provider_test.go:58-75`).

## Literal error strings (`provider/resource_resource_ai_provider.go`)

- `Error creating AI provider attachment` (`:223`, `:230`); `Error reading AI provider attachment` (`:269`); `Error updating AI provider attachment` (`:323`, `:330`); `Error deleting AI provider attachment` (`:360`); `Error settling AI provider attachment` (`:185`, `:192`); `Unexpected Import Identifier` (`:374`, `:387`, `:396`).

## Acceptance tests (`provider/resource_resource_ai_provider_test.go`)

Seven groups:

- `TestAccResourceAiProvider_Basic` (`:38`) — the minimal signed-off example: nothing optional configured, so `access_mode` lands in its `inherit` default and `enabled` in its `true` default (`:90-91`), the pair attributes echo the parents' ids (`:86-87`), the four echoes mirror the provider (`:95-98`), and the composite id matches the shape regexp (`:101`). The import step (`:58-75`) pins the composite identifier via `testAccResourceAiProviderImportIdentifier` (`:484-512`, built from the state's own pair attributes) with `ImportStateVerify` — the composite id round-trips and Read seeds everything else.
- `TestAccResourceAiProvider_Select` (`:110`) — `resource_select.tf`: `access_mode = "select"` lands verbatim (`:139`), no model subset configured.
- `TestAccResourceAiProvider_Disabled` (`:153`) — `resource_disabled.tf`: the attachment stores `enabled = false` (`:200`) while `provider_enabled` stays true (`:203`); flipping back updates in place — the PreApply plan check (`:180-184`) is the in-place guard, because the composite id derives from the unchanged pair and cannot tell an update from a silent recreate on its own (comment `:162-166`).
- `TestAccResourceAiProvider_Multiple` (`:224`) — `resource_multiple.tf`: two attachments on one inference resource, each an independent state entry, the secondary serialized behind the primary by `depends_on` (fixture `:762-767`); the composite ids differ (`:290`); flipping the secondary's flag updates it in place while the read-modify-write resends the primary untouched — asserted at the state level (`:298-307`).
- `TestAccResourceAiProvider_Update` (`:317`) — the in-place update surface: `inherit`→`select` and the enabled flip together while the pair (and the composite id) stays put; PreApply pins the update action (`:343-346`) and the required PostApplyPostRefresh empty plan pins convergence through the set endpoint (`:347-349`).
- `TestAccResourceAiProvider_Disappears` (`:400`) — out-of-band detach through the remove endpoint (`testAccDeleteResourceAiProviderOutOfBand` `:518-530`, issuing the call a non-Terraform actor would; removing the LAST attachment is legal, comment `:393-399`) → Read removes state (non-empty plan `:422`) → recreate starts from the empty remainder; destroy tolerates the remove answering 404 afterwards (`:433-435`). The gone-check (`:537-564`) treats the parent's list answering 404 as proof the attachment went with it.
- `TestAccResourceAiProvider_ValidationExpectError` (`:444`) — an http-mode parent is rejected at apply with the server's inference-mode 400. The `ExpectError` pattern (`:460`) is the house precedent for long wrapped server messages: the harness re-renders the apply failure wrapping the JSON across lines, so each space becomes `\s+` and the hyphen in `inference-mode` gets `\s*` after it — `AI\s+providers\s+can\s+only\s+be\s+attached\s+to\s+inference-\s*mode\s+resources` — matching wherever the wrap falls while the whole sequence still pins this error against unrelated 400s (comment `:453-459`).
- All cases: `CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource_ai_provider", testAccCheckResourceAiProviderGone)` (`:52` etc.), randomized fixture identities via `testRandToken()`, fixtures inside the `test-tf` org, known-type providers carry an explicit `upstream_url` (`:566-571`).

## Examples (`examples/resources/pangolin_resource_ai_provider/`)

Five files, developer-signed-off:

- `resource.tf` — the minimal inherit attachment; comment `:1-4` records the inference-mode-only rule.
- `resource_disabled.tf` — `enabled = false`; stored but serving no models until flipped (`:1-2`).
- `resource_select.tf` — `access_mode = "select"`; comment `:1-4` records that the model subset lives under the resource's AI model list API, outside this resource.
- `resource_multiple.tf` — two attachments; comment `:1-7` records the whole-list-replace serialization requirement (`depends_on` at `:14`) and the dedupe-by-provider rule; the serialized shape is the contract the tests pin.
- `import-by-string-id.tf` — the composite import with parents first (`:1-19`); the filename tfplugindocs hardcodes for the `## Import` section (above).