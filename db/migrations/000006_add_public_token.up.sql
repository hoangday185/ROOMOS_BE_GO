-- 000006_add_public_token: Thêm public_token để người thuê xem hóa đơn không cần đăng nhập

ALTER TABLE invoices
  ADD COLUMN public_token VARCHAR;

CREATE UNIQUE INDEX uq_invoice_public_token
  ON invoices(public_token) WHERE public_token IS NOT NULL;
