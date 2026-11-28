-- 000001_init_schema: Khởi tạo schema cơ bản
-- Không bao gồm: accounts/refresh_tokens (000002), telegram fields (000003),
-- display_order (000004), owner_account_id/bank (000005), public_token (000006)

CREATE TABLE properties (
  id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  name             VARCHAR     NOT NULL,
  address          VARCHAR     NOT NULL,
  electric_unit_price     INTEGER NOT NULL,
  water_unit_price_meter  INTEGER NOT NULL,
  water_unit_price_person INTEGER NOT NULL,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_properties_id ON properties(id);

-- ----------------------------------------------------------------

CREATE TABLE persons (
  id                       UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  property_id              UUID        NOT NULL,
  full_name                VARCHAR     NOT NULL,
  date_of_birth            DATE        NOT NULL,
  gender                   VARCHAR(32) NOT NULL,
  id_card_number           VARCHAR,
  phone                    VARCHAR,
  id_card_issue_date       DATE,
  id_card_issue_place      VARCHAR,
  permanent_address        VARCHAR,
  hometown                 VARCHAR,
  nationality              VARCHAR     DEFAULT 'Việt Nam',
  ethnicity                VARCHAR,
  occupation               VARCHAR,
  workplace                VARCHAR,
  id_card_front_image      VARCHAR,
  id_card_back_image       VARCHAR,
  note                     TEXT,
  created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_persons_property    FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE RESTRICT,
  CONSTRAINT chk_persons_gender     CHECK (gender IN ('MALE', 'FEMALE', 'OTHER')),
  CONSTRAINT uq_persons_prop_idcard UNIQUE (property_id, id_card_number)
);

CREATE INDEX idx_persons_property_id ON persons(property_id);

-- ----------------------------------------------------------------

CREATE TABLE service_items (
  id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  property_id  UUID        NOT NULL,
  name         VARCHAR     NOT NULL,
  default_price INTEGER    NOT NULL,
  charge_type  VARCHAR(32) NOT NULL,
  is_active    BOOLEAN     NOT NULL DEFAULT true,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_service_items_property FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE RESTRICT,
  CONSTRAINT chk_service_items_charge_type CHECK (charge_type IN ('FIXED', 'PER_PERSON', 'PER_QUANTITY'))
);

CREATE INDEX idx_service_items_property_id ON service_items(property_id);

-- ----------------------------------------------------------------

CREATE TABLE rooms (
  id                   UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
  property_id          UUID         NOT NULL,
  room_number          VARCHAR      NOT NULL,
  floor                INTEGER,
  room_type            VARCHAR,
  base_rent_price      INTEGER      NOT NULL,
  area                 DOUBLE PRECISION NOT NULL,
  max_occupants        INTEGER      NOT NULL,
  rental_status        VARCHAR(32)  NOT NULL DEFAULT 'AVAILABLE',
  is_under_maintenance BOOLEAN      NOT NULL DEFAULT false,
  note                 TEXT,
  created_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_rooms_property           FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE RESTRICT,
  CONSTRAINT chk_rooms_rental_status     CHECK (rental_status IN ('AVAILABLE', 'OCCUPIED')),
  CONSTRAINT uq_rooms_property_number    UNIQUE (property_id, room_number)
);

CREATE INDEX idx_rooms_property_id ON rooms(property_id);

-- ----------------------------------------------------------------

CREATE TABLE billing_periods (
  id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  property_id  UUID        NOT NULL,
  month        INTEGER     NOT NULL,
  year         INTEGER     NOT NULL,
  period_label VARCHAR     NOT NULL,
  closing_date DATE        NOT NULL,
  status       VARCHAR(32) NOT NULL DEFAULT 'OPEN',
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_billing_periods_property FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE RESTRICT,
  CONSTRAINT chk_billing_periods_status  CHECK (status IN ('OPEN', 'CLOSED')),
  CONSTRAINT uq_billing_periods_prop_month_year UNIQUE (property_id, month, year)
);

CREATE INDEX idx_billing_periods_property_id ON billing_periods(property_id);

-- ----------------------------------------------------------------
-- contracts: theo DBML D04 — KHÔNG có expected_end_date, chỉ có actual_end_date

CREATE TABLE contracts (
  id                              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  property_id                     UUID        NOT NULL,
  room_id                         UUID        NOT NULL,
  contract_code                   VARCHAR     NOT NULL,
  start_date                      DATE        NOT NULL,
  actual_end_date                 DATE,
  rent_price                      INTEGER     NOT NULL,
  deposit_amount                  INTEGER     NOT NULL,
  billing_occupant_count_override INTEGER,
  water_billing_mode              VARCHAR(32) NOT NULL,
  electric_unit_price_override    INTEGER,
  water_unit_price_override       INTEGER,
  status                          VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
  created_at                      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at                      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_contracts_property         FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE RESTRICT,
  CONSTRAINT fk_contracts_room             FOREIGN KEY (room_id) REFERENCES rooms(id) ON DELETE RESTRICT,
  CONSTRAINT chk_contracts_status          CHECK (status IN ('ACTIVE', 'ENDED')),
  CONSTRAINT chk_contracts_water_mode      CHECK (water_billing_mode IN ('BY_METER', 'BY_PERSON')),
  CONSTRAINT uq_contracts_code             UNIQUE (contract_code)
);

-- Mỗi phòng chỉ có 1 hợp đồng ACTIVE tại một thời điểm
CREATE UNIQUE INDEX uq_contract_active_room ON contracts(room_id) WHERE status = 'ACTIVE';

CREATE INDEX idx_contracts_property_id ON contracts(property_id);
CREATE INDEX idx_contracts_room_id     ON contracts(room_id);

-- ----------------------------------------------------------------

CREATE TABLE contract_occupants (
  id                           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  contract_id                  UUID        NOT NULL,
  person_id                    UUID        NOT NULL,
  role                         VARCHAR(32) NOT NULL,
  relationship_to_representative VARCHAR,
  move_in_date                 DATE        NOT NULL,
  move_out_date                DATE,
  is_counted_for_billing       BOOLEAN     NOT NULL DEFAULT true,
  temp_residence_status        VARCHAR(32) NOT NULL DEFAULT 'NOT_DECLARED',
  temp_residence_from          DATE,
  temp_residence_to            DATE,
  temp_residence_note          TEXT,
  created_at                   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at                   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_contract_occupants_contract FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE RESTRICT,
  CONSTRAINT fk_contract_occupants_person   FOREIGN KEY (person_id) REFERENCES persons(id) ON DELETE RESTRICT,
  CONSTRAINT chk_contract_occupants_role    CHECK (role IN ('REPRESENTATIVE', 'MEMBER')),
  CONSTRAINT chk_contract_occupants_temp_status CHECK (temp_residence_status IN ('NOT_DECLARED', 'DECLARED', 'EXPIRED'))
);

CREATE INDEX idx_contract_occupants_contract_move_out ON contract_occupants(contract_id, move_out_date);
CREATE INDEX idx_contract_occupants_person_id         ON contract_occupants(person_id);

-- ----------------------------------------------------------------
-- contract_services: theo DBML D07 — dùng effective_from/effective_to thay vì is_active

CREATE TABLE contract_services (
  id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  contract_id     UUID        NOT NULL,
  service_item_id UUID        NOT NULL,
  unit_price      INTEGER     NOT NULL,
  quantity        INTEGER     NOT NULL DEFAULT 1,
  effective_from  DATE        NOT NULL,
  effective_to    DATE,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_contract_services_contract     FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE RESTRICT,
  CONSTRAINT fk_contract_services_service_item FOREIGN KEY (service_item_id) REFERENCES service_items(id) ON DELETE RESTRICT
);

CREATE INDEX idx_contract_services_contract_id ON contract_services(contract_id);

-- ----------------------------------------------------------------

CREATE TABLE meter_readings (
  id                       UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id                  UUID        NOT NULL,
  contract_id              UUID        NOT NULL,
  billing_period_id        UUID        NOT NULL,
  utility_type             VARCHAR(32) NOT NULL,
  previous_index           INTEGER     NOT NULL,
  current_index            INTEGER     NOT NULL,
  is_opening_reading       BOOLEAN     NOT NULL DEFAULT false,
  meter_was_replaced       BOOLEAN     NOT NULL DEFAULT false,
  index_before_replacement INTEGER,
  consumption              INTEGER     NOT NULL,
  reading_date             DATE        NOT NULL,
  note                     TEXT,
  created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_meter_readings_room           FOREIGN KEY (room_id) REFERENCES rooms(id) ON DELETE RESTRICT,
  CONSTRAINT fk_meter_readings_contract       FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE RESTRICT,
  CONSTRAINT fk_meter_readings_billing_period FOREIGN KEY (billing_period_id) REFERENCES billing_periods(id) ON DELETE RESTRICT,
  CONSTRAINT chk_meter_readings_utility_type  CHECK (utility_type IN ('ELECTRIC', 'WATER'))
);

CREATE UNIQUE INDEX uq_meter_reading_room_period_utility
  ON meter_readings(room_id, billing_period_id, utility_type);
CREATE INDEX idx_meter_reading_room_utility_period
  ON meter_readings(room_id, utility_type, billing_period_id);

-- ----------------------------------------------------------------

CREATE TABLE invoices (
  id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  contract_id       UUID        NOT NULL,
  room_id           UUID        NOT NULL,
  billing_period_id UUID        NOT NULL,
  invoice_code      VARCHAR     NOT NULL,
  issue_date        DATE,
  due_date          DATE,
  period_from       DATE        NOT NULL,
  period_to         DATE        NOT NULL,
  subtotal          INTEGER     NOT NULL,
  total_amount      INTEGER     NOT NULL,
  paid_amount       INTEGER     NOT NULL DEFAULT 0,
  remaining_amount  INTEGER     NOT NULL,
  status            VARCHAR(32) NOT NULL DEFAULT 'DRAFT',
  is_final_invoice  BOOLEAN     NOT NULL DEFAULT false,
  void_reason       TEXT,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_invoices_contract       FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE RESTRICT,
  CONSTRAINT fk_invoices_room           FOREIGN KEY (room_id) REFERENCES rooms(id) ON DELETE RESTRICT,
  CONSTRAINT fk_invoices_billing_period FOREIGN KEY (billing_period_id) REFERENCES billing_periods(id) ON DELETE RESTRICT,
  CONSTRAINT chk_invoices_status        CHECK (status IN ('DRAFT', 'ISSUED', 'PARTIAL', 'PAID', 'VOID')),
  CONSTRAINT uq_invoices_code           UNIQUE (invoice_code)
);

-- Một hợp đồng chỉ có 1 hóa đơn CHƯA HỦY trong mỗi kỳ
CREATE UNIQUE INDEX uq_invoice_contract_period
  ON invoices(contract_id, billing_period_id) WHERE status <> 'VOID';
CREATE INDEX idx_invoices_billing_period_status ON invoices(billing_period_id, status);

-- ----------------------------------------------------------------

CREATE TABLE invoice_line_items (
  id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  invoice_id  UUID        NOT NULL,
  line_type   VARCHAR(32) NOT NULL,
  description VARCHAR     NOT NULL,
  quantity    INTEGER     NOT NULL,
  unit        VARCHAR     NOT NULL,
  unit_price  INTEGER     NOT NULL,
  amount      INTEGER     NOT NULL,
  sort_order  INTEGER     NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_invoice_line_items_invoice FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE CASCADE,
  CONSTRAINT chk_invoice_line_items_type   CHECK (line_type IN (
    'RENT', 'ELECTRIC', 'WATER_METER', 'WATER_PERSON',
    'SERVICE', 'DAMAGE', 'DEPOSIT_APPLY', 'DISCOUNT', 'ADJUSTMENT'
  ))
);

CREATE INDEX idx_invoice_line_items_invoice_id ON invoice_line_items(invoice_id);

-- ----------------------------------------------------------------

CREATE TABLE payments (
  id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  invoice_id     UUID        NOT NULL,
  amount         INTEGER     NOT NULL,
  payment_method VARCHAR(32) NOT NULL,
  paid_at        TIMESTAMPTZ NOT NULL,
  note           TEXT,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_payments_invoice          FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE RESTRICT,
  CONSTRAINT chk_payments_payment_method  CHECK (payment_method IN ('CASH', 'BANK_TRANSFER'))
);

CREATE INDEX idx_payments_invoice_id ON payments(invoice_id);
