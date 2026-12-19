package application

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"schemeapp/backend/internal/security"
)

func camelJSON(raw []byte) []byte {
	var value any
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if decoder.Decode(&value) != nil {
		return raw
	}
	var convert func(any) any
	convert = func(v any) any {
		switch x := v.(type) {
		case map[string]any:
			out := make(map[string]any, len(x))
			for key, val := range x {
				out[camelKey(key)] = convert(val)
			}
			return out
		case []any:
			out := make([]any, len(x))
			for i, val := range x {
				out[i] = convert(val)
			}
			return out
		default:
			return v
		}
	}
	result, err := json.Marshal(convert(value))
	if err != nil {
		return raw
	}
	return result
}
func camelKey(value string) string {
	var out strings.Builder
	upper := false
	for _, r := range value {
		if r == '_' {
			upper = true
			continue
		}
		if upper {
			if r >= 'a' && r <= 'z' {
				r -= 32
			}
			upper = false
		}
		out.WriteRune(r)
	}
	return out.String()
}

type Service struct{ DB *sql.DB }

type FirmProfileInput struct {
	CompanyName string `json:"companyName"`
	Address     string `json:"address"`
	City        string `json:"city"`
	District    string `json:"district"`
	State       string `json:"state"`
	StateCode   string `json:"stateCode"`
	PinCode     string `json:"pinCode"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	GSTIN       string `json:"gstin"`
	CIN         string `json:"cin"`
	PAN         string `json:"pan"`
}

func (s *Service) FirmProfile(ctx context.Context) (json.RawMessage, error) {
	var raw []byte
	err := s.DB.QueryRowContext(ctx, `SELECT to_jsonb(f) FROM firm_profile f WHERE id=1`).Scan(&raw)
	return camelJSON(raw), err
}

func (s *Service) SaveFirmProfile(ctx context.Context, actor Actor, input json.RawMessage) (json.RawMessage, error) {
	var v FirmProfileInput
	if err := json.Unmarshal(input, &v); err != nil {
		return nil, invalid("invalid firm profile")
	}
	v.CompanyName = strings.TrimSpace(v.CompanyName)
	if v.CompanyName == "" {
		return nil, invalid("company name is required")
	}
	v.GSTIN, v.CIN, v.PAN = strings.ToUpper(strings.TrimSpace(v.GSTIN)), strings.ToUpper(strings.TrimSpace(v.CIN)), strings.ToUpper(strings.TrimSpace(v.PAN))
	if v.GSTIN != "" && !regexp.MustCompile(`^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$`).MatchString(v.GSTIN) {
		return nil, invalid("GSTIN format is invalid")
	}
	if v.CIN != "" && !regexp.MustCompile(`^[LU][0-9]{5}[A-Z]{2}[0-9]{4}[A-Z]{3}[0-9]{6}$`).MatchString(v.CIN) {
		return nil, invalid("CIN format is invalid")
	}
	if v.PAN != "" && !regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]$`).MatchString(v.PAN) {
		return nil, invalid("PAN format is invalid")
	}
	if v.StateCode != "" && !regexp.MustCompile(`^[0-9]{2}$`).MatchString(v.StateCode) {
		return nil, invalid("state code must be two digits")
	}
	if v.PinCode != "" && !regexp.MustCompile(`^[0-9]{6}$`).MatchString(v.PinCode) {
		return nil, invalid("PIN code must be six digits")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var before, after []byte
	if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(f) FROM firm_profile f WHERE id=1 FOR UPDATE`).Scan(&before); err != nil {
		return nil, err
	}
	if err = tx.QueryRowContext(ctx, `UPDATE firm_profile SET company_name=$1,address=$2,city=$3,district=$4,state=$5,state_code=$6,pin_code=$7,phone=$8,email=$9,gstin=NULLIF($10,''),cin=NULLIF($11,''),pan=NULLIF($12,''),updated_at=now(),updated_by=NULLIF($13,'')::uuid WHERE id=1 RETURNING to_jsonb(firm_profile)`, v.CompanyName, strings.TrimSpace(v.Address), strings.TrimSpace(v.City), strings.TrimSpace(v.District), strings.TrimSpace(v.State), strings.TrimSpace(v.StateCode), strings.TrimSpace(v.PinCode), strings.TrimSpace(v.Phone), strings.TrimSpace(v.Email), v.GSTIN, v.CIN, v.PAN, actor.UserID).Scan(&after); err != nil {
		return nil, err
	}
	if err = writeAudit(ctx, tx, actor, "updated", "firm_profile", "1", before, after); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "firm.profile_updated.v1", "firm_profile", "1", after); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(after), nil
}

type InputError string

func (e InputError) Error() string { return string(e) }
func invalid(message string) error { return InputError(message) }
func validCurrency(value string) bool {
	if len(value) != 3 {
		return false
	}
	for _, r := range value {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func validPortalEmail(value string) bool {
	address, err := mail.ParseAddress(strings.TrimSpace(value))
	return err == nil && address.Address == strings.TrimSpace(value) && strings.Contains(address.Address, "@")
}

func ensurePortalEmailAvailable(ctx context.Context, tx *sql.Tx, accountType, profileID, email string) error {
	if !validPortalEmail(email) {
		return invalid("a valid email address is required for promoter and member sign-in")
	}
	var taken bool
	const query = `SELECT EXISTS (
		SELECT 1 FROM promoters p JOIN app_users u ON u.id=p.user_id
		WHERE lower(btrim(p.email))=lower(btrim($1)) AND u.is_active
			AND ($3<>'promoter' OR p.id IS DISTINCT FROM NULLIF($2,'')::uuid)
		UNION ALL
		SELECT 1 FROM members m JOIN app_users u ON u.id=m.user_id
		WHERE lower(btrim(m.email))=lower(btrim($1)) AND u.is_active
			AND ($3<>'member' OR m.id IS DISTINCT FROM NULLIF($2,'')::uuid)
		UNION ALL
		SELECT 1 FROM app_users u WHERE u.account_type='company' AND u.is_active AND lower(u.username)=lower(btrim($1))
	)`
	if err := tx.QueryRowContext(ctx, query, email, profileID, accountType).Scan(&taken); err != nil {
		return err
	}
	if taken {
		return invalid("email is already assigned to another active promoter or member account")
	}
	return nil
}

func (s *Service) Login(ctx context.Context, username string) (string, string, string, error) {
	var id, hash, accountType string
	identifier := strings.TrimSpace(username)
	err := s.DB.QueryRowContext(ctx, `WITH matches AS (
		SELECT DISTINCT u.id,u.password_hash,u.account_type
		FROM app_users u
		LEFT JOIN promoters p ON u.account_type='promoter' AND p.user_id=u.id
		LEFT JOIN members m ON u.account_type='member' AND m.user_id=u.id
		WHERE u.is_active AND NULLIF(btrim($1),'') IS NOT NULL AND (
			(u.account_type='company' AND lower(u.username)=lower(btrim($1))) OR
			(u.account_type='promoter' AND lower(btrim(COALESCE(p.email,'')))=lower(btrim($1))) OR
			(u.account_type='member' AND (lower(btrim(COALESCE(m.email,'')))=lower(btrim($1)) OR lower(u.username)=lower(btrim($1))))
		)
	)
	SELECT id::text,password_hash,account_type FROM matches WHERE (SELECT count(*) FROM matches)=1`, identifier).Scan(&id, &hash, &accountType)
	return id, hash, accountType, err
}

func (s *Service) RegisterCustomer(ctx context.Context, name, phone, email, username, passwordHash string) (string, error) {
	name = strings.TrimSpace(name)
	phone = strings.TrimSpace(phone)
	email = strings.TrimSpace(email)
	username = strings.TrimSpace(username)
	if name == "" || phone == "" || username == "" {
		return "", invalid("name, phone, and username are required")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var userID string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO app_users(username, password_hash, account_type, company_role_id)
		SELECT $1, $2, 'member', id FROM company_roles WHERE role_key = 'member'
		RETURNING id::text`, username, passwordHash,
	).Scan(&userID)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return "", invalid("username already exists")
		}
		return "", err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO parties(party_type, user_id, name, phone, email)
		VALUES ('customer', $1::uuid, $2, $3, $4)`,
		userID, name, phone, email,
	)
	if err != nil {
		return "", err
	}
	return userID, tx.Commit()
}

func (s *Service) List(ctx context.Context, kind string, limit, offset int) ([]json.RawMessage, error) {
	if limit < 1 || limit > 200 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	queries := map[string]string{
		"promoters": `SELECT to_jsonb(p) || jsonb_build_object('username',u.username) FROM promoters p LEFT JOIN app_users u ON u.id=p.user_id ORDER BY p.name LIMIT $1 OFFSET $2`,
		"members":   `SELECT to_jsonb(m) || jsonb_build_object('username',u.username) FROM members m LEFT JOIN app_users u ON u.id=m.user_id ORDER BY m.member_number LIMIT $1 OFFSET $2`,
		"schemes":   `SELECT to_jsonb(s) FROM schemes s ORDER BY name LIMIT $1 OFFSET $2`,
	}
	query, ok := queries[kind]
	if !ok {
		return nil, invalid("unknown resource")
	}
	rows, err := s.DB.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) ListParties(ctx context.Context, partyType string) ([]json.RawMessage, error) {
	if partyType != "" && partyType != "customer" && partyType != "supplier" {
		return nil, invalid("type must be customer or supplier")
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT to_jsonb(p) FROM parties p WHERE ($1='' OR p.party_type=$1) ORDER BY p.name LIMIT 500`, partyType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) SaveParty(ctx context.Context, actor Actor, id string, input json.RawMessage) (json.RawMessage, error) {
	var v Party
	if err := json.Unmarshal(input, &v); err != nil {
		return nil, invalid("invalid party data")
	}
	if v.PartyType != "customer" && v.PartyType != "supplier" {
		return nil, invalid("partyType must be customer or supplier")
	}
	if strings.TrimSpace(v.Name) == "" {
		return nil, invalid("name is required")
	}
	if v.MemberID != "" && v.PartyType != "customer" {
		return nil, invalid("only a customer can be linked to a member")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var before, after []byte
	if id != "" {
		if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(p) FROM parties p WHERE id=$1 FOR UPDATE`, id).Scan(&before); err != nil {
			return nil, err
		}
		var snapshot map[string]any
		if err = json.Unmarshal(before, &snapshot); err != nil {
			return nil, err
		}
		existingType, _ := snapshot["party_type"].(string)
		if existingType != v.PartyType {
			return nil, invalid("party type cannot be changed after creation")
		}
	}
	if id == "" {
		err = tx.QueryRowContext(ctx, `INSERT INTO parties(party_type,member_id,name,phone,email,address,active) VALUES($1,NULLIF($2,'')::uuid,$3,$4,NULLIF($5,''),$6,TRUE) RETURNING to_jsonb(parties)`, v.PartyType, v.MemberID, v.Name, v.Phone, v.Email, v.Address).Scan(&after)
	} else {
		err = tx.QueryRowContext(ctx, `UPDATE parties SET member_id=NULLIF($2,'')::uuid,name=$3,phone=$4,email=NULLIF($5,''),address=$6,active=$7,updated_at=now() WHERE id=$1 RETURNING to_jsonb(parties)`, id, v.MemberID, v.Name, v.Phone, v.Email, v.Address, v.Active).Scan(&after)
	}
	if err != nil {
		return nil, err
	}
	var snapshot map[string]any
	if err = json.Unmarshal(after, &snapshot); err != nil {
		return nil, err
	}
	entityID, _ := snapshot["id"].(string)
	action := "created"
	if id != "" {
		action = "updated"
	}
	if err = writeAudit(ctx, tx, actor, action, "parties", entityID, before, after); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "ledger.party_saved.v1", "parties", entityID, after); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(after), nil
}

func (s *Service) DeactivateParty(ctx context.Context, actor Actor, id string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var before, after []byte
	if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(p) FROM parties p WHERE id=$1 FOR UPDATE`, id).Scan(&before); err != nil {
		return err
	}
	if err = tx.QueryRowContext(ctx, `UPDATE parties SET active=FALSE,updated_at=now() WHERE id=$1 RETURNING to_jsonb(parties)`, id).Scan(&after); err != nil {
		return err
	}
	if err = writeAudit(ctx, tx, actor, "deactivated", "parties", id, before, after); err != nil {
		return err
	}
	if err = writeEvent(ctx, tx, "ledger.party_deactivated.v1", "parties", id, after); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) ListFinancialEntries(ctx context.Context, direction string) ([]json.RawMessage, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT to_jsonb(r) FROM (SELECT f.*,p.name AS party_name,p.party_type FROM financial_entries f JOIN parties p ON p.id=f.party_id WHERE f.direction=$1 ORDER BY f.occurred_at DESC LIMIT 200) r`, direction)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) RecordFinancialEntry(ctx context.Context, actor Actor, direction string, v FinancialEntryInput) (json.RawMessage, error) {
	if direction != "receipt" && direction != "payment" {
		return nil, invalid("unknown financial entry direction")
	}
	if v.PartyID == "" || v.AmountMinor <= 0 || strings.TrimSpace(v.IdempotencyKey) == "" || len(v.IdempotencyKey) > 128 {
		return nil, invalid("partyId, idempotencyKey, and positive amountMinor are required")
	}
	if v.Currency == "" {
		v.Currency = "INR"
	}
	if !validCurrency(v.Currency) {
		return nil, invalid("currency must be a three-letter uppercase code")
	}
	if v.PaymentMethod == "" {
		v.PaymentMethod = "cash"
	}
	if v.PaymentMethod != "cash" && v.PaymentMethod != "upi" && v.PaymentMethod != "bank_transfer" && v.PaymentMethod != "card" && v.PaymentMethod != "cheque" && v.PaymentMethod != "other" {
		return nil, invalid("paymentMethod must be cash, upi, bank_transfer, card, cheque, or other")
	}
	var occurred any
	if v.OccurredAt != "" {
		parsed, err := time.Parse(time.RFC3339, v.OccurredAt)
		if err != nil {
			return nil, invalid("occurredAt must use RFC3339 format")
		}
		occurred = parsed
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var result []byte
	err = tx.QueryRowContext(ctx, `INSERT INTO financial_entries(direction,party_id,amount_minor,currency,payment_method,occurred_at,reference,description,idempotency_key,recorded_by) SELECT $1,p.id,$3,$4,$5,COALESCE($6::timestamptz,now()),$7,$8,$9,NULLIF($10,'')::uuid FROM parties p WHERE p.id=$2 AND p.active AND p.party_type=CASE WHEN $1='receipt' THEN 'customer' ELSE 'supplier' END ON CONFLICT(idempotency_key) DO NOTHING RETURNING to_jsonb(financial_entries)`, direction, v.PartyID, v.AmountMinor, v.Currency, v.PaymentMethod, occurred, v.Reference, v.Description, v.IdempotencyKey, actor.UserID).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		var existing []byte
		var oldDirection, oldParty, oldCurrency, oldMethod, oldReference, oldDescription string
		var amount int64
		lookupErr := s.DB.QueryRowContext(ctx, `SELECT to_jsonb(f),f.direction,f.party_id::text,f.amount_minor,f.currency,f.payment_method,f.reference,f.description FROM financial_entries f WHERE f.idempotency_key=$1`, v.IdempotencyKey).Scan(&existing, &oldDirection, &oldParty, &amount, &oldCurrency, &oldMethod, &oldReference, &oldDescription)
		if lookupErr == nil {
			if oldDirection == direction && oldParty == v.PartyID && amount == v.AmountMinor && oldCurrency == v.Currency && oldMethod == v.PaymentMethod && oldReference == v.Reference && oldDescription == v.Description {
				return camelJSON(existing), nil
			}
			return nil, invalid("idempotencyKey was already used for a different entry")
		}
		return nil, invalid("an active party of the correct type is required")
	}
	if err != nil {
		return nil, err
	}
	var snapshot map[string]any
	if err = json.Unmarshal(result, &snapshot); err != nil {
		return nil, err
	}
	id, _ := snapshot["id"].(string)
	action := "customer_receipt_recorded"
	eventType := "ledger.customer_receipt_recorded.v1"
	if direction == "payment" {
		action = "supplier_payment_recorded"
		eventType = "ledger.supplier_payment_recorded.v1"
	}
	if err = writeAudit(ctx, tx, actor, action, "financial_entries", id, nil, result); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, eventType, "financial_entries", id, result); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(result), nil
}

func (s *Service) FinancialReport(ctx context.Context, kind, from, to, partyID string) ([]json.RawMessage, error) {
	var query string
	switch kind {
	case "cashbook":
		query = `SELECT to_jsonb(r) FROM (SELECT occurred_at::date AS date,sum(amount_minor) FILTER(WHERE direction='receipt') AS receipts_minor,sum(amount_minor) FILTER(WHERE direction='payment') AS payments_minor,currency FROM financial_entries WHERE occurred_at >= $1::date AND occurred_at < ($2::date+interval '1 day') GROUP BY occurred_at::date,currency ORDER BY date) r`
	case "customer-receipts":
		query = `SELECT to_jsonb(r) FROM (SELECT f.id,f.entry_number,f.occurred_at,f.amount_minor,f.currency,f.payment_method,f.reference,f.description,p.id AS party_id,p.name AS party_name FROM financial_entries f JOIN parties p ON p.id=f.party_id WHERE f.direction='receipt' AND f.occurred_at >= $1::date AND f.occurred_at < ($2::date+interval '1 day') ORDER BY f.occurred_at DESC) r`
	case "supplier-payments":
		query = `SELECT to_jsonb(r) FROM (SELECT f.id,f.entry_number,f.occurred_at,f.amount_minor,f.currency,f.payment_method,f.reference,f.description,p.id AS party_id,p.name AS party_name FROM financial_entries f JOIN parties p ON p.id=f.party_id WHERE f.direction='payment' AND f.occurred_at >= $1::date AND f.occurred_at < ($2::date+interval '1 day') ORDER BY f.occurred_at DESC) r`
	case "party-ledger":
		if partyID == "" {
			return nil, invalid("partyId is required for the party ledger")
		}
		query = `SELECT to_jsonb(r) FROM (SELECT f.id,f.entry_number,f.direction,f.occurred_at,f.amount_minor,f.currency,f.payment_method,f.reference,f.description,p.name AS party_name,p.party_type FROM financial_entries f JOIN parties p ON p.id=f.party_id WHERE f.party_id=$3 AND f.occurred_at >= $1::date AND f.occurred_at < ($2::date+interval '1 day') ORDER BY f.occurred_at DESC) r`
	default:
		return nil, invalid("unknown financial report")
	}
	args := []any{from, to}
	if kind == "party-ledger" {
		args = append(args, partyID)
	}
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) FinancialReceipt(ctx context.Context, id string) (json.RawMessage, error) {
	var raw []byte
	err := s.DB.QueryRowContext(ctx, `SELECT to_jsonb(r) FROM (SELECT f.id,f.entry_number::text AS entry_number,f.direction,f.occurred_at,f.amount_minor,f.currency,f.payment_method,f.reference,f.description,p.name AS party_name,p.party_type,p.phone AS party_phone FROM financial_entries f JOIN parties p ON p.id=f.party_id WHERE f.id=$1) r`, id).Scan(&raw)
	if err != nil {
		return nil, err
	}
	return camelJSON(raw), nil
}

// SaveMaster performs the master-data mutation and its audit record atomically.
// These are complete representations (PUT semantics), so omitted fields take defaults.
func (s *Service) SaveMaster(ctx context.Context, actor Actor, kind, id string, input json.RawMessage) (json.RawMessage, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var before []byte
	var table, eventType string
	var after []byte
	credentialsUpdated := false
	switch kind {
	case "promoters":
		var v Promoter
		if err = json.Unmarshal(input, &v); err != nil {
			return nil, invalid("invalid promoter data")
		}
		if strings.TrimSpace(v.Name) == "" || strings.TrimSpace(v.Phone) == "" {
			return nil, invalid("name and phone are required")
		}
		v.Email = strings.TrimSpace(v.Email)
		if err = ensurePortalEmailAvailable(ctx, tx, "promoter", id, v.Email); err != nil {
			return nil, err
		}
		var linkedUserID string
		if id != "" {
			if err = tx.QueryRowContext(ctx, `SELECT COALESCE(user_id::text,'') FROM promoters WHERE id=$1 FOR UPDATE`, id).Scan(&linkedUserID); err != nil {
				return nil, err
			}
		}
		if v.Username != "" || v.Password != "" {
			if v.UserID != "" {
				return nil, invalid("select an existing promoter login or create a new login, not both")
			}
			credentialsUpdated = v.Password != ""
			linkedUserID, err = savePortalCredentials(ctx, tx, "promoter", linkedUserID, v.Username, v.Password)
			if err != nil {
				return nil, err
			}
		} else if v.UserID != "" {
			var accountType string
			if err = tx.QueryRowContext(ctx, `SELECT account_type FROM app_users WHERE id=$1`, v.UserID).Scan(&accountType); err != nil {
				return nil, err
			}
			if accountType != "promoter" {
				return nil, invalid("linked account must have promoter role")
			}
			var linkedElsewhere bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM promoters WHERE user_id=$1 AND id IS DISTINCT FROM NULLIF($2,'')::uuid)`, v.UserID, id).Scan(&linkedElsewhere); err != nil {
				return nil, err
			}
			if linkedElsewhere {
				return nil, invalid("promoter login is already linked to another promoter")
			}
			linkedUserID = v.UserID
		}
		if id == "" && linkedUserID == "" {
			return nil, invalid("link an existing promoter login or create one with a username and password")
		}
		table, eventType = "promoters", "master.promoter_saved.v1"
		if id == "" {
			err = tx.QueryRowContext(ctx, `INSERT INTO promoters(user_id,name,phone,email,address,active) VALUES(NULLIF($1,'')::uuid,$2,$3,NULLIF($4,''),$5,TRUE) RETURNING to_jsonb(promoters)`, linkedUserID, v.Name, v.Phone, v.Email, v.Address).Scan(&after)
		} else {
			if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(p) FROM promoters p WHERE id=$1 FOR UPDATE`, id).Scan(&before); err == nil {
				err = tx.QueryRowContext(ctx, `UPDATE promoters SET user_id=NULLIF($2,'')::uuid,name=$3,phone=$4,email=NULLIF($5,''),address=$6,active=$7,updated_at=now() WHERE id=$1 RETURNING to_jsonb(promoters)`, id, linkedUserID, v.Name, v.Phone, v.Email, v.Address, v.Active).Scan(&after)
			}
		}
	case "members":
		var v Member
		if err = json.Unmarshal(input, &v); err != nil {
			return nil, invalid("invalid member data")
		}
		if strings.TrimSpace(v.Name) == "" || strings.TrimSpace(v.Phone) == "" || v.PromoterID == "" {
			return nil, invalid("promoterId, name, and phone are required")
		}
		v.Email = strings.TrimSpace(v.Email)
		if err = ensurePortalEmailAvailable(ctx, tx, "member", id, v.Email); err != nil {
			return nil, err
		}
		var linkedUserID string
		if id != "" {
			if err = tx.QueryRowContext(ctx, `SELECT COALESCE(user_id::text,'') FROM members WHERE id=$1 FOR UPDATE`, id).Scan(&linkedUserID); err != nil {
				return nil, err
			}
		}
		if v.Username != "" || v.Password != "" {
			if v.UserID != "" {
				return nil, invalid("select an existing customer login or create a new login, not both")
			}
			credentialsUpdated = v.Password != ""
			linkedUserID, err = savePortalCredentials(ctx, tx, "member", linkedUserID, v.Username, v.Password)
			if err != nil {
				return nil, err
			}
		} else if v.UserID != "" {
			var accountType string
			if err = tx.QueryRowContext(ctx, `SELECT account_type FROM app_users WHERE id=$1`, v.UserID).Scan(&accountType); err != nil {
				return nil, err
			}
			if accountType != "member" {
				return nil, invalid("linked account must have member role")
			}
			var linkedElsewhere bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM members WHERE user_id=$1 AND id IS DISTINCT FROM NULLIF($2,'')::uuid)`, v.UserID, id).Scan(&linkedElsewhere); err != nil {
				return nil, err
			}
			if linkedElsewhere {
				return nil, invalid("customer login is already linked to another member")
			}
			linkedUserID = v.UserID
		}
		if v.KYCLast4 != "" && (len(v.KYCLast4) != 4 || strings.Trim(v.KYCLast4, "0123456789") != "") {
			return nil, invalid("kycLast4 must be four digits")
		}
		if v.KYCType != "" && v.KYCType != "aadhaar" && v.KYCType != "pan" && v.KYCType != "voter_id" {
			return nil, invalid("kycType must be aadhaar, pan, or voter_id")
		}
		table, eventType = "members", "master.member_saved.v1"
		if id == "" {
			err = tx.QueryRowContext(ctx, `INSERT INTO members(user_id,promoter_id,name,phone,email,address,kyc_type,kyc_last4,kyc_verified_at,active) VALUES(NULLIF($1,'')::uuid,$2,$3,$4,NULLIF($5,''),$6,NULLIF($7,''),NULLIF($8,''),$9,TRUE) RETURNING to_jsonb(members)`, linkedUserID, v.PromoterID, v.Name, v.Phone, v.Email, v.Address, v.KYCType, v.KYCLast4, v.KYCVerifiedAt).Scan(&after)
		} else {
			if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(m) FROM members m WHERE id=$1 FOR UPDATE`, id).Scan(&before); err == nil {
				err = tx.QueryRowContext(ctx, `UPDATE members SET user_id=NULLIF($2,'')::uuid,promoter_id=$3,name=$4,phone=$5,email=NULLIF($6,''),address=$7,kyc_type=NULLIF($8,''),kyc_last4=NULLIF($9,''),kyc_verified_at=$10,active=$11,updated_at=now() WHERE id=$1 RETURNING to_jsonb(members)`, id, linkedUserID, v.PromoterID, v.Name, v.Phone, v.Email, v.Address, v.KYCType, v.KYCLast4, v.KYCVerifiedAt, v.Active).Scan(&after)
			}
		}
	case "schemes":
		var v Scheme
		if err = json.Unmarshal(input, &v); err != nil {
			return nil, invalid("invalid scheme data")
		}
		if strings.TrimSpace(v.Name) == "" || v.ContributionMinor <= 0 || v.DurationMonths <= 0 {
			return nil, invalid("name, positive contributionMinor, and positive durationMonths are required")
		}
		if v.Currency == "" {
			v.Currency = "INR"
		}
		if !validCurrency(v.Currency) {
			return nil, invalid("currency must be a three-letter uppercase code")
		}
		table, eventType = "schemes", "master.scheme_saved.v1"
		if id == "" {
			err = tx.QueryRowContext(ctx, `INSERT INTO schemes(name,description,contribution_minor,duration_months,currency,active) VALUES($1,$2,$3,$4,$5,TRUE) RETURNING to_jsonb(schemes)`, v.Name, v.Description, v.ContributionMinor, v.DurationMonths, v.Currency).Scan(&after)
		} else {
			if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(s) FROM schemes s WHERE id=$1 FOR UPDATE`, id).Scan(&before); err == nil {
				err = tx.QueryRowContext(ctx, `UPDATE schemes SET name=$2,description=$3,contribution_minor=$4,duration_months=$5,currency=$6,active=$7,updated_at=now() WHERE id=$1 RETURNING to_jsonb(schemes)`, id, v.Name, v.Description, v.ContributionMinor, v.DurationMonths, v.Currency, v.Active).Scan(&after)
			}
		}
	default:
		return nil, invalid("unknown resource")
	}
	if err != nil {
		return nil, err
	}
	if kind == "promoters" || kind == "members" {
		after, err = attachPortalUsername(ctx, tx, after)
		if err != nil {
			return nil, err
		}
		if len(before) > 0 {
			before, err = attachPortalUsername(ctx, tx, before)
			if err != nil {
				return nil, err
			}
		}
		if credentialsUpdated {
			var snapshot map[string]any
			if err = json.Unmarshal(after, &snapshot); err != nil {
				return nil, err
			}
			snapshot["credentials_updated"] = true
			after, err = json.Marshal(snapshot)
			if err != nil {
				return nil, err
			}
		}
	}
	var obj map[string]any
	if err = json.Unmarshal(after, &obj); err != nil {
		return nil, err
	}
	entityID, _ := obj["id"].(string)
	if err = writeAudit(ctx, tx, actor, func() string {
		if id == "" {
			return "created"
		}
		return "updated"
	}(), table, entityID, before, after); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, eventType, table, entityID, after); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(after), nil
}

