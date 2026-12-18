package postgres

import (
	"context"
	"database/sql"
	"errors"

	"schemeapp/backend/internal/ecommerce/application"
	"schemeapp/backend/internal/ecommerce/domain"
)

type InventoryRepo struct {
	DB *sql.DB
}

func (r InventoryRepo) ListStock(ctx context.Context) ([]application.InventoryView, error) {
	rows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, `
		SELECT s.id, s.sku_code, p.name, s.title, COALESCE(i.on_hand, 0), COALESCE(i.reserved, 0), COALESCE(i.on_hand - i.reserved, 0)
		FROM ecom_skus s
		JOIN ecom_products p ON p.id = s.product_id
		LEFT JOIN ecom_inventory i ON i.sku_id = s.id
		ORDER BY p.name, s.sku_code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]application.InventoryView, 0)
	for rows.Next() {
		var v application.InventoryView
		if err := rows.Scan(&v.SKUID, &v.SKUCode, &v.ProductName, &v.SKUTitle, &v.OnHand, &v.Reserved, &v.Available); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r InventoryRepo) GetForUpdate(ctx context.Context, skuID string) (*domain.StockItem, error) {
	var item domain.StockItem
	err := execFromCtx(ctx, r.DB).QueryRowContext(ctx, `
		SELECT sku_id, on_hand, reserved
		FROM ecom_inventory
		WHERE sku_id = $1
		FOR UPDATE`, skuID,
	).Scan(&item.SKUID, &item.OnHand, &item.Reserved)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, application.ErrNotFound
	}
	return &item, err
}

func (r InventoryRepo) Save(ctx context.Context, item *domain.StockItem) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		INSERT INTO ecom_inventory(sku_id, on_hand, reserved, updated_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (sku_id) DO UPDATE
		SET on_hand = EXCLUDED.on_hand, reserved = EXCLUDED.reserved, updated_at = now()`,
		item.SKUID, item.OnHand, item.Reserved,
	)
	return err
}

type CartRepo struct {
	DB    *sql.DB
	Media application.MediaStorage
}

func (r CartRepo) ensureCartID(ctx context.Context, userID string) (string, error) {
	var id string
	err := execFromCtx(ctx, r.DB).QueryRowContext(ctx, `
		INSERT INTO ecom_carts(user_id) VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = now()
		RETURNING id`, userID,
	).Scan(&id)
	return id, err
}

func (r CartRepo) GetCart(ctx context.Context, userID string) (application.Cart, error) {
	cartID, err := r.ensureCartID(ctx, userID)
	if err != nil {
		return application.Cart{}, err
	}
	rows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, `
		SELECT ci.sku_id, p.id, s.sku_code, p.name, s.title, p.hsn_code,
		       p.gst_rate_bps, p.gst_inclusive, s.price_minor, s.currency, ci.quantity,
		       COALESCE(i.on_hand - i.reserved, 0),
		       COALESCE((SELECT img.object_key FROM ecom_product_images img WHERE img.product_id = p.id ORDER BY img.sort_order ASC, img.created_at ASC LIMIT 1), '')
		FROM ecom_cart_items ci
		JOIN ecom_skus s ON s.id = ci.sku_id
		JOIN ecom_products p ON p.id = s.product_id
		LEFT JOIN ecom_inventory i ON i.sku_id = s.id
		WHERE ci.cart_id = $1 AND s.active = TRUE AND p.active = TRUE
		ORDER BY p.name, s.title`, cartID)
	if err != nil {
		return application.Cart{}, err
	}
	defer rows.Close()

	cart := application.Cart{ID: cartID, UserID: userID, Items: make([]application.CartLine, 0), Currency: "INR"}
	for rows.Next() {
		var line application.CartLine
		var gst int
		var imgKey string
		if err := rows.Scan(
			&line.SKUID, &line.ProductID, &line.SKUCode, &line.ProductName, &line.SKUTitle,
			&line.HSNCode, &gst, &line.GSTInclusive, &line.UnitPriceMinor, &line.Currency,
			&line.Quantity, &line.Available, &imgKey,
		); err != nil {
			return application.Cart{}, err
		}
		line.GSTRateBps = domain.GSTRateBps(gst)
		if imgKey != "" && r.Media != nil {
			if u, err := r.Media.PresignProductImageURL(ctx, imgKey); err == nil {
				line.ImageURL = u
			}
		}
		cart.Items = append(cart.Items, line)
	}
	return cart, rows.Err()
}

