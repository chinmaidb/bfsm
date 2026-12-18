CREATE TABLE IF NOT EXISTS ecom_guest_carts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ecom_guest_cart_items (
    guest_cart_id UUID NOT NULL REFERENCES ecom_guest_carts(id) ON DELETE CASCADE,
    sku_id UUID NOT NULL REFERENCES ecom_skus(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (guest_cart_id, sku_id)
);

ALTER TABLE parties
    ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES app_users(id);

CREATE UNIQUE INDEX IF NOT EXISTS parties_user_id_uidx
    ON parties(user_id) WHERE user_id IS NOT NULL;