func attachPortalUsername(ctx context.Context, tx *sql.Tx, snapshot []byte) ([]byte, error) {
	var value map[string]any
	if err := json.Unmarshal(snapshot, &value); err != nil {
		return nil, err
	}
	userID, _ := value["user_id"].(string)
	if userID != "" {
		var username string
		if err := tx.QueryRowContext(ctx, `SELECT username FROM app_users WHERE id=$1`, userID).Scan(&username); err != nil {
			return nil, err
		}
		value["username"] = username
	} else {
		value["username"] = nil
	}
	return json.Marshal(value)
}

// savePortalCredentials provisions a promoter/member login in the same transaction
// as its profile update. Passwords and hashes never enter audit/event payloads.
func savePortalCredentials(ctx context.Context, tx *sql.Tx, accountType, linkedID, username, password string) (string, error) {
	username = strings.TrimSpace(username)
	if username == "" || len(username) < 3 || len(username) > 80 {
		return "", invalid("username must be between 3 and 80 characters")
	}
	if linkedID == "" && password == "" {
		return "", invalid("an initial password is required when creating a login")
	}
	if password != "" && len(password) < 12 {
		return "", invalid("password must be at least 12 characters")
	}
	var taken bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM app_users WHERE username=$1 AND id IS DISTINCT FROM NULLIF($2,'')::uuid)`, username, linkedID).Scan(&taken); err != nil {
		return "", err
	}
	if taken {
		return "", invalid("username is already in use")
	}
	var hash string
	var err error
	if password != "" {
		hash, err = security.HashPassword(password)
		if err != nil {
			return "", err
		}
	}
	if linkedID == "" {
		err = tx.QueryRowContext(ctx, `INSERT INTO app_users(username,password_hash,account_type,company_role_id) SELECT $1,$2,$3,id FROM company_roles WHERE role_key=$3 RETURNING id::text`, username, hash, accountType).Scan(&linkedID)
		return linkedID, err
	}
	if password != "" {
		_, err = tx.ExecContext(ctx, `UPDATE app_users SET username=$2,password_hash=$3,is_active=TRUE,updated_at=now() WHERE id=$1 AND account_type=$4`, linkedID, username, hash, accountType)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE app_users SET username=$2,is_active=TRUE,updated_at=now() WHERE id=$1 AND account_type=$3`, linkedID, username, accountType)
	}
	return linkedID, err
}

