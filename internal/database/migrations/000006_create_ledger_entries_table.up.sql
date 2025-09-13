CREATE TYPE ledger_entry_type AS ENUM ('donation_credit', 'payout_debit', 'refund_debit');

CREATE TABLE "ledger_entries" (
    "id" VARCHAR(36) PRIMARY KEY,
    "wallet_id" VARCHAR(36) NOT NULL REFERENCES wallets(id),
    "transaction_id" VARCHAR(36) UNIQUE NOT NULL REFERENCES transactions(id),
    "amount" DECIMAL(15, 2) NOT NULL,
    "type" ledger_entry_type NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL
);