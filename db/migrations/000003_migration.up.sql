BEGIN;

CREATE TABLE expense (
    uuid UUID PRIMARY KEY,
    amount BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    account_uuid UUID NOT NULL REFERENCES account ON DELETE CASCADE,
    category_uuid UUID REFERENCES expense_category ON DELETE SET NULL,
    spent_at DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX expense_account_uuid_spent_at ON expense (account_uuid, spent_at);

COMMIT;