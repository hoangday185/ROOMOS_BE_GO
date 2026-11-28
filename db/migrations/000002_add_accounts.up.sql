-- 000002_add_accounts: Thêm bảng accounts và refresh_tokens

CREATE TABLE accounts (
  id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  phone         VARCHAR     NOT NULL,
  password_hash VARCHAR     NOT NULL,
  role          VARCHAR(32) NOT NULL DEFAULT 'LANDLORD',
  full_name     VARCHAR,
  avatar_url    VARCHAR,
  is_active     BOOLEAN     NOT NULL DEFAULT true,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_accounts_phone UNIQUE (phone),
  CONSTRAINT chk_accounts_role CHECK (role IN ('ADMIN', 'LANDLORD'))
);

CREATE TABLE refresh_tokens (
  id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  token_hash  VARCHAR(64) NOT NULL,
  device_id   VARCHAR(64) NOT NULL,
  account_id  UUID        NOT NULL,
  expires_at  TIMESTAMPTZ NOT NULL,
  revoked_at  TIMESTAMPTZ,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_refresh_tokens_account FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE RESTRICT,
  CONSTRAINT uq_refresh_tokens_hash    UNIQUE (token_hash)
);

CREATE INDEX idx_refresh_tokens_account_id ON refresh_tokens(account_id);