func (s *Service) DeactivateMaster(ctx context.Context, actor Actor, kind, id string) error {
	tables := map[string]string{"promoters": "promoters", "members": "members", "schemes": "schemes"}
	table, ok := tables[kind]
	if !ok {
		return invalid("unknown resource")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var before, after []byte
	if err = tx.QueryRowContext(ctx, "SELECT to_jsonb(x) FROM "+table+" x WHERE id=$1 FOR UPDATE", id).Scan(&before); err != nil {
		return err
	}
	if err = tx.QueryRowContext(ctx, "UPDATE "+table+" SET active=FALSE,updated_at=now() WHERE id=$1 RETURNING to_jsonb("+table+")", id).Scan(&after); err != nil {
		return err
	}
	var obj map[string]any
	if err = json.Unmarshal(after, &obj); err != nil {
		return err
	}
	entityID, _ := obj["id"].(string)
	if err = writeAudit(ctx, tx, actor, "deactivated", table, entityID, before, after); err != nil {
		return err
	}
	if err = writeEvent(ctx, tx, "master."+strings.TrimSuffix(table, "s")+"_deactivated.v1", table, entityID, after); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) RecordPayment(ctx context.Context, actor Actor, v PaymentInput) (json.RawMessage, error) {
	if v.AmountMinor <= 0 || v.MemberID == "" || v.EnrollmentID == "" || strings.TrimSpace(v.IdempotencyKey) == "" || len(v.IdempotencyKey) > 128 {
		return nil, invalid("idempotencyKey, memberId, enrollmentId, and positive amountMinor are required")
	}
	if v.Currency == "" {
		v.Currency = "INR"
	}
	if v.PaymentMethod == "" {
		v.PaymentMethod = "cash"
	}
	if v.PaymentMethod != "cash" && v.PaymentMethod != "upi" && v.PaymentMethod != "bank_transfer" && v.PaymentMethod != "card" && v.PaymentMethod != "other" {
		return nil, invalid("paymentMethod must be cash, upi, bank_transfer, card, or other")
	}
	if !validCurrency(v.Currency) {
		return nil, invalid("currency must be a three-letter uppercase code")
	}
	var paidAt any
	if strings.TrimSpace(v.PaidAt) != "" {
		parsed, parseErr := time.Parse(time.RFC3339, v.PaidAt)
		if parseErr != nil {
			return nil, invalid("paidAt must be an ISO 8601 timestamp")
		}
		paidAt = parsed
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var result []byte
	err = tx.QueryRowContext(ctx, `INSERT INTO payments(member_id,enrollment_id,amount_minor,currency,payment_method,reference,idempotency_key,received_by,paid_at) SELECT $1,$2,$3,$4,$5,$6,$7,NULLIF($8,'')::uuid,COALESCE($9::timestamptz,now()) WHERE EXISTS (SELECT 1 FROM enrollments WHERE id=$2 AND member_id=$1 AND status='active' AND ends_on>=CURRENT_DATE) AND EXISTS (SELECT 1 FROM members WHERE id=$1 AND active) AND ($10='company' OR EXISTS (SELECT 1 FROM members m JOIN promoters p ON p.id=m.promoter_id WHERE m.id=$1 AND p.user_id=NULLIF($8,'')::uuid AND p.active)) ON CONFLICT (idempotency_key) DO NOTHING RETURNING to_jsonb(payments)`, v.MemberID, v.EnrollmentID, v.AmountMinor, v.Currency, v.PaymentMethod, v.Reference, v.IdempotencyKey, actor.UserID, paidAt, actor.AccountType).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		var existing []byte
		var memberID, enrollmentID, currency, method, reference string
		var amount int64
		lookupErr := s.DB.QueryRowContext(ctx, `SELECT to_jsonb(p),p.member_id::text,p.enrollment_id::text,p.amount_minor,p.currency,p.payment_method,p.reference FROM payments p WHERE p.idempotency_key=$1 AND ($2='company' OR EXISTS (SELECT 1 FROM members m JOIN promoters pr ON pr.id=m.promoter_id WHERE m.id=p.member_id AND ((p.received_by=$3::uuid) OR (pr.user_id=$3::uuid AND pr.active))))`, v.IdempotencyKey, actor.AccountType, actor.UserID).Scan(&existing, &memberID, &enrollmentID, &amount, &currency, &method, &reference)
		if lookupErr == nil {
			if memberID == v.MemberID && enrollmentID == v.EnrollmentID && amount == v.AmountMinor && currency == v.Currency && method == v.PaymentMethod && reference == v.Reference {
				return camelJSON(existing), nil
			}
			return nil, invalid("idempotencyKey was already used for a different payment")
		}
		return nil, invalid("active enrollment not found for member or account")
	}
	if err != nil {
		return nil, err
	}
	var obj map[string]any
	if err = json.Unmarshal(result, &obj); err != nil {
		return nil, err
	}
	id, _ := obj["id"].(string)
	if err = writeAudit(ctx, tx, actor, "payment_recorded", "payments", id, nil, result); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "scheme.payment_recorded.v1", "payments", id, result); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(result), nil
}

