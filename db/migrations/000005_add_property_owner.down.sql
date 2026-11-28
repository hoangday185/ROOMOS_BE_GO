DROP INDEX IF EXISTS idx_properties_owner_account_id;

ALTER TABLE properties
  DROP CONSTRAINT IF EXISTS fk_properties_owner;

ALTER TABLE properties
  DROP COLUMN IF EXISTS bank_account_name,
  DROP COLUMN IF EXISTS bank_account_number,
  DROP COLUMN IF EXISTS bank_bin,
  DROP COLUMN IF EXISTS owner_account_id;
