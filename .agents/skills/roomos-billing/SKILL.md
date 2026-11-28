---
name: roomos-billing
description: Implement or review RoomOS rent, utility consumption, occupant counts, service charges, invoice snapshots, and payment status calculations. Use for billing-engine changes and their invoice/payment integration in apps/api.
---

# RoomOS billing

Read root `AGENTS.md`. Read the affected engine implementation and its tests before changing formulas; compare the relevant BRD rule when business intent matters. Paths below are repository-relative.

## Boundaries

`libs/billing-engine/src` contains pure functions with explicit input/output types in `types.ts`. Runtime imports may only use local files and `@roomos/shared`. Do not add DB calls, framework imports, clock reads or external date libraries. API services load data, call the engine and persist the result.

`apps/api/src/modules/invoice/invoice.service.ts` prepares inputs and snapshots returned lines in a transaction. `apps/api/src/modules/payment/payment.service.ts` records Payment and recomputes aggregates. `apps/api/src/modules/invoice/invoice-status.util.ts` owns payment status calculation; do not duplicate it or relocate it during an unrelated change.

## Preserve current semantics unless the task changes them

- `rent.ts`: full month uses contract rent; partial period includes both endpoints, floors daily unit price first, then multiplies by occupied days. This differs from flooring only after prorating the full rent; a change requires an explicit business decision.
- `consumption.ts`: normal consumption is current minus previous; replacement is indexBeforeReplacement minus previous plus current, and missing replacement index throws.
- `occupants.ts`: count only billable occupants present on closingDate; moving out on closingDate still counts. Override uses nullish fallback, so zero is a valid explicit override.
- `invoice.ts`: contract electric/water overrides take precedence over property prices. BY_METER requires water readings; BY_PERSON uses billable count. Services support FIXED, PER_PERSON and PER_QUANTITY.
- Amounts are integer VND, rounded per line. Extra lines pass through their supplied amounts; maintain their domain/schema validation rather than silently recalculating them. sortOrder is assigned after assembling lines.
- API invoice total is the sum of lines, persisted prices are snapshots, and rent comes from Contract rather than Room. Existing API creation uses a full month and no manual extra lines; engine capabilities do not automatically extend the endpoint.
- Payment status uses the sum of actual Payments through `computeInvoiceStatus`; overpayment may produce negative remainingAmount. Do not clamp or hand-set status without a requested rule change. Check existing zero-total behavior before adjusting thresholds.
- Date-only helpers use UTC components and ISO strings. Keep results independent of the machine timezone.

## Verification

Use Vitest tests in `libs/billing-engine/test` for changed formulas and boundary cases: fractional daily rent, leap February, closing-date move-in/out, zero overrides, replaced meter, and service charge mode as applicable. Test observable expected VND amounts and quantities, not a second copy of the formula.

Run `pnpm --filter @roomos/billing-engine run test`; shared contract changes also need shared build/tests. Build shared then engine then API when validating integration. Payment status tests live at `apps/api/src/modules/invoice/invoice-status.util.spec.ts` and use Jest. Mock persistence for service tests or use an explicitly configured disposable DB when verifying constraints/concurrency.