func (s *Service) CreateEnrollment(ctx context.Context, actor Actor, memberID, schemeID, startMonth, endsOn string) (json.RawMessage, error) {
	month, err := time.Parse("2006-01", startMonth)
	if err != nil {
		return nil, invalid("startMonth must use YYYY-MM")
	}
	end, err := time.Parse("2006-01-02", endsOn)
	if err != nil || end.Before(month) {
		return nil, invalid("endsOn must be a date on or after the start month")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var result []byte
	err = tx.QueryRowContext(ctx, `INSERT INTO enrollments(member_id,scheme_id,start_month,ends_on) SELECT m.id,s.id,$3,$4 FROM members m JOIN schemes s ON TRUE WHERE m.id=$1 AND s.id=$2 AND m.active AND s.active AND ($5 <> 'promoter' OR EXISTS (SELECT 1 FROM promoters p WHERE p.id=m.promoter_id AND p.user_id=NULLIF($6,'')::uuid)) RETURNING to_jsonb(enrollments)`, memberID, schemeID, month, end, actor.AccountType, actor.UserID).Scan(&result)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, invalid("active member and scheme are required")
		}
		return nil, err
	}
	var obj map[string]any
	if err = json.Unmarshal(result, &obj); err != nil {
		return nil, err
	}
	id, _ := obj["id"].(string)
	if err = writeAudit(ctx, tx, actor, "enrollment_created", "enrollments", id, nil, result); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "scheme.enrollment_created.v1", "enrollments", id, result); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(result), nil
}

