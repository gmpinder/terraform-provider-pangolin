---
name: pangolin-virtual-api-key
description: Terraform `resource "pangolin_virtual_api_key"` — `resource_virtual_api_key.go`, string id import passthrough, emails never returned by GET (import ignores "emails"), `Select at least one public inference resource`, all_resources vs resource_ids mutually exclusive.
metadata:
  provider-object: pangolin_virtual_api_key (resource form)
---

# pangolin_virtual_api_key resource

Manages an organization virtual API key: a shared secret authenticating requests against the AI gateway. Implemented in `provider/resource_virtual_api_key.go`, registered as `NewVirtualApiKeyResource` at `provider/provider.go:100`.

## Attributes

- Required: `org_id` (changing it forces replace — no move endpoint), `name` (LengthAtLeast(1)).
- Optional: `description`, `user_id` (removing either sends an explicit null and clears it), `all_resources` (server default false), `resource_ids` (Int64 list of `mode = "inference"` resources), `valid_for_seconds` (> 0; omit = never expires, remove = clears the expiry), `send_email` / `send_to_attributed_user` (request-only mail triggers), `emails` (at most 20, mail recipients for that request only).
- Read-only: `id` (server-assigned **string**), `secret` (Sensitive), `expires_at` (null = never), `created_at`.

## Key behaviors

- The secret is handed out at create and by the single GET; update responses omit it, so the stored value is carried through (UseStateForUnknown + keep-known mapper). Import needs **no** `ImportStateVerifyIgnore` for `secret` — the GET returns it.
- `emails` is mail-only, never stored or returned: import must ignore `"emails"`, and removing the attribute undoes nothing (server-side update with emails is a mail send, clearing is a no-op).
- `resource_ids` must bind public inference resources: a non-`inference` id answers 400 `One or more resources are invalid public inference resources for this organization`; a manual key may never end up with no scope — 400 `Select at least one public inference resource, or enable all public inference resources`.
- `all_resources = true` and a non-empty `resource_ids` are mutually exclusive: rejected in ValidateConfig, with an Update backstop for the case validation cannot see (Optional+Computed `all_resources` carried forward from state). The only legal scope drop is `all_resources = true` together with `resource_ids = []` in the same apply — both fields gate into one body.

## Operations and endpoints

- Create: `PUT /org/{org}/virtual-api-key` (201, plaintext secret). Read: `GET /virtual-api-key/{id}` (includes the decrypted secret; 404 removes state with a `tflog.Warn`). Update: `POST /virtual-api-key/{id}` (response omits the secret). Delete: `DELETE /virtual-api-key/{id}` (hard delete; not-found returns quietly).
- Error titles: `Error creating virtual API key`, `Error reading virtual API key`, `Error updating virtual API key`, `Error deleting virtual API key`.
- Import: the key's own string id via `ImportStatePassthroughID` — correct here because the `id` attribute is a String; `ImportStateVerify` with `ImportStateVerifyIgnore: ["emails"]`.

## References

- `reference/internals.md` — attribute table, scope-clearing dance, literal 400 strings and mail-only semantics, all with `path:line`.

## See also

- `pangolin-ai-budget` — `virtual_api_key_id` is the one string scope there.
- `pangolin-resource` — only `mode = "inference"` resources can be bound.
