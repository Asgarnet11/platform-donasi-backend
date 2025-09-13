CREATE TYPE transaction_status AS ENUM ('pending', 'paid', 'failed');

CREATE TABLE "transactions" (
    "id" VARCHAR(36) PRIMARY KEY,
    "creator_id" VARCHAR(36) NOT NULL REFERENCES users(id),
    "donor_name" VARCHAR(255),
    "amount" DECIMAL(15, 2) NOT NULL,
    "message" TEXT,
    "status" transaction_status NOT NULL DEFAULT 'pending',
    "payment_gateway" VARCHAR(100) NOT NULL,
    "gateway_transaction_id" VARCHAR(255),
    "payment_url" TEXT,
    "created_at" TIMESTAMPTZ NOT NULL,
    "updated_at" TIMESTAMPTZ NOT NULL
);