func (s *Service) SetMyPaymentFrequency(ctx context.Context, actor Actor, enrollmentID, frequency string) (json.RawMessage, error) {
	if frequency != "weekly" && frequency != "biweekly" && frequency != "monthly" && frequency != "quarterly" {
		return nil, invalid("frequency must be weekly, biweekly, monthly, or quarterly")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var before, after []byte
	if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(e) FROM enrollments e JOIN members m ON m.id=e.member_id WHERE e.id=$1 AND m.user_id=$2 FOR UPDATE OF e`, enrollmentID, actor.UserID).Scan(&before); err != nil {
		return nil, err
	}
	if err = tx.QueryRowContext(ctx, `UPDATE enrollments SET payment_frequency=$2 WHERE id=$1 RETURNING to_jsonb(enrollments)`, enrollmentID, frequency).Scan(&after); err != nil {
		return nil, err
	}
	if err = writeAudit(ctx, tx, actor, "enrollment_payment_frequency_changed", "enrollments", enrollmentID, before, after); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "scheme.enrollment_payment_frequency_changed.v1", "enrollments", enrollmentID, after); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(after), nil
}

func (s *Service) CreateMyCustomer(ctx context.Context, actor Actor, name, phone, email, address, username, password string) (json.RawMessage, error) {
	name, phone, username = strings.TrimSpace(name), strings.TrimSpace(phone), strings.TrimSpace(username)
	email = strings.TrimSpace(email)
	if len(name) < 2 || len(name) > 120 || len(phone) < 5 || len(phone) > 32 || len(username) < 3 || len(username) > 80 {
		return nil, invalid("name, phone, and a 3-80 character username are required")
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return nil, invalid("initial password must be at least 12 characters")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = ensurePortalEmailAvailable(ctx, tx, "member", "", email); err != nil {
		return nil, err
	}
	var userID, memberID string
	err = tx.QueryRowContext(ctx, `INSERT INTO app_users(username,password_hash,account_type,company_role_id) SELECT $1,$2,'member',id FROM company_roles WHERE role_key='member' RETURNING id::text`, username, hash).Scan(&userID)
	if err != nil {
		return nil, err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO members(user_id,promoter_id,name,phone,email,address) SELECT $1,p.id,$3,$4,NULLIF($5,''),$6 FROM promoters p WHERE p.user_id=$2 AND p.active RETURNING id::text`, userID, actor.UserID, name, phone, strings.TrimSpace(email), address).Scan(&memberID)
	if err != nil {
		return nil, err
	}
	var after []byte
	if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(m)-'user_id' FROM members m WHERE m.id=$1`, memberID).Scan(&after); err != nil {
		return nil, err
	}
	if err = writeAudit(ctx, tx, actor, "promoter_customer_created", "members", memberID, nil, after); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "portal.customer_created.v1", "members", memberID, after); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(after), nil
}

func (s *Service) UpdateEnrollmentStatus(ctx context.Context, actor Actor, id, status string) (json.RawMessage, error) {
	if status != "active" && status != "paused" && status != "completed" && status != "cancelled" {
		return nil, invalid("status must be active, paused, completed, or cancelled")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var before, after []byte
	if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(e) FROM enrollments e WHERE id=$1 FOR UPDATE`, id).Scan(&before); err != nil {
		return nil, err
	}
	if err = tx.QueryRowContext(ctx, `UPDATE enrollments SET status=$2 WHERE id=$1 RETURNING to_jsonb(enrollments)`, id, status).Scan(&after); err != nil {
		return nil, err
	}
	if err = writeAudit(ctx, tx, actor, "enrollment_"+status, "enrollments", id, before, after); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "scheme.enrollment_"+status+".v1", "enrollments", id, after); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(after), nil
}

