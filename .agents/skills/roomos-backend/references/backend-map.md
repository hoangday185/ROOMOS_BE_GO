# Backend source map

All paths are repository-relative. This is a navigation aid; re-read current source before changing behavior.

| Concern | Entry points |
| --- | --- |
| Bootstrap, Swagger `/docs`, response pipeline | `apps/api/src/main.ts` |
| Modules, logging, config validation | `apps/api/src/app.module.ts`, `apps/api/src/config/env.validation.ts` |
| Global auth and roles | `apps/api/src/shared/shared.module.ts`, `apps/api/src/shared/guard/`, `apps/api/src/shared/decorators/` |
| Error response and translations | `apps/api/src/shared/filter/global-exception.filter.ts`, `apps/api/src/shared/i18n/hepler.ts`, `apps/api/src/i18n/` |
| Success envelope | `apps/api/src/shared/interceptors/api-response.interceptor.ts`, `libs/shared/src/models/api.model.ts` |
| Contract exports | `libs/shared/src/index.ts`, `libs/shared/src/models/index.ts` |
| Token hashing and JWT | `apps/api/src/shared/services/hash.service.ts`, `apps/api/src/shared/services/token.service.ts` |
| Room map and history | `apps/api/src/modules/room/room.service.ts`, `apps/api/src/modules/room/room.repo.ts` |
| Invoice issue and snapshots | `apps/api/src/modules/invoice/invoice.service.ts` |
| Payment write and public invoice | `apps/api/src/modules/payment/payment.service.ts` |
| Telegram linking and notifications | `apps/api/src/modules/telegram/telegram.service.ts`, `apps/api/src/modules/telegram/telegram.repo.ts` |

## Existing behavior versus intended guarantees

- Invoice creation currently constructs a full calendar-month period and passes `extraLines: []`; the engine's partial-period and extra-line capability does not imply those endpoint features exist.
- Payment writes use a transaction, but current invoice reads do not request a row lock. Invoice duplicate detection and token creation also read before writing. If a task requires concurrency guarantees, inspect constraints and transaction isolation and test concurrent outcomes; do not claim existing transactions alone provide them.
- `computeInvoiceStatus` currently returns ISSUED when paidAmount <= 0, even for a zero total. Preserve or explicitly address that behavior when changing payment rules.
- Global roles/auth guards do not by themselves scope room or invoice queries to the active account.
- The E2E scaffold in `apps/api/test/app.e2e-spec.ts` loads the real AppModule and DB but does not reproduce `main.ts`'s global pipes, interceptors and filter.
- Legacy instructions such as CLAUDE.md mention mandatory date-fns and `.eslintrc`. Current source uses database code inside API, UTC date helpers, and `eslint.config.mjs`. Start with the maintained guides linked from README.md.
