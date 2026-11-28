-- 000003_add_telegram_fields: Thêm các cột Telegram vào contract_occupants

ALTER TABLE contract_occupants
  ADD COLUMN telegram_chat_id    VARCHAR,
  ADD COLUMN telegram_link_token VARCHAR;

CREATE UNIQUE INDEX uq_contract_occupant_telegram_link_token
  ON contract_occupants(telegram_link_token) WHERE telegram_link_token IS NOT NULL;