func (s *Service) CreateIncentive(ctx context.Context, actor Actor, promoterID, period string, amount, commission int64, currency, description string) (json.RawMessage, error) {
	month, err := time.Parse("2006-01", period)
	if err != nil {
		return nil, invalid("period must use YYYY-MM")
	}
	if amount < 0 || commission < 0 {
		return nil, invalid("amountMinor and commissionMinor cannot be negative")
	}
	if currency == "" {
		currency = "INR"
	}
	if !validCurrency(currency) {
		return nil, invalid("currency must be a three-letter uppercase code")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var result []byte
	err = tx.QueryRowContext(ctx, `INSERT INTO promoter_incentives(promoter_id,period,amount_minor,commission_minor,currency,description,created_by) VALUES($1,$2,$3,$4,$5,$6,NULLIF($7,'')::uuid) RETURNING to_jsonb(promoter_incentives)`, promoterID, month, amount, commission, currency, description, actor.UserID).Scan(&result)
	if err != nil {
		return nil, err
	}
	var obj map[string]any
	if err = json.Unmarshal(result, &obj); err != nil {
		return nil, err
	}
	id, _ := obj["id"].(string)
	if err = writeAudit(ctx, tx, actor, "incentive_created", "promoter_incentives", id, nil, result); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "scheme.promoter_incentive_created.v1", "promoter_incentives", id, result); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(result), nil
}

func (s *Service) UpdateIncentiveStatus(ctx context.Context, actor Actor, id, status string) (json.RawMessage, error) {
	if status != "approved" && status != "paid" {
		return nil, invalid("status must be approved or paid")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var before, after []byte
	if err = tx.QueryRowContext(ctx, `SELECT to_jsonb(i) FROM promoter_incentives i WHERE id=$1 FOR UPDATE`, id).Scan(&before); err != nil {
		return nil, err
	}
	if err = tx.QueryRowContext(ctx, `UPDATE promoter_incentives SET status=$2 WHERE id=$1 AND (($2='approved' AND status='draft') OR ($2='paid' AND status='approved')) RETURNING to_jsonb(promoter_incentives)`, id, status).Scan(&after); err != nil {
		return nil, err
	}
	if err = writeAudit(ctx, tx, actor, "incentive_"+status, "promoter_incentives", id, before, after); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "scheme.promoter_incentive_"+status+".v1", "promoter_incentives", id, after); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(after), nil
}

func (s *Service) Receipt(ctx context.Context, actor Actor, id string) (json.RawMessage, error) {
	var raw []byte
	err := s.DB.QueryRowContext(ctx, `SELECT to_jsonb(r) FROM (
		SELECT p.id,p.receipt_number,p.paid_at,p.amount_minor,p.currency,p.payment_method,p.reference,
		m.member_number,m.name AS member_name,m.phone AS member_phone,pr.name AS promoter_name,
		s.name AS scheme_name,e.start_month,e.ends_on,e.payment_frequency
		FROM payments p JOIN members m ON m.id=p.member_id JOIN promoters pr ON pr.id=m.promoter_id
		JOIN enrollments e ON e.id=p.enrollment_id JOIN schemes s ON s.id=e.scheme_id
		WHERE p.id=$1 AND ($2='company' OR pr.user_id=NULLIF($3,'')::uuid OR m.user_id=NULLIF($3,'')::uuid)
	) r`, id, actor.AccountType, actor.UserID).Scan(&raw)
	return camelJSON(raw), err
}

