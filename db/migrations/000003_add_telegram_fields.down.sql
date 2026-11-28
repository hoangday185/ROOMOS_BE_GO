DROP INDEX IF EXISTS uq_contract_occupant_telegram_link_token;

ALTER TABLE contract_occupants
  DROP COLUMN IF EXISTS telegram_link_token,
  DROP COLUMN IF EXISTS telegram_chat_id;
