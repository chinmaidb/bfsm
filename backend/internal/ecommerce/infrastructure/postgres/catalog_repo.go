package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"schemeapp/backend/internal/ecommerce/application"
	"schemeapp/backend/internal/ecommerce/domain"
)

type CatalogRepo struct {
	DB *sql.DB
}

func (r CatalogRepo) ListCategories(ctx context.Context, activeOnly bool) ([]domain.Category, error) {
	q := `SELECT id, name, slug, description, active FROM ecom_categories`
	if activeOnly {
		q += ` WHERE active = TRUE`
	}
	q += ` ORDER BY name`
	rows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Category
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.Active); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r CatalogRepo) SaveCategory(ctx context.Context, cat domain.Category) (domain.Category, error) {
	q := execFromCtx(ctx, r.DB)
	var out domain.Category
	if cat.ID == "" {
		err := q.QueryRowContext(ctx, `
			INSERT INTO ecom_categories(name, slug, description, active)
			VALUES ($1, $2, $3, $4)
			RETURNING id, name, slug, description, active`,
			cat.Name, cat.Slug, cat.Description, cat.Active,
		).Scan(&out.ID, &out.Name, &out.Slug, &out.Description, &out.Active)
		return out, err
	}
	err := q.QueryRowContext(ctx, `
		UPDATE ecom_categories
		SET name=$2, slug=$3, description=$4, active=$5, updated_at=now()
		WHERE id=$1
		RETURNING id, name, slug, description, active`,
		cat.ID, cat.Name, cat.Slug, cat.Description, cat.Active,
	).Scan(&out.ID, &out.Name, &out.Slug, &out.Description, &out.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return out, application.ErrNotFound
	}
	return out, err
}

func (r CatalogRepo) UpsertCategoryBySlug(ctx context.Context, cat domain.Category) (domain.Category, bool, error) {
	var out domain.Category
	var inserted bool
	err := execFromCtx(ctx, r.DB).QueryRowContext(ctx, `
		INSERT INTO ecom_categories(name, slug, description, active)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (slug) DO UPDATE
		SET name = EXCLUDED.name, active = EXCLUDED.active, updated_at = now()
		RETURNING id, name, slug, description, active, (xmax = 0)`,
		cat.Name, cat.Slug, cat.Description, cat.Active,
	).Scan(&out.ID, &out.Name, &out.Slug, &out.Description, &out.Active, &inserted)
	return out, inserted, err
}