func (s *Service) MyMembers(ctx context.Context, userID string) ([]json.RawMessage, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT to_jsonb(m)-'kyc_last4'-'user_id' FROM members m JOIN promoters p ON p.id=m.promoter_id WHERE p.user_id=$1 ORDER BY m.member_number LIMIT 200`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) MyMember(ctx context.Context, userID string) (json.RawMessage, error) {
	var raw []byte
	err := s.DB.QueryRowContext(ctx, `SELECT to_jsonb(m)-'kyc_last4'-'user_id' FROM members m WHERE m.user_id=$1 AND m.active`, userID).Scan(&raw)
	return camelJSON(raw), err
}

func (s *Service) MyPayments(ctx context.Context, userID string) ([]json.RawMessage, error) {
	return s.PaymentsFor(ctx, "member", userID)
}

func (s *Service) PaymentsFor(ctx context.Context, accountType, userID string) ([]json.RawMessage, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT to_jsonb(r) FROM (SELECT p.id,p.receipt_number,p.paid_at,p.amount_minor,p.currency,p.payment_method,s.name AS scheme_name,m.name AS member_name FROM payments p JOIN members m ON m.id=p.member_id JOIN promoters pr ON pr.id=m.promoter_id JOIN enrollments e ON e.id=p.enrollment_id JOIN schemes s ON s.id=e.scheme_id WHERE ($1='company' OR ($1='promoter' AND pr.user_id=$2) OR ($1='member' AND m.user_id=$2)) ORDER BY p.paid_at DESC LIMIT 200) r`, accountType, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) EnrollmentsFor(ctx context.Context, accountType, userID string) ([]json.RawMessage, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT to_jsonb(r) FROM (
		SELECT e.id,e.member_id,e.scheme_id,e.start_month,e.ends_on,e.payment_frequency,e.status,
		m.member_number,m.name AS member_name,pr.name AS promoter_name,s.name AS scheme_name,
		s.contribution_minor,s.currency,s.duration_months,
		CASE WHEN schedule.first_due_on<=e.ends_on AND e.status='active' THEN schedule.first_due_on END AS next_due_on,
		(SELECT count(*) FROM payments p WHERE p.enrollment_id=e.id) AS payments_collected
		FROM enrollments e JOIN members m ON m.id=e.member_id JOIN promoters pr ON pr.id=m.promoter_id JOIN schemes s ON s.id=e.scheme_id
		CROSS JOIN LATERAL (
			SELECT COALESCE((SELECT CASE e.payment_frequency
				WHEN 'daily' THEN max(p.paid_at)::date + 1
				WHEN 'weekly' THEN max(p.paid_at)::date + 7
				WHEN 'biweekly' THEN max(p.paid_at)::date + 14
				WHEN 'quarterly' THEN (max(p.paid_at)::date + interval '3 months')::date
				ELSE (max(p.paid_at)::date + interval '1 month')::date END
				FROM payments p WHERE p.enrollment_id=e.id), e.start_month)::date AS first_due_on
		) schedule
		WHERE ($1='company' OR ($1='promoter' AND pr.user_id=$2) OR ($1='member' AND m.user_id=$2))
		ORDER BY e.start_month DESC LIMIT 200) r`, accountType, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

type DueCollectionsPage struct {
	Items                  json.RawMessage `json:"items"`
	Page                   int             `json:"page"`
	PageSize               int             `json:"pageSize"`
	Total                  int             `json:"total"`
	CurrentViewAmountMinor int64           `json:"currentViewAmountMinor"`
}

func (s *Service) DueCollectionsFor(ctx context.Context, accountType, userID string, page, pageSize int) (DueCollectionsPage, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 50 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	const query = `WITH schedule AS MATERIALIZED (
		SELECT due.due_on::date AS due_date,e.id AS enrollment_id,m.member_number,m.name AS member_name,
			pr.name AS promoter_name,s.name AS scheme_name,e.payment_frequency,s.contribution_minor,s.currency,e.ends_on
		FROM enrollments e
		JOIN members m ON m.id=e.member_id
		JOIN promoters pr ON pr.id=m.promoter_id
		JOIN schemes s ON s.id=e.scheme_id
		CROSS JOIN LATERAL (
			SELECT COALESCE((SELECT CASE e.payment_frequency
				WHEN 'daily' THEN max(p.paid_at)::date + 1
				WHEN 'weekly' THEN max(p.paid_at)::date + 7
				WHEN 'biweekly' THEN max(p.paid_at)::date + 14
				WHEN 'quarterly' THEN (max(p.paid_at)::date + interval '3 months')::date
				ELSE (max(p.paid_at)::date + interval '1 month')::date END
				FROM payments p WHERE p.enrollment_id=e.id),e.start_month)::date AS first_due_on,
			CASE e.payment_frequency
				WHEN 'daily' THEN interval '1 day'
				WHEN 'weekly' THEN interval '7 days'
				WHEN 'biweekly' THEN interval '14 days'
				WHEN 'quarterly' THEN interval '3 months'
				ELSE interval '1 month'
			END AS frequency_interval
		) cadence
		CROSS JOIN LATERAL generate_series(
			GREATEST(cadence.first_due_on,CURRENT_DATE)::timestamp,
			LEAST(e.ends_on,(CURRENT_DATE + interval '3 months')::date)::timestamp,
			cadence.frequency_interval
		) AS due(due_on)
		WHERE e.status='active'
			AND due.due_on::date<=e.ends_on
			AND ($1='company' OR ($1='promoter' AND pr.user_id=$2))
	), page_items AS (
		SELECT * FROM schedule ORDER BY due_date,member_name,enrollment_id LIMIT $3 OFFSET $4
	)
	SELECT (SELECT count(*)::int FROM schedule),
		COALESCE((SELECT sum(contribution_minor) FROM page_items),0),
		COALESCE((SELECT jsonb_agg(to_jsonb(p) ORDER BY p.due_date,p.member_name,p.enrollment_id) FROM page_items p),'[]'::jsonb)`
	var result DueCollectionsPage
	var items []byte
	result.Page, result.PageSize = page, pageSize
	if err := s.DB.QueryRowContext(ctx, query, accountType, userID, pageSize, offset).Scan(&result.Total, &result.CurrentViewAmountMinor, &items); err != nil {
		return result, err
	}
	result.Items = json.RawMessage(camelJSON(items))
	return result, nil
}

func (s *Service) PublicSchemes(ctx context.Context) ([]json.RawMessage, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT to_jsonb(s) FROM schemes s WHERE active ORDER BY name LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) MyIncentives(ctx context.Context, userID string) ([]json.RawMessage, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT to_jsonb(r) FROM (SELECT i.id,i.period,i.amount_minor,i.commission_minor,(i.amount_minor+i.commission_minor) AS total_minor,i.currency,i.description,i.status FROM promoter_incentives i JOIN promoters p ON p.id=i.promoter_id WHERE p.user_id=$1 ORDER BY i.period DESC LIMIT 120) r`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) Audit(ctx context.Context, limit int) ([]json.RawMessage, error) {
	if limit < 1 || limit > 500 {
		limit = 100
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT to_jsonb(a) FROM audit_entries a ORDER BY occurred_at DESC,id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, camelJSON(raw))
	}
	return items, rows.Err()
}

