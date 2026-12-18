-- E-commerce foundation: UPI settings, catalog, inventory, cart, orders,
-- scheme credit redemptions, idempotent outbox consumer tracking, and permissions.

ALTER TABLE firm_profile
    ADD COLUMN IF NOT EXISTS upi_vpa TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS upi_payee_name TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS ecom_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ecom_products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID REFERENCES ecom_categories(id),
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    hsn_code TEXT NOT NULL DEFAULT '',
    gst_rate_bps INTEGER NOT NULL DEFAULT 0 CHECK (gst_rate_bps IN (0, 500, 1200, 1800, 2800)),
    gst_inclusive BOOLEAN NOT NULL DEFAULT TRUE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS ecom_products_category_idx ON ecom_products(category_id) WHERE active = TRUE;

CREATE TABLE IF NOT EXISTS ecom_skus (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES ecom_products(id) ON DELETE CASCADE,
    sku_code TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    price_minor BIGINT NOT NULL CHECK (price_minor > 0),
    currency TEXT NOT NULL DEFAULT 'INR',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS ecom_skus_product_idx ON ecom_skus(product_id);

CREATE TABLE IF NOT EXISTS ecom_product_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES ecom_products(id) ON DELETE CASCADE,
    object_key TEXT NOT NULL UNIQUE,
    file_name TEXT NOT NULL DEFAULT '',
    content_type TEXT NOT NULL DEFAULT 'image/jpeg',
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS ecom_product_images_product_idx ON ecom_product_images(product_id, sort_order);

CREATE TABLE IF NOT EXISTS ecom_inventory (
    sku_id UUID PRIMARY KEY REFERENCES ecom_skus(id) ON DELETE CASCADE,
    on_hand INTEGER NOT NULL DEFAULT 0 CHECK (on_hand >= 0),
    reserved INTEGER NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (reserved <= on_hand)
);

CREATE TABLE IF NOT EXISTS ecom_carts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES app_users(id) ON DELETE CASCADE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ecom_cart_items (
    cart_id UUID NOT NULL REFERENCES ecom_carts(id) ON DELETE CASCADE,
    sku_id UUID NOT NULL REFERENCES ecom_skus(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (cart_id, sku_id)
);

CREATE SEQUENCE IF NOT EXISTS ecom_order_number_seq START 1001;

CREATE TABLE IF NOT EXISTS ecom_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number TEXT NOT NULL UNIQUE DEFAULT ('ORD-' || to_char(now(), 'YYYY') || '-' || lpad(nextval('ecom_order_number_seq')::text, 5, '0')),
    user_id UUID NOT NULL REFERENCES app_users(id),
    member_id UUID REFERENCES members(id),
    party_id UUID REFERENCES parties(id),
    status TEXT NOT NULL CHECK (status IN ('placed', 'paid', 'packed', 'shipped', 'delivered', 'cancelled')),
    subtotal_minor BIGINT NOT NULL CHECK (subtotal_minor >= 0),
    tax_minor BIGINT NOT NULL CHECK (tax_minor >= 0),
    total_minor BIGINT NOT NULL CHECK (total_minor >= 0),
    scheme_credit_minor BIGINT NOT NULL DEFAULT 0 CHECK (scheme_credit_minor >= 0),
    payable_minor BIGINT NOT NULL CHECK (payable_minor >= 0),
    currency TEXT NOT NULL DEFAULT 'INR',
    payment_method TEXT NOT NULL CHECK (payment_method IN ('upi_qr', 'cash', 'upi', 'bank_transfer', 'card', 'cheque', 'scheme_credit')),
    payment_status TEXT NOT NULL CHECK (payment_status IN ('pending', 'paid', 'failed', 'refunded')),
    payment_reference TEXT NOT NULL DEFAULT '',
    upi_uri TEXT NOT NULL DEFAULT '',
    shipping_name TEXT NOT NULL,
    shipping_phone TEXT NOT NULL,
    shipping_address TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    idempotency_key TEXT UNIQUE,
    placed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    paid_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS ecom_orders_user_idx ON ecom_orders(user_id, placed_at DESC);
CREATE INDEX IF NOT EXISTS ecom_orders_status_idx ON ecom_orders(status, placed_at DESC);

CREATE TABLE IF NOT EXISTS ecom_order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES ecom_orders(id) ON DELETE CASCADE,
    sku_id UUID NOT NULL REFERENCES ecom_skus(id),
    sku_code TEXT NOT NULL,
    product_name TEXT NOT NULL,
    sku_title TEXT NOT NULL,
    hsn_code TEXT NOT NULL DEFAULT '',
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price_minor BIGINT NOT NULL CHECK (unit_price_minor > 0),
    gst_rate_bps INTEGER NOT NULL DEFAULT 0,
    gst_inclusive BOOLEAN NOT NULL DEFAULT TRUE,
    tax_minor BIGINT NOT NULL CHECK (tax_minor >= 0),
    line_total_minor BIGINT NOT NULL CHECK (line_total_minor >= 0)
);

CREATE INDEX IF NOT EXISTS ecom_order_items_order_idx ON ecom_order_items(order_id);

CREATE TABLE IF NOT EXISTS ecom_scheme_redemptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES ecom_orders(id) ON DELETE CASCADE,
    enrollment_id UUID NOT NULL REFERENCES enrollments(id),
    member_id UUID NOT NULL REFERENCES members(id),
    amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
    status TEXT NOT NULL CHECK (status IN ('reserved', 'applied', 'voided')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS ecom_scheme_redemptions_enrollment_idx ON ecom_scheme_redemptions(enrollment_id) WHERE status <> 'voided';

CREATE TABLE IF NOT EXISTS event_outbox_processed (
    event_id UUID NOT NULL,
    handler_name TEXT NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, handler_name)
);

-- Register E-commerce permissions for company_admin, promoter, and member roles.
INSERT INTO role_permissions(role_id, permission)
SELECT r.id, p.permission
FROM company_roles r
JOIN (VALUES
    ('company_admin', 'ecommerce.store.use'),
    ('company_admin', 'ecommerce.catalog.read'),
    ('company_admin', 'ecommerce.catalog.manage'),
    ('company_admin', 'ecommerce.inventory.manage'),
    ('company_admin', 'ecommerce.orders.read'),
    ('company_admin', 'ecommerce.orders.manage'),
    ('member', 'ecommerce.store.use'),
    ('member', 'ecommerce.catalog.read'),
    ('promoter', 'ecommerce.store.use'),
    ('promoter', 'ecommerce.catalog.read')
) AS p(role_key, permission) ON p.role_key = r.role_key
ON CONFLICT (role_id, permission) DO NOTHING;