func (r CatalogRepo) ListProducts(ctx context.Context, activeOnly bool, categoryID, query string) ([]domain.Product, error) {
	var conds []string
	var args []any
	if activeOnly {
		conds = append(conds, "p.active = TRUE")
	}
	if strings.TrimSpace(categoryID) != "" {
		args = append(args, strings.TrimSpace(categoryID))
		conds = append(conds, fmt.Sprintf("p.category_id = $%d", len(args)))
	}
	if strings.TrimSpace(query) != "" {
		args = append(args, "%"+strings.TrimSpace(query)+"%")
		conds = append(conds, fmt.Sprintf("(p.name ILIKE $%d OR p.description ILIKE $%d)", len(args), len(args)))
	}
	sqlText := `
		SELECT p.id, COALESCE(p.category_id::text, ''), COALESCE(c.name, ''), p.name, p.slug, p.description,
		       p.hsn_code, p.gst_rate_bps, p.gst_inclusive, p.active
		FROM ecom_products p
		LEFT JOIN ecom_categories c ON c.id = p.category_id`
	if len(conds) > 0 {
		sqlText += " WHERE " + strings.Join(conds, " AND ")
	}
	sqlText += " ORDER BY p.created_at DESC LIMIT 200"

	rows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]domain.Product, 0)
	byID := make(map[string]int)
	for rows.Next() {
		var p domain.Product
		var gst int
		if err := rows.Scan(&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.Slug, &p.Description, &p.HSNCode, &gst, &p.GSTInclusive, &p.Active); err != nil {
			return nil, err
		}
		p.GSTRateBps = domain.GSTRateBps(gst)
		byID[p.ID] = len(products)
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(products) == 0 {
		return products, nil
	}

	skuRows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, `
		SELECT s.id, s.product_id, s.sku_code, s.title, s.price_minor, s.currency, s.active,
		       COALESCE(i.on_hand - i.reserved, 0)
		FROM ecom_skus s
		LEFT JOIN ecom_inventory i ON i.sku_id = s.id
		ORDER BY s.price_minor ASC`)
	if err != nil {
		return nil, err
	}
	defer skuRows.Close()
	for skuRows.Next() {
		var s domain.SKU
		if err := skuRows.Scan(&s.ID, &s.ProductID, &s.SKUCode, &s.Title, &s.PriceMinor, &s.Currency, &s.Active, &s.Available); err != nil {
			return nil, err
		}
		if idx, ok := byID[s.ProductID]; ok {
			if !activeOnly || s.Active {
				products[idx].SKUs = append(products[idx].SKUs, s)
			}
		}
	}
	if err := skuRows.Err(); err != nil {
		return nil, err
	}

	imgRows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, `
		SELECT id, product_id, object_key, file_name, content_type, sort_order
		FROM ecom_product_images
		ORDER BY sort_order ASC, created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer imgRows.Close()
	for imgRows.Next() {
		var img domain.ProductImage
		if err := imgRows.Scan(&img.ID, &img.ProductID, &img.ObjectKey, &img.FileName, &img.ContentType, &img.SortOrder); err != nil {
			return nil, err
		}
		if idx, ok := byID[img.ProductID]; ok {
			products[idx].Images = append(products[idx].Images, img)
		}
	}
	return products, imgRows.Err()
}

func (r CatalogRepo) GetProduct(ctx context.Context, id string) (domain.Product, error) {
	var p domain.Product
	var gst int
	err := execFromCtx(ctx, r.DB).QueryRowContext(ctx, `
		SELECT p.id, COALESCE(p.category_id::text, ''), COALESCE(c.name, ''), p.name, p.slug, p.description,
		       p.hsn_code, p.gst_rate_bps, p.gst_inclusive, p.active
		FROM ecom_products p
		LEFT JOIN ecom_categories c ON c.id = p.category_id
		WHERE p.id = $1`, id,
	).Scan(&p.ID, &p.CategoryID, &p.CategoryName, &p.Name, &p.Slug, &p.Description, &p.HSNCode, &gst, &p.GSTInclusive, &p.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return p, application.ErrNotFound
	}
	if err != nil {
		return p, err
	}
	p.GSTRateBps = domain.GSTRateBps(gst)

	skuRows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, `
		SELECT s.id, s.product_id, s.sku_code, s.title, s.price_minor, s.currency, s.active,
		       COALESCE(i.on_hand - i.reserved, 0)
		FROM ecom_skus s
		LEFT JOIN ecom_inventory i ON i.sku_id = s.id
		WHERE s.product_id = $1
		ORDER BY s.price_minor ASC`, p.ID)
	if err != nil {
		return p, err
	}
	defer skuRows.Close()
	for skuRows.Next() {
		var s domain.SKU
		if err := skuRows.Scan(&s.ID, &s.ProductID, &s.SKUCode, &s.Title, &s.PriceMinor, &s.Currency, &s.Active, &s.Available); err != nil {
			return p, err
		}
		p.SKUs = append(p.SKUs, s)
	}

	imgRows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, `
		SELECT id, product_id, object_key, file_name, content_type, sort_order
		FROM ecom_product_images
		WHERE product_id = $1
		ORDER BY sort_order ASC, created_at ASC`, p.ID)
	if err != nil {
		return p, err
	}
	defer imgRows.Close()
	for imgRows.Next() {
		var img domain.ProductImage
		if err := imgRows.Scan(&img.ID, &img.ProductID, &img.ObjectKey, &img.FileName, &img.ContentType, &img.SortOrder); err != nil {
			return p, err
		}
		p.Images = append(p.Images, img)
	}
	return p, imgRows.Err()
}

func (r CatalogRepo) SaveProduct(ctx context.Context, prod domain.Product) (domain.Product, error) {
	q := execFromCtx(ctx, r.DB)
	var out domain.Product
	var gst int
	if prod.ID == "" {
		err := q.QueryRowContext(ctx, `
			INSERT INTO ecom_products(category_id, name, slug, description, hsn_code, gst_rate_bps, gst_inclusive, active)
			VALUES (NULLIF($1,'')::uuid, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, COALESCE(category_id::text, ''), name, slug, description, hsn_code, gst_rate_bps, gst_inclusive, active`,
			prod.CategoryID, prod.Name, prod.Slug, prod.Description, prod.HSNCode, int(prod.GSTRateBps), prod.GSTInclusive, prod.Active,
		).Scan(&out.ID, &out.CategoryID, &out.Name, &out.Slug, &out.Description, &out.HSNCode, &gst, &out.GSTInclusive, &out.Active)
		out.GSTRateBps = domain.GSTRateBps(gst)
		return out, err
	}
	err := q.QueryRowContext(ctx, `
		UPDATE ecom_products
		SET category_id=NULLIF($2,'')::uuid, name=$3, slug=$4, description=$5, hsn_code=$6,
		    gst_rate_bps=$7, gst_inclusive=$8, active=$9, updated_at=now()
		WHERE id=$1
		RETURNING id, COALESCE(category_id::text, ''), name, slug, description, hsn_code, gst_rate_bps, gst_inclusive, active`,
		prod.ID, prod.CategoryID, prod.Name, prod.Slug, prod.Description, prod.HSNCode, int(prod.GSTRateBps), prod.GSTInclusive, prod.Active,
	).Scan(&out.ID, &out.CategoryID, &out.Name, &out.Slug, &out.Description, &out.HSNCode, &gst, &out.GSTInclusive, &out.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return out, application.ErrNotFound
	}
	out.GSTRateBps = domain.GSTRateBps(gst)
	return out, err
}

func (r CatalogRepo) UpsertProductBySlug(ctx context.Context, prod domain.Product) (domain.Product, error) {
	var out domain.Product
	var gst int
	err := execFromCtx(ctx, r.DB).QueryRowContext(ctx, `
		INSERT INTO ecom_products(category_id, name, slug, description, hsn_code, gst_rate_bps, gst_inclusive, active)
		VALUES (NULLIF($1,'')::uuid, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (slug) DO UPDATE
		SET category_id = COALESCE(EXCLUDED.category_id, ecom_products.category_id),
		    name = EXCLUDED.name,
		    description = EXCLUDED.description,
		    hsn_code = EXCLUDED.hsn_code,
		    gst_rate_bps = EXCLUDED.gst_rate_bps,
		    gst_inclusive = EXCLUDED.gst_inclusive,
		    active = EXCLUDED.active,
		    updated_at = now()
		RETURNING id, COALESCE(category_id::text, ''), name, slug, description, hsn_code, gst_rate_bps, gst_inclusive, active`,
		prod.CategoryID, prod.Name, prod.Slug, prod.Description, prod.HSNCode, int(prod.GSTRateBps), prod.GSTInclusive, prod.Active,
	).Scan(&out.ID, &out.CategoryID, &out.Name, &out.Slug, &out.Description, &out.HSNCode, &gst, &out.GSTInclusive, &out.Active)
	out.GSTRateBps = domain.GSTRateBps(gst)
	return out, err
}

func (r CatalogRepo) SaveSKU(ctx context.Context, sku domain.SKU) (domain.SKU, error) {
	q := execFromCtx(ctx, r.DB)
	var out domain.SKU
	if sku.ID == "" {
		err := q.QueryRowContext(ctx, `
			INSERT INTO ecom_skus(product_id, sku_code, title, price_minor, currency, active)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, product_id, sku_code, title, price_minor, currency, active`,
			sku.ProductID, sku.SKUCode, sku.Title, sku.PriceMinor, sku.Currency, sku.Active,
		).Scan(&out.ID, &out.ProductID, &out.SKUCode, &out.Title, &out.PriceMinor, &out.Currency, &out.Active)
		if err != nil {
			return out, err
		}
		_, err = q.ExecContext(ctx, `INSERT INTO ecom_inventory(sku_id, on_hand, reserved) VALUES ($1, 0, 0) ON CONFLICT DO NOTHING`, out.ID)
		return out, err
	}
	err := q.QueryRowContext(ctx, `
		UPDATE ecom_skus
		SET sku_code=$2, title=$3, price_minor=$4, currency=$5, active=$6, updated_at=now()
		WHERE id=$1
		RETURNING id, product_id, sku_code, title, price_minor, currency, active`,
		sku.ID, sku.SKUCode, sku.Title, sku.PriceMinor, sku.Currency, sku.Active,
	).Scan(&out.ID, &out.ProductID, &out.SKUCode, &out.Title, &out.PriceMinor, &out.Currency, &out.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return out, application.ErrNotFound
	}
	return out, err
}

func (r CatalogRepo) UpsertSKUByCode(ctx context.Context, sku domain.SKU) (domain.SKU, bool, error) {
	q := execFromCtx(ctx, r.DB)
	var out domain.SKU
	var inserted bool
	err := q.QueryRowContext(ctx, `
		INSERT INTO ecom_skus(product_id, sku_code, title, price_minor, currency, active)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (sku_code) DO UPDATE
		SET product_id = EXCLUDED.product_id,
		    title = EXCLUDED.title,
		    price_minor = EXCLUDED.price_minor,
		    currency = EXCLUDED.currency,
		    active = EXCLUDED.active,
		    updated_at = now()
		RETURNING id, product_id, sku_code, title, price_minor, currency, active, (xmax = 0)`,
		sku.ProductID, sku.SKUCode, sku.Title, sku.PriceMinor, sku.Currency, sku.Active,
	).Scan(&out.ID, &out.ProductID, &out.SKUCode, &out.Title, &out.PriceMinor, &out.Currency, &out.Active, &inserted)
	if err != nil {
		return out, false, err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO ecom_inventory(sku_id, on_hand, reserved) VALUES ($1, 0, 0) ON CONFLICT DO NOTHING`, out.ID)
	return out, inserted, err
}

func (r CatalogRepo) AddProductImage(ctx context.Context, img domain.ProductImage) (domain.ProductImage, error) {
	var out domain.ProductImage
	err := execFromCtx(ctx, r.DB).QueryRowContext(ctx, `
		INSERT INTO ecom_product_images(product_id, object_key, file_name, content_type, sort_order)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, product_id, object_key, file_name, content_type, sort_order`,
		img.ProductID, img.ObjectKey, img.FileName, img.ContentType, img.SortOrder,
	).Scan(&out.ID, &out.ProductID, &out.ObjectKey, &out.FileName, &out.ContentType, &out.SortOrder)
	return out, err
}

func (r CatalogRepo) DeleteProductImage(ctx context.Context, imageID string) (string, error) {
	var key string
	err := execFromCtx(ctx, r.DB).QueryRowContext(ctx, `DELETE FROM ecom_product_images WHERE id=$1 RETURNING object_key`, imageID).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return "", application.ErrNotFound
	}
	return key, err
}
