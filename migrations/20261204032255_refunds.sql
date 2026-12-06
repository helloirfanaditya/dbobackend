-- +goose Up
-- +goose StatementBegin
CREATE TABLE refunds (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_intent_id  UUID NOT NULL REFERENCES payment_intents(id) ON DELETE CASCADE,
    merchant_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount             NUMERIC(15,2) NOT NULL CHECK (amount > 0),
    reason             VARCHAR(255),
    status             VARCHAR(20) NOT NULL DEFAULT 'REQUESTED'
                       CHECK (status IN ('REQUESTED', 'APPROVED', 'REJECTED', 'SUCCESS', 'FAILED')),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refunds_merchant ON refunds(merchant_id, created_at);
CREATE INDEX idx_refunds_payment_intent ON refunds(payment_intent_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS refunds;
-- +goose StatementEnd