func (r CartRepo) UpsertItem(ctx context.Context, userID, skuID string, qty int) error {
	cartID, err := r.ensureCartID(ctx, userID)
	if err != nil {
		return err
	}
	_, err = execFromCtx(ctx, r.DB).ExecContext(ctx, `
		INSERT INTO ecom_cart_items(cart_id, sku_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, sku_id) DO UPDATE SET quantity = EXCLUDED.quantity`,
		cartID, skuID, qty,
	)
	return err
}

func (r CartRepo) RemoveItem(ctx context.Context, userID, skuID string) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		DELETE FROM ecom_cart_items ci
		USING ecom_carts c
		WHERE ci.cart_id = c.id AND c.user_id = $1 AND ci.sku_id = $2`, userID, skuID)
	return err
}

func (r CartRepo) ClearCart(ctx context.Context, userID string) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		DELETE FROM ecom_cart_items ci
		USING ecom_carts c
		WHERE ci.cart_id = c.id AND c.user_id = $1`, userID)
	return err
}

func (r CartRepo) ensureGuestCart(ctx context.Context, guestCartID string) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		INSERT INTO ecom_guest_carts(id) VALUES ($1::uuid)
		ON CONFLICT (id) DO UPDATE SET updated_at = now()`, guestCartID)
	return err
}

func (r CartRepo) GetGuestCart(ctx context.Context, guestCartID string) (application.Cart, error) {
	cart := application.Cart{ID: guestCartID, Items: make([]application.CartLine, 0), Currency: "INR"}
	rows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, `
		SELECT ci.sku_id, p.id, s.sku_code, p.name, s.title, p.hsn_code,
		       p.gst_rate_bps, p.gst_inclusive, s.price_minor, s.currency, ci.quantity,
		       COALESCE(i.on_hand - i.reserved, 0),
		       COALESCE((SELECT img.object_key FROM ecom_product_images img WHERE img.product_id = p.id ORDER BY img.sort_order ASC, img.created_at ASC LIMIT 1), '')
		FROM ecom_guest_cart_items ci
		JOIN ecom_skus s ON s.id = ci.sku_id
		JOIN ecom_products p ON p.id = s.product_id
		LEFT JOIN ecom_inventory i ON i.sku_id = s.id
		WHERE ci.guest_cart_id = $1::uuid AND s.active = TRUE AND p.active = TRUE
		ORDER BY p.name, s.title`, guestCartID)
	if err != nil {
		return cart, err
	}
	defer rows.Close()

	for rows.Next() {
		var line application.CartLine
		var gst int
		var imgKey string
		if err := rows.Scan(
			&line.SKUID, &line.ProductID, &line.SKUCode, &line.ProductName, &line.SKUTitle,
			&line.HSNCode, &gst, &line.GSTInclusive, &line.UnitPriceMinor, &line.Currency,
			&line.Quantity, &line.Available, &imgKey,
		); err != nil {
			return cart, err
		}
		line.GSTRateBps = domain.GSTRateBps(gst)
		if imgKey != "" && r.Media != nil {
			if u, err := r.Media.PresignProductImageURL(ctx, imgKey); err == nil {
				line.ImageURL = u
			}
		}
		cart.Items = append(cart.Items, line)
	}
	return cart, rows.Err()
}

func (r CartRepo) UpsertGuestItem(ctx context.Context, guestCartID, skuID string, qty int) error {
	if err := r.ensureGuestCart(ctx, guestCartID); err != nil {
		return err
	}
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		INSERT INTO ecom_guest_cart_items(guest_cart_id, sku_id, quantity)
		VALUES ($1::uuid, $2::uuid, $3)
		ON CONFLICT (guest_cart_id, sku_id) DO UPDATE SET quantity = EXCLUDED.quantity`,
		guestCartID, skuID, qty,
	)
	return err
}

func (r CartRepo) RemoveGuestItem(ctx context.Context, guestCartID, skuID string) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		DELETE FROM ecom_guest_cart_items
		WHERE guest_cart_id = $1::uuid AND sku_id = $2::uuid`, guestCartID, skuID)
	return err
}

func (r CartRepo) MergeGuestCart(ctx context.Context, guestCartID, userID string) error {
	cartID, err := r.ensureCartID(ctx, userID)
	if err != nil {
		return err
	}
	q := execFromCtx(ctx, r.DB)
	_, err = q.ExecContext(ctx, `
		INSERT INTO ecom_cart_items(cart_id, sku_id, quantity)
		SELECT $1::uuid, g.sku_id, g.quantity
		FROM ecom_guest_cart_items g
		WHERE g.guest_cart_id = $2::uuid
		ON CONFLICT (cart_id, sku_id) DO UPDATE
		SET quantity = ecom_cart_items.quantity + EXCLUDED.quantity`,
		cartID, guestCartID,
	)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `DELETE FROM ecom_guest_carts WHERE id = $1::uuid`, guestCartID)
	return err
}
