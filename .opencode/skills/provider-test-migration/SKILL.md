---
name: provider-test-migration
description: Migrating this provider's acceptance-test steps from legacy `Check:` to `ConfigStateChecks` — the `TestCheckResourceAttr` field mapping, `knownvalue.SetPartial` element consumption, `json.Number` state decoding, and the out-of-band delete helper for the `TestAcc*_Disappears` steps. Use when converting, reviewing, or debugging a `Check:` step, or when choosing the knownvalue for an attribute assertion.
metadata:
  scope: provider/*_test.go
---

# Check to ConfigStateChecks migration

Every step in `provider/*_test.go` migrated on branch `upgrade-test-suite` (`make test-acc` 25/25, 2026-12-05). Never reintroduce `Check:`, and never mix `Check:` and `ConfigStateChecks` in one step.

## Field mapping

| Legacy | Replacement |
|---|---|
| `TestCheckResourceAttr` | `ExpectKnownValue` + `knownvalue.StringExact`; `Bool` for bool and `Int32Exact` for int32 schema attributes |
| `TestCheckResourceAttrSet` | `knownvalue.NotNull()` — marginally weaker: NotNull also passes `""` |
| `TestCheckTypeSetElemAttr` / `TestCheckTypeSetElemNestedAttrs` | `knownvalue.SetSizeExact` / `ListSizeExact` plus a membership check |
| `CheckDestroy` | no equivalent — stays a `TestCheckFunc` (`testAccCheckGoneAfterDestroy`) |

- **Match the provider schema type** or the check type-fails; a numeric-looking id stays `StringExact` when the schema says string.
- terraform-plugin-testing decodes the JSON state with `dec.UseNumber`, so numeric attributes surface as `json.Number` whose `String()` is the verbatim digits (`"22"`, never `2.2e+01`); `stateAttributeValueToString` in `provider/test_utils_test.go` encodes this.

## Set and list membership

- `knownvalue.SetPartial` **consumes each element it matches** — distinct expectations need distinct elements.
- The legacy `".*"` checks were existential and independent, so their matches could reuse elements. To preserve that semantics wrap expectations in `listContains(...)` (`provider/test_utils_test.go`), a custom `knownvalue.Check` (`CheckValue(any) error` + `String()`) that existentially matches every expectation against any element.

## Disappears steps

- Move the out-of-band delete from a `TestCheckFunc` into `testAccDeleteOutOfBandStateCheck(typeName, resourceName, issueDelete)`, **appended last** in the step's `ConfigStateChecks` — `append(testAccXDisappearsChecks(), testAccDeleteOutOfBandStateCheck(...))` — and retain `ExpectNonEmptyPlan: true`.
- The `issueDelete` callback is `func(ctx context.Context, id string, attributes map[string]string) error` (`provider/test_utils_test.go:134`, builder `:167`); `CheckState` passes the check's own context through to it (`:162`), so the delete rides the harness's request context. Every per-construct helper follows that shape (e.g. `testAccDeleteIdpOutOfBand` `provider/resource_idp_test.go:95`).
- The gone-check is the opposite boundary: `CheckDestroy` stays a `TestCheckFunc` (`testAccCheckGoneAfterDestroy`, `provider/test_utils_test.go:61`) and the harness hands it no context, so each `testAccCheck*Gone` calls the client with `context.Background()` (e.g. `provider/resource_idp_test.go:166`). Do not reach for `t.Context()` there — the test may already be finishing, and cancelling that context would fail a check that is only proving the object is gone.
- `ConfigStateChecks` run **sequentially in slice order** post-apply/post-refresh, the same slot the legacy `Check` occupied, so the delete belongs after the attribute assertions it is meant to follow.
- Pair with a recreate step carrying the same attribute checks minus the delete, as in `provider/resource_target_test.go`.
