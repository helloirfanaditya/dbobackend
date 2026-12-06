-- +goose Up
-- +goose StatementBegin
CREATE TABLE transactions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id       UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    type            VARCHAR(20) NOT NULL CHECK (type IN ('TOPUP', 'PAYMENT', 'REFUND')),
    -- Nilai bertanda: + menambah saldo, - mengurangi saldo.
    -- Dengan begitu, SUM(amount) per wallet sama dengan saldo.
    amount          NUMERIC(15,2) NOT NULL CHECK (amount <> 0),
    reference_type  VARCHAR(20) NOT NULL CHECK (reference_type IN ('TOPUP', 'PAYMENT_INTENT', 'REFUND')),
    reference_id    UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_transactions_wallet_created ON transactions(wallet_id, created_at);
CREATE INDEX idx_transactions_reference ON transactions(reference_type, reference_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS transactions;
-- +goose StatementEnd
