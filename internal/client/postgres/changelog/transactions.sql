DROP TYPE IF EXISTS account_status;
DROP TYPE IF EXISTS account_tier;
CREATE TYPE account_status AS ENUM ('ACTIVE', 'INACTIVE', 'SUSPENDED');
CREATE TYPE  account_tier AS ENUM ('REGULAR', 'PRIORITY', 'PRIVATE');

DROP TABLE IF EXISTS accounts;
CREATE TABLE IF NOT EXISTS accounts (
    a_id           BIGSERIAL PRIMARY KEY,
    a_code           UUID        NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    a_acc_id         VARCHAR(255)        NOT NULL UNIQUE DEFAULT '',
    a_name VARCHAR(255)        NOT NULL DEFAULT '',
    a_balance      DECIMAL(18,2) NOT NULL DEFAULT 500000,
    a_status        account_status NOT NULL DEFAULT 'ACTIVE', -- 1: Active, 2: Inactive, 3: Blocked
    a_tier          account_tier NOT NULL DEFAULT 'REGULAR', -- 1: Regular, 2: Priority, 3: Private
    a_currency VARCHAR(10) NOT NULL DEFAULT 'IDR',
    a_created_at   TIMESTAMP   NOT NULL DEFAULT NOW(),
    a_updated_at   TIMESTAMP   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_accounts_acc_id_balance_status ON accounts(a_acc_id,a_balance,a_status);
CREATE INDEX IF NOT EXISTS idx_accounts_acc_id_status ON accounts(a_acc_id,a_status);

INSERT INTO accounts (a_code, a_acc_id, a_name, a_balance, a_currency) VALUES
('019d4f5e-38fb-7a56-9453-7b1423744675', 'ACC001', 'Sender 1', 500000, 'IDR'),
('019d4f5f-0dab-7837-83a1-025ac4806e4b', 'ACC002', 'Receiver 1', 500000, 'IDR');

DROP TYPE IF EXISTS transaction_status;
CREATE TYPE transaction_status AS ENUM ('PENDING', 'PROCESSING', 'SUCCESS', 'FAILED');

DROP TABLE IF EXISTS transactions;
CREATE TABLE IF NOT EXISTS transactions (
    t_id          BIGSERIAL PRIMARY KEY,
    t_code         UUID   NOT NULL DEFAULT gen_random_uuid()  ,
    t_reference_id VARCHAR(255)     NOT NULL DEFAULT '' ,
    t_external_id  UUID   NOT NULL DEFAULT gen_random_uuid()  ,
    t_status      transaction_status NOT NULL DEFAULT 'PENDING', -- 1: PENDING, 2: PROCESSING, 3: SUCCESS, 4: FAILED
    t_amount      DECIMAL(18,2) NOT NULL DEFAULT 0,
    t_currency    VARCHAR(3) NOT NULL DEFAULT 'IDR',
    t_sender_acc_id   VARCHAR(255) NOT NULL DEFAULT '',
    t_receiver_acc_id VARCHAR(255) NOT NULL DEFAULT '',
    t_error_message TEXT  NOT NULL DEFAULT '',
    t_created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    t_updated_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_transactions_id_code ON transactions(t_code);
CREATE UNIQUE INDEX idx_transactions_reference_id ON transactions(t_reference_id);
CREATE INDEX idx_transactions_status_created_at ON transactions(t_status,t_created_at);

DROP TYPE IF EXISTS transaction_type;
CREATE TYPE transaction_type AS ENUM ('DEBIT','CREDIT');

DROP TABLE IF EXISTS transactions_historical;
CREATE TABLE IF NOT EXISTS transactions_historical (
    th_id          BIGSERIAL PRIMARY KEY,
    th_code         UUID        NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    th_acc_id VARCHAR(255)        NOT NULL DEFAULT '',
    th_amount       DECIMAL(18,2) NOT NULL DEFAULT 0,
    th_type         transaction_type NOT NULL , -- 1: DEBIT, 2: CREDIT
    th_currency     VARCHAR(10) NOT NULL DEFAULT 'IDR',
    th_reference_id VARCHAR(255)        NOT NULL DEFAULT '',
    th_created_at   TIMESTAMP   NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_transactions_historical_reference_id_account_code_type ON transactions_historical(th_reference_id, th_acc_id, th_type);
