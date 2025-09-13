CREATE TYPE payout_status AS ENUM ('pending', 'processing', 'completed', 'failed');

CREATE TABLE "payouts" (
    "id" VARCHAR(36) PRIMARY KEY,
    "creator_id" VARCHAR(36) NOT NULL REFERENCES users(id),
    "wallet_id" VARCHAR(36) NOT NULL REFERENCES wallets(id),
    "amount" DECIMAL(15, 2) NOT NULL,
    "status" payout_status NOT NULL DEFAULT 'pending',
    "destination_bank_code" VARCHAR(100) NOT NULL,
    "destination_account_number" VARCHAR(100) NOT NULL,
    "destination_account_holder_name" VARCHAR(255) NOT NULL,
    "gateway_disbursement_id" VARCHAR(255),
    "failure_reason" TEXT,
    "created_at" TIMESTAMPTZ NOT NULL,
    "updated_at" TIMESTAMPTZ NOT NULL
);