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

type OrderRepo struct {
	DB *sql.DB
}

func (r OrderRepo) Create(ctx context.Context, o *domain.Order) error {
	q := execFromCtx(ctx, r.DB)
	_, err := q.ExecContext(ctx, `
		INSERT INTO ecom_orders(
			id, order_number, user_id, member_id, party_id, status,
			subtotal_minor, tax_minor, total_minor, scheme_credit_minor, payable_minor,
			currency, payment_method, payment_status, payment_reference, upi_uri,
			shipping_name, shipping_phone, shipping_address, notes, idempotency_key,
			placed_at, paid_at, cancelled_at
		) VALUES (
			$1, $2, $3, NULLIF($4,'')::uuid, NULLIF($5,'')::uuid, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16,
			$17, $18, $19, $20, NULLIF($21,''),
			$22, $23, $24
		)`,
		o.ID, o.OrderNumber, o.UserID, o.MemberID, o.PartyID, string(o.Status),
		o.SubtotalMinor, o.TaxMinor, o.TotalMinor, o.SchemeCreditMinor, o.PayableMinor,
		o.Currency, string(o.PaymentMethod), string(o.PaymentStatus), o.PaymentReference, o.UPIURI,
		o.ShippingName, o.ShippingPhone, o.ShippingAddress, o.Notes, o.IdempotencyKey,
		o.PlacedAt, o.PaidAt, o.CancelledAt,
	)
	if err != nil {
		return err
	}
	for _, it := range o.Items {
		_, err := q.ExecContext(ctx, `
			INSERT INTO ecom_order_items(
				order_id, sku_id, sku_code, product_name, sku_title, hsn_code,
				quantity, unit_price_minor, gst_rate_bps, gst_inclusive, tax_minor, line_total_minor
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			o.ID, it.SKUID, it.SKUCode, it.ProductName, it.SKUTitle, it.HSNCode,
			it.Quantity, it.UnitPriceMinor, int(it.GSTRateBps), it.GSTInclusive, it.TaxMinor, it.LineTotalMinor,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r OrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	return r.getOne(ctx, `WHERE o.id = $1`, id)
}

func (r OrderRepo) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Order, error) {
	return r.getOne(ctx, `WHERE o.idempotency_key = $1`, key)
}

func (r OrderRepo) getOne(ctx context.Context, where string, arg any) (*domain.Order, error) {
	q := execFromCtx(ctx, r.DB)
	var o domain.Order
	var status, method, payStatus string
	err := q.QueryRowContext(ctx, `
		SELECT o.id, o.order_number, o.user_id, COALESCE(o.member_id::text,''), COALESCE(o.party_id::text,''),
		       o.status, o.subtotal_minor, o.tax_minor, o.total_minor, o.scheme_credit_minor, o.payable_minor,
		       o.currency, o.payment_method, o.payment_status, o.payment_reference, o.upi_uri,
		       o.shipping_name, o.shipping_phone, o.shipping_address, o.notes, COALESCE(o.idempotency_key,''),
		       o.placed_at, o.paid_at, o.cancelled_at
		FROM ecom_orders o `+where, arg,
	).Scan(
		&o.ID, &o.OrderNumber, &o.UserID, &o.MemberID, &o.PartyID,
		&status, &o.SubtotalMinor, &o.TaxMinor, &o.TotalMinor, &o.SchemeCreditMinor, &o.PayableMinor,
		&o.Currency, &method, &payStatus, &o.PaymentReference, &o.UPIURI,
		&o.ShippingName, &o.ShippingPhone, &o.ShippingAddress, &o.Notes, &o.IdempotencyKey,
		&o.PlacedAt, &o.PaidAt, &o.CancelledAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, application.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	o.Status = domain.OrderStatus(status)
	o.PaymentMethod = domain.PaymentMethod(method)
	o.PaymentStatus = domain.PaymentStatus(payStatus)

	rows, err := q.QueryContext(ctx, `
		SELECT id, sku_id, sku_code, product_name, sku_title, hsn_code,
		       quantity, unit_price_minor, gst_rate_bps, gst_inclusive, tax_minor, line_total_minor
		FROM ecom_order_items
		WHERE order_id = $1`, o.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var it domain.OrderItem
		var gst int
		if err := rows.Scan(
			&it.ID, &it.SKUID, &it.SKUCode, &it.ProductName, &it.SKUTitle, &it.HSNCode,
			&it.Quantity, &it.UnitPriceMinor, &gst, &it.GSTInclusive, &it.TaxMinor, &it.LineTotalMinor,
		); err != nil {
			return nil, err
		}
		it.GSTRateBps = domain.GSTRateBps(gst)
		o.Items = append(o.Items, it)
	}
	return &o, rows.Err()
}

func (r OrderRepo) Update(ctx context.Context, o *domain.Order) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		UPDATE ecom_orders
		SET status=$2, payment_status=$3, payment_reference=$4, paid_at=$5, cancelled_at=$6, updated_at=now()
		WHERE id=$1`,
		o.ID, string(o.Status), string(o.PaymentStatus), o.PaymentReference, o.PaidAt, o.CancelledAt,
	)
	return err
}

func (r OrderRepo) ListByUser(ctx context.Context, userID string) ([]domain.Order, error) {
	return r.listWhere(ctx, `WHERE o.user_id = $1`, userID)
}

func (r OrderRepo) ListAll(ctx context.Context, status string) ([]domain.Order, error) {
	if strings.TrimSpace(status) != "" {
		return r.listWhere(ctx, `WHERE o.status = $1`, strings.TrimSpace(status))
	}
	return r.listWhere(ctx, ``)
}

func (r OrderRepo) listWhere(ctx context.Context, where string, args ...any) ([]domain.Order, error) {
	rows, err := execFromCtx(ctx, r.DB).QueryContext(ctx, `
		SELECT o.id, o.order_number, o.user_id, COALESCE(o.member_id::text,''), COALESCE(o.party_id::text,''),
		       o.status, o.subtotal_minor, o.tax_minor, o.total_minor, o.scheme_credit_minor, o.payable_minor,
		       o.currency, o.payment_method, o.payment_status, o.payment_reference, o.upi_uri,
		       o.shipping_name, o.shipping_phone, o.shipping_address, o.notes,
		       o.placed_at, o.paid_at, o.cancelled_at
		FROM ecom_orders o `+where+` ORDER BY o.placed_at DESC LIMIT 200`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Order, 0)
	for rows.Next() {
		var o domain.Order
		var status, method, payStatus string
		if err := rows.Scan(
			&o.ID, &o.OrderNumber, &o.UserID, &o.MemberID, &o.PartyID,
			&status, &o.SubtotalMinor, &o.TaxMinor, &o.TotalMinor, &o.SchemeCreditMinor, &o.PayableMinor,
			&o.Currency, &method, &payStatus, &o.PaymentReference, &o.UPIURI,
			&o.ShippingName, &o.ShippingPhone, &o.ShippingAddress, &o.Notes,
			&o.PlacedAt, &o.PaidAt, &o.CancelledAt,
		); err != nil {
			return nil, err
		}
		o.Status = domain.OrderStatus(status)
		o.PaymentMethod = domain.PaymentMethod(method)
		o.PaymentStatus = domain.PaymentStatus(payStatus)
		out = append(out, o)
	}
	return out, rows.Err()
}

// SchemeCreditRepo queries matured/chosen enrollments and tracks redemptions.
type SchemeCreditRepo struct {
	DB *sql.DB
}

func (r SchemeCreditRepo) GetEligibleCredit(ctx context.Context, userID string) (application.EligibleCredit, string, error) {
	q := execFromCtx(ctx, r.DB)
	var memberID, partyID string
	_ = q.QueryRowContext(ctx, `
		SELECT m.id::text, COALESCE((SELECT p.id::text FROM parties p WHERE p.member_id = m.id AND p.party_type = 'customer' LIMIT 1), '')
		FROM members m
		WHERE m.user_id = $1 AND m.active = TRUE
		LIMIT 1`, userID,
	).Scan(&memberID, &partyID)

	if memberID == "" {
		return application.EligibleCredit{}, partyID, nil
	}

	rows, err := q.QueryContext(ctx, `
		SELECT e.id, s.name, e.status,
		       COALESCE((SELECT SUM(p.amount_minor) FROM payments p WHERE p.enrollment_id = e.id), 0) AS paid_minor,
		       COALESCE((SELECT SUM(sr.amount_minor) FROM ecom_scheme_redemptions sr WHERE sr.enrollment_id = e.id AND sr.status <> 'voided'), 0) AS redeemed_minor
		FROM enrollments e
		JOIN schemes s ON s.id = e.scheme_id
		WHERE e.member_id = $1 AND e.status IN ('matured', 'chosen')
		ORDER BY e.created_at ASC`, memberID)
	if err != nil {
		return application.EligibleCredit{}, partyID, err
	}
	defer rows.Close()

	res := application.EligibleCredit{MemberID: memberID}
	for rows.Next() {
		var enr application.CreditEnrollment
		if err := rows.Scan(&enr.EnrollmentID, &enr.SchemeName, &enr.Status, &enr.PaidMinor, &enr.RedeemedMinor); err != nil {
			return application.EligibleCredit{}, partyID, err
		}
		enr.AvailableMinor = enr.PaidMinor - enr.RedeemedMinor
		if enr.AvailableMinor < 0 {
			enr.AvailableMinor = 0
		}
		res.AvailableMinor += enr.AvailableMinor
		res.Enrollments = append(res.Enrollments, enr)
	}
	return res, partyID, rows.Err()
}

func (r SchemeCreditRepo) ReserveCredit(ctx context.Context, orderID, memberID string, allocations []application.CreditAllocation) error {
	q := execFromCtx(ctx, r.DB)
	for _, a := range allocations {
		_, err := q.ExecContext(ctx, `
			INSERT INTO ecom_scheme_redemptions(order_id, enrollment_id, member_id, amount_minor, status)
			VALUES ($1, $2, $3, $4, 'reserved')`,
			orderID, a.EnrollmentID, memberID, a.AmountMinor,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r SchemeCreditRepo) MarkApplied(ctx context.Context, orderID string) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		UPDATE ecom_scheme_redemptions SET status = 'applied', updated_at = now()
		WHERE order_id = $1 AND status = 'reserved'`, orderID)
	return err
}

func (r SchemeCreditRepo) VoidByOrder(ctx context.Context, orderID string) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		UPDATE ecom_scheme_redemptions SET status = 'voided', updated_at = now()
		WHERE order_id = $1 AND status <> 'voided'`, orderID)
	return err
}

type FirmUPIRepo struct {
	DB *sql.DB
}

func (r FirmUPIRepo) GetUPISettings(ctx context.Context) (application.UPISettings, error) {
	var s application.UPISettings
	var companyName string
	err := execFromCtx(ctx, r.DB).QueryRowContext(ctx, `
		SELECT COALESCE(upi_vpa, ''), COALESCE(upi_payee_name, ''), COALESCE(company_name, '')
		FROM firm_profile WHERE id = 1`,
	).Scan(&s.UPIVPA, &s.UPIPayeeName, &companyName)
	if s.UPIPayeeName == "" {
		s.UPIPayeeName = companyName
	}
	return s, err
}

func (r FirmUPIRepo) SaveUPISettings(ctx context.Context, s application.UPISettings, actorUserID string) error {
	_, err := execFromCtx(ctx, r.DB).ExecContext(ctx, `
		UPDATE firm_profile
		SET upi_vpa = $1, upi_payee_name = $2, updated_at = now(), updated_by = NULLIF($3,'')::uuid
		WHERE id = 1`,
		s.UPIVPA, s.UPIPayeeName, actorUserID,
	)
	return err
}

// LedgerSyncRepo posts paid e-commerce orders into financial_entries idempotently.
type LedgerSyncRepo struct {
	DB *sql.DB
}

func (r LedgerSyncRepo) RecordOrderReceipt(ctx context.Context, orderID, orderNumber, partyID, memberID string, amountMinor int64, currency, method, reference string) error {
	q := execFromCtx(ctx, r.DB)
	if partyID == "" && memberID != "" {
		_ = q.QueryRowContext(ctx, `
			SELECT id::text FROM parties WHERE member_id = $1 AND party_type = 'customer' LIMIT 1`, memberID,
		).Scan(&partyID)
	}
	if partyID == "" {
		_ = q.QueryRowContext(ctx, `
			SELECT p.id::text
			FROM ecom_orders o
			JOIN parties p ON p.user_id = o.user_id AND p.party_type = 'customer'
			WHERE o.id = $1
			LIMIT 1`, orderID,
		).Scan(&partyID)
	}
	if partyID == "" {
		// Ensure a default storefront customer party exists if user isn't linked to a party yet.
		err := q.QueryRowContext(ctx, `
			INSERT INTO parties(party_type, name, phone)
			VALUES ('customer', 'Storefront Customer', '')
			ON CONFLICT DO NOTHING
			RETURNING id::text`).Scan(&partyID)
		if err != nil || partyID == "" {
			_ = q.QueryRowContext(ctx, `SELECT id::text FROM parties WHERE party_type='customer' AND name='Storefront Customer' LIMIT 1`).Scan(&partyID)
		}
	}
	if partyID == "" {
		return nil
	}

	mappedMethod := method
	if mappedMethod == "upi_qr" {
		mappedMethod = "upi"
	}
	if mappedMethod == "scheme_credit" {
		return nil
	}
	idemKey := fmt.Sprintf("ecom-order-%s", orderID)
	desc := fmt.Sprintf("E-commerce order %s", orderNumber)
	_, err := q.ExecContext(ctx, `
		INSERT INTO financial_entries(direction, party_id, amount_minor, currency, payment_method, reference, description, idempotency_key)
		VALUES ('receipt', $1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (idempotency_key) DO NOTHING`,
		partyID, amountMinor, currency, mappedMethod, reference, desc, idemKey,
	)
	return err
}