func (s *Service) RecordDraw(ctx context.Context, actor Actor, v DrawInput) (json.RawMessage, error) {
	month, err := time.Parse("2006-01", v.DrawMonth)
	if err != nil {
		return nil, invalid("drawMonth must use YYYY-MM")
	}
	awardType := strings.ToLower(strings.TrimSpace(v.AwardType))
	if awardType == "" {
		awardType = "cash"
	}
	if awardType != "cash" && awardType != "in_kind" {
		return nil, invalid("awardType must be cash or in_kind")
	}
	awardDesc := strings.TrimSpace(v.AwardDescription)
	if awardType == "in_kind" && awardDesc == "" {
		return nil, invalid("awardDescription is required for in-kind awards")
	}
	var amountMinor any
	if awardType == "cash" && v.AwardAmountMinor != nil {
		if *v.AwardAmountMinor < 0 {
			return nil, invalid("awardAmountMinor must be non-negative")
		}
		amountMinor = *v.AwardAmountMinor
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var result []byte
	err = tx.QueryRowContext(ctx, `
		INSERT INTO draw_results(scheme_id, draw_month, member_id, award_type, award_amount_minor, award_description, recorded_by, notes)
		SELECT $1, $2, $3, $4, $5, $6, NULLIF($7,'')::uuid, $8
		WHERE EXISTS (
			SELECT 1 FROM enrollments e
			JOIN members m ON m.id=e.member_id
			JOIN schemes s ON s.id=e.scheme_id
			WHERE e.scheme_id=$1 AND e.member_id=$3 AND e.status='active' AND m.active AND s.active
		)
		RETURNING to_jsonb(draw_results)`,
		v.SchemeID, month, v.MemberID, awardType, amountMinor, awardDesc, actor.UserID, v.Notes,
	).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, invalid("chosen member is not actively enrolled in this scheme")
	}
	if err != nil {
		return nil, err
	}
	var obj map[string]any
	if err = json.Unmarshal(result, &obj); err != nil {
		return nil, err
	}
	id, _ := obj["id"].(string)
	if err = writeAudit(ctx, tx, actor, "draw_result_recorded", "draw_results", id, nil, result); err != nil {
		return nil, err
	}
	if err = writeEvent(ctx, tx, "scheme.draw_result_recorded.v1", "draw_results", id, result); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return camelJSON(result), nil
}

func (s *Service) AttachDrawImage(ctx context.Context, actor Actor, drawID, objectKey, fileName, contentType string) (json.RawMessage, error) {
	var after []byte
	err := s.DB.QueryRowContext(ctx, `
		UPDATE draw_results
		SET image_object_key = $2, image_file_name = $3, image_content_type = $4
		WHERE id = $1
		RETURNING to_jsonb(draw_results)`,
		drawID, objectKey, fileName, contentType,
	).Scan(&after)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	return camelJSON(after), nil
}

func (s *Service) GetDrawImage(ctx context.Context, drawID string) (objectKey, fileName, contentType string, err error) {
	err = s.DB.QueryRowContext(ctx, `
		SELECT image_object_key, image_file_name, image_content_type
		FROM draw_results
		WHERE id = $1`,
		drawID,
	).Scan(&objectKey, &fileName, &contentType)
	return
}

func writeAudit(ctx context.Context, tx *sql.Tx, actor Actor, action, entity, id string, before, after []byte) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_entries(actor_user_id,action,entity_type,entity_id,request_id,before_state,after_state) VALUES(NULLIF($1,'')::uuid,$2,$3,$4,NULLIF($5,''),NULLIF($6,'')::jsonb,NULLIF($7,'')::jsonb)`, actor.UserID, action, entity, id, actor.RequestID, string(camelJSON(before)), string(camelJSON(after)))
	return err
}
func writeEvent(ctx context.Context, tx *sql.Tx, eventType, aggregateType, aggregateID string, payload []byte) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO event_outbox(event_type,aggregate_type,aggregate_id,payload) VALUES($1,$2,$3,$4::jsonb)`, eventType, aggregateType, aggregateID, string(camelJSON(payload)))
	return err
}

func (s *Service) Report(
	ctx context.Context,
	kind, from, to string,
) ([]json.RawMessage, error) {
	var query string
	args := []any{from, to}

	switch kind {
	case "payments":
		query = `
			SELECT to_jsonb(r)
			FROM (
				SELECT
					p.id,
					p.receipt_number,
					p.paid_at,
					p.amount_minor,
					p.currency,
					p.payment_method,
					p.reference,
					m.member_number,
					m.name AS member_name,
					pr.name AS promoter_name
				FROM payments p
				JOIN members m ON m.id = p.member_id
				JOIN promoters pr ON pr.id = m.promoter_id
				WHERE p.paid_at >= $1::date
				  AND p.paid_at < ($2::date + interval '1 day')
				ORDER BY p.paid_at DESC
			) r`

	case "daybook":
		query = `
			SELECT to_jsonb(r)
			FROM (
				SELECT
					p.paid_at::date AS date,
					COUNT(*) AS receipt_count,
					SUM(p.amount_minor) AS total_minor,
					p.currency
				FROM payments p
				WHERE p.paid_at >= $1::date
				  AND p.paid_at < ($2::date + interval '1 day')
				GROUP BY p.paid_at::date, p.currency
				ORDER BY date
			) r`

	case "dues":
		// Dues is a point-in-time report.
		// Only the reporting end date is required.
		args = []any{to}

		query = `
			WITH dues AS (
				SELECT
					pr.id AS promoter_id,
					pr.name AS promoter_name,
					m.id AS member_id,
					m.member_number,
					m.name AS member_name,
					s.name AS scheme_name,
					e.start_month,
					s.contribution_minor
						AS monthly_contribution_minor,
					COALESCE(paid.paid_minor, 0)
						AS paid_minor,
					GREATEST(
						0,
						LEAST(
							s.duration_months,
							(
								EXTRACT(
									YEAR FROM age(
										date_trunc('month', $1::date),
										e.start_month
									)
								)::int * 12
							) +
							EXTRACT(
								MONTH FROM age(
									date_trunc('month', $1::date),
									e.start_month
								)
							)::int + 1
						) * s.contribution_minor
						- COALESCE(paid.paid_minor, 0)
					) AS total_due_minor
				FROM enrollments e
				JOIN members m
					ON m.id = e.member_id
				JOIN promoters pr
					ON pr.id = m.promoter_id
				JOIN schemes s
					ON s.id = e.scheme_id
				LEFT JOIN LATERAL (
					SELECT SUM(amount_minor) AS paid_minor
					FROM payments
					WHERE enrollment_id = e.id
					  AND paid_at < (
						  $1::date + interval '1 day'
					  )
				) paid ON TRUE
				WHERE e.status = 'active'
				  AND e.start_month <= date_trunc(
					  'month', $1::date
				  )
			)
			SELECT to_jsonb(d)
			FROM dues d
			WHERE d.total_due_minor > 0
			ORDER BY
				d.promoter_name,
				d.member_name,
				d.member_id`

	case "incentives":
		query = `
			SELECT to_jsonb(r)
			FROM (
				SELECT
					i.*,
					pr.name AS promoter_name,
					(i.amount_minor + i.commission_minor)
						AS total_minor
				FROM promoter_incentives i
				JOIN promoters pr ON pr.id = i.promoter_id
				WHERE i.period >= $1::date
				  AND i.period < ($2::date + interval '1 day')
				ORDER BY i.period DESC, pr.name
			) r`

	case "draw-results":
		query = `
			SELECT to_jsonb(r)
			FROM (
				SELECT
					d.id,
					d.draw_month,
					d.chosen_at,
					d.award_type,
					d.award_amount_minor,
					d.award_description,
					d.image_object_key,
					d.image_file_name,
					d.image_content_type,
					d.notes,
					s.name AS scheme_name,
					m.member_number,
					m.name AS member_name
				FROM draw_results d
				JOIN schemes s ON s.id = d.scheme_id
				JOIN members m ON m.id = d.member_id
				WHERE d.draw_month >= $1::date
				AND d.draw_month < ($2::date + interval '1 day')
				ORDER BY d.draw_month DESC, s.name
			) r`

	default:
		return nil, invalid("unknown report")
	}

	query += ` LIMIT 5000`

	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]json.RawMessage, 0)

	for rows.Next() {
		var raw []byte

		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}

		items = append(items, camelJSON(raw))
	}

	return items, rows.Err()
}
