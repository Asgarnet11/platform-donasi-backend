CREATE TABLE "wallets" (
    "id" VARCHAR(36) PRIMARY KEY,
    "user_id" VARCHAR(36) UNIQUE NOT NULL REFERENCES users(id),
    "balance" DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    "created_at" TIMESTAMPTZ NOT NULL,
    "updated_at" TIMESTAMPTZ NOT NULL
);