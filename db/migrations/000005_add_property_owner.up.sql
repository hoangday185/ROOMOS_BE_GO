-- 000005_add_property_owner: Thêm chủ sở hữu và thông tin ngân hàng VietQR vào properties

ALTER TABLE properties
  ADD COLUMN owner_account_id    UUID,
  ADD COLUMN bank_bin            VARCHAR,
  ADD COLUMN bank_account_number VARCHAR,
  ADD COLUMN bank_account_name   VARCHAR;

ALTER TABLE properties
  ADD CONSTRAINT fk_properties_owner FOREIGN KEY (owner_account_id) REFERENCES accounts(id) ON DELETE RESTRICT;

CREATE INDEX idx_properties_owner_account_id ON properties(owner_account_id);
