BEGIN;

CREATE TABLE expense_category (
    uuid UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    account_uuid UUID NOT NULL REFERENCES account ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX expense_category_account_uuid_name_key ON expense_category (account_uuid, name);

COMMIT;
