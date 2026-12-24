---
name: provider-schema-descriptions
description: The MarkdownDescription format for this provider's schemas — use when writing or reviewing description text in `provider/resource_*.go`: the resource-level "Manages ..." intro (thematic paragraphs, 300-500 tokens via `uvx ttok`, closing "See [...] in the Pangolin documentation." link) and property descriptions (1-2 sentences: constraints plus at most one operational fact). Covers the split between schema prose and the construct skill's `reference/internals.md`, the docs-link mapping, and the verification loop.
metadata:
  cross-cutting: schema descriptions
---

# provider-schema-descriptions

The description format designed and applied across all 14 resources on 2026-12-24. Two registers, one split of responsibility: the schema carries what a user must know to configure the object; the construct skill's `reference/internals.md` carries the operational contract.

## Resource-level description (the "Manages ..." intro)

`schema.Schema.MarkdownDescription` on the V1 schema. It renders verbatim under the resource H1 and in the page frontmatter.

- **Band**: 300-500 tokens, measured with `uvx ttok '<text>'` (gpt-5 tokenizer; the `uvx ttok *` allow rule lives in `.opencode/opencode.jsonc`).
- **Paragraphs, never one block**: split at the idea boundaries into thematic paragraphs, blank-line separated. The standard shape — what the object is / creating (actions + server-side effects) / updating (in-place vs replacement + post-update writes) / reading (read-back, write-only, drift, out-of-band) / deleting (+ cross-construct caveats). Not every intro needs all five; split where the ideas exist.
- **Closing link paragraph**: every intro ends with `See [<page title>](<url>) in the Pangolin documentation.` The mapping, the new-construct rule, and the Model Routing trap: `reference/format-mechanics.md`.
- **Content** — describe the actions the resource takes in Pangolin: what create/update/read/delete do; server-side side effects (auto-created objects, generated ids/secrets, forced values, hashing); replacement triggers and why the API has no endpoint for them; write-only and drift semantics; out-of-band deletion behavior; cross-construct facts a user must know. Use product terms (site, resource, target, relay, site connector); engineering names only where a schema name carries them (`newt_id`).
- **No server error strings** — they live in the construct skill's `reference/internals.md`.
- **Worked examples**: `pangolin_resource` (341 tokens), `pangolin_role` (309), `pangolin_ai_model` (315) — measured with `uvx ttok` at the description pass; the paragraph breaks and the closing link add only a few tokens each.

## Property descriptions

Per-attribute `MarkdownDescription`: **1-2 sentences**.

1. What the attribute is, plus its **constraints** — bounds, enums, defaults, mode gating, replacement facts. The ledger rule: validators, defaults, and plan modifiers never render in generated docs, so every constraint must be doc-visible ("positive integer", the rule `value` match-enum→format mapping with its ASN sub-forms, non-rendered defaults).
2. Plus **at most one critical operational fact** — whole-set replacement, a write-once bearer, a dual-owned flag that produces a perpetual diff.

Target ≲200 chars; constraints win over the target. Exemplars: the `pin_code_wo`/`passcode_wo`/`basic_auth_wo` one-liners (write-only-ness + bounds + bump pointer); the `pangolin_rule` `value` mapping (constraint preservation); the `pangolin_site_resource` intro's `enabled`-flag sentence (accuracy — describe what the code does, not what one might expect: the create endpoint rejects `enabled`, so `enabled = false` converges on the next apply).

## The full contract lives in the construct skill

Server error strings, edge-case mechanics, write-order, keep-known hazards, and drift rationale belong in `.opencode/skills/<construct>/reference/internals.md` — not in schema prose. The description pass moved exactly that material out of the intros and attribute descriptions; the ledger's systemic row ("carry constraints in `MarkdownDescription` prose"; `provider-defects` §Systemic) is what this format operationalizes.

## Scope rules

- V0 legacy schemas are frozen — they never render; never touch them.
- Data sources follow the property rules (they were out of this format's design session).
- Validator `MarkdownDescription()` methods are out of scope — validators never render.
- Only `MarkdownDescription` values change — never schema elements, validators, defaults, or plan modifiers.

## Verification

- `uvx ttok '<text>'` keeps the intro in the 300-500 band.
- `make docs`, then inspect the rendered page: the paragraphs must render verbatim under the H1, and the CI drift check (regenerate + `git diff --exit-code docs/`) must stay clean — the `provider-docs` skill carries the mechanics.

## References

- `reference/format-mechanics.md` — the docs-link mapping (14 constructs, verified against the live docs), the Model Routing vs Model Catalog trap, the Go `\n\n` string mechanics and render-pipeline citations, and the token-measurement provenance. Read before writing an intro's closing paragraph or editing a description string in Go.
