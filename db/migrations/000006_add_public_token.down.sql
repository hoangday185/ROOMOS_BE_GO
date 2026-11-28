DROP INDEX IF EXISTS uq_invoice_public_token;

ALTER TABLE invoices DROP COLUMN IF EXISTS public_token;
