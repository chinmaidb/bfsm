package main

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"schemeapp/backend/internal/dbmigrate"
	"schemeapp/backend/internal/security"
)

const (
	fixtureKey  = "schemeapp-local-dev-v1"
	devPassword = "LocalDemo-2026!"
)

var localOperatorPermissions = []string{
	"dashboard.read",
	"promoters.read", "promoters.create", "promoters.update", "promoters.delete",
	"members.read", "members.create", "members.update", "members.delete",
	"schemes.read", "schemes.create", "schemes.update", "schemes.delete",
	"enrollments.read", "enrollments.create", "enrollments.update", "enrollments.frequency.update",
	"payments.read", "payments.create", "collections.schedule.read", "draws.read", "draws.create",
	"incentives.read", "incentives.create", "incentives.update",
	"parties.read", "parties.create", "parties.update", "parties.delete",
	"cash_receipts.read", "cash_receipts.create", "supplier_payments.read", "supplier_payments.create",
	"reports.read", "audit.read", "accounts.read", "accounts.create", "accounts.update", "accounts.delete",
	"roles.read", "roles.create", "roles.update", "roles.delete", "firm_settings.update",
}

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		fatal("load .env", err)
	}
	if len(os.Args) < 2 {
		usage()
	}
	command := strings.ToLower(strings.TrimSpace(os.Args[1]))
	if strings.TrimSpace(os.Getenv("APP_ENV")) != "development" {
		fatal("development-only command", errors.New("set APP_ENV=development before running seed-data commands"))
	}
	confirmReset := false
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	flags.BoolVar(&confirmReset, "confirm-reset", false, "confirm destructive local database reset")
	_ = flags.Parse(os.Args[2:])
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db := openDatabase(ctx)
	defer db.Close()
	migrationsDir := strings.TrimSpace(os.Getenv("MIGRATIONS_DIR"))
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}
	switch command {
	case "seed":
		if err := dbmigrate.Run(ctx, db, migrationsDir); err != nil {
			fatal("apply migrations", err)
		}
		if err := seed(ctx, db); err != nil {
			fatal("seed local development data", err)
		}
		fmt.Println("Local development data is ready. Seed is idempotent.")
		fmt.Printf("Company operator: dev.operator@schemeapp.local\nPromoter: dev.promoter@schemeapp.local\nMember: dev.member@schemeapp.local\nPassword for all three: %s\n", devPassword)
	case "revert", "reset":
		if err := resetDatabase(ctx, db, confirmReset); err != nil {
			fatal("reset local application schema", err)
		}
		if err := dbmigrate.Run(ctx, db, migrationsDir); err != nil {
			fatal("reapply migrations", err)
		}
		fmt.Println("Application data was cleared and migrations were reapplied. No development fixture accounts or records remain.")
	case "reseed":
		if err := resetDatabase(ctx, db, confirmReset); err != nil {
			fatal("reset local application schema", err)
		}
		if err := dbmigrate.Run(ctx, db, migrationsDir); err != nil {
			fatal("reapply migrations", err)
		}
		if err := seed(ctx, db); err != nil {
			fatal("seed local development data", err)
		}
		fmt.Println("Local development schema and seed data were recreated.")
		fmt.Printf("Company operator: dev.operator@schemeapp.local\nPromoter: dev.promoter@schemeapp.local\nMember: dev.member@schemeapp.local\nPassword for all three: %s\n", devPassword)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/seed-data {seed|revert|reset|reseed} [--confirm-reset]")
	fmt.Fprintln(os.Stderr, "seed is idempotent. revert/reset/reseed clear all application data and require APP_ENV=development plus --confirm-reset.")
	os.Exit(2)
}

func fatal(message string, err error) {
	slog.Error(message, "error", err)
	os.Exit(1)
}

func openDatabase(ctx context.Context) *sql.DB {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		fatal("DATABASE_URL is required", errors.New("missing database URL"))
	}
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		fatal("parse DATABASE_URL", err)
	}
	config.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	db := stdlib.OpenDB(*config)
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		fatal("connect to database", err)
	}
	return db
}

func resetDatabase(ctx context.Context, db *sql.DB, confirmed bool) error {
	if strings.TrimSpace(os.Getenv("APP_ENV")) != "development" {
		return errors.New("reset is permitted only when APP_ENV=development")
	}
	if !confirmed {
		return errors.New("reset requires --confirm-reset; this drops all application data in the configured database")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
		DROP TABLE IF EXISTS
			kyc_documents, kyc_upload_sessions, financial_entries, parties,
			promoter_incentives, draw_results, payments, enrollments, schemes,
			members, promoters, role_permissions, firm_profile, company_roles,
			app_users, audit_entries, event_outbox, schema_migrations
		CASCADE;
		DROP FUNCTION IF EXISTS validate_financial_party() CASCADE;
		DROP FUNCTION IF EXISTS reject_financial_mutation() CASCADE;
		DROP FUNCTION IF EXISTS reject_audit_mutation() CASCADE;
	`)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func seed(ctx context.Context, db *sql.DB) error {
	if strings.TrimSpace(os.Getenv("APP_ENV")) != "development" {
		return errors.New("seed is permitted only when APP_ENV=development")
	}
	adminHash, err := security.HashPassword(devPassword)
	if err != nil {
		return err
	}
	promoterHash, err := security.HashPassword(devPassword)
	if err != nil {
		return err
	}
	memberHash, err := security.HashPassword(devPassword)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = seedLocalRole(ctx, tx); err != nil {
		return err
	}
	adminID, err := seedAccount(ctx, tx, "dev.operator@schemeapp.local", adminHash, "company", "local_test_operator")
	if err != nil {
		return err
	}
	promoterUserID, err := seedAccount(ctx, tx, "dev.promoter@schemeapp.local", promoterHash, "promoter", "promoter")
	if err != nil {
		return err
	}
	memberUserID, err := seedAccount(ctx, tx, "dev.member@schemeapp.local", memberHash, "member", "member")
	if err != nil {
		return err
	}
	ids := fixtureIDs{}
	ids.promoter = stableUUID("promoter/main")
	ids.memberA = stableUUID("member/one")
	ids.memberB = stableUUID("member/two")
	ids.schemeMonthly = stableUUID("scheme/monthly")
	ids.schemeWeekly = stableUUID("scheme/weekly")
	ids.enrollmentA = stableUUID("enrollment/member-one-monthly")
	ids.enrollmentB = stableUUID("enrollment/member-two-weekly")
	ids.partyCustomer = stableUUID("party/customer-one")
	ids.partySupplier = stableUUID("party/supplier-one")
	if err = seedMasters(ctx, tx, ids, promoterUserID, memberUserID); err != nil {
		return err
	}
	if err = seedLedger(ctx, tx, ids, promoterUserID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO audit_entries(actor_user_id,action,entity_type,entity_id,after_state,metadata)
		SELECT $1,'development_seeded','development_fixture',$2,jsonb_build_object('fixtureKey',$2,'promoterCount',1,'memberCount',2,'schemeCount',2,'paymentCount',2),jsonb_build_object('source','cmd/seed-data')
		WHERE NOT EXISTS (SELECT 1 FROM audit_entries WHERE entity_type='development_fixture' AND entity_id=$2 AND action='development_seeded')`, adminID, fixtureKey); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO event_outbox(event_type,aggregate_type,aggregate_id,payload)
		SELECT 'development.fixture_seeded.v1','development_fixture',$1,jsonb_build_object('fixtureKey',$1)
		WHERE NOT EXISTS (SELECT 1 FROM event_outbox WHERE event_type='development.fixture_seeded.v1' AND aggregate_id=$1)`, fixtureKey); err != nil {
		return err
	}
	return tx.Commit()
}

type fixtureIDs struct {
	promoter, memberA, memberB, schemeMonthly, schemeWeekly, enrollmentA, enrollmentB, partyCustomer, partySupplier string
}

func seedLocalRole(ctx context.Context, tx *sql.Tx) error {
	var roleID string
	if err := tx.QueryRowContext(ctx, `INSERT INTO company_roles(role_key,name,description,active)
		VALUES('local_test_operator','Local Development Operator','Full application access for local feature testing',TRUE)
		ON CONFLICT(role_key) DO UPDATE SET name=EXCLUDED.name,description=EXCLUDED.description,active=TRUE,updated_at=now()
		RETURNING id::text`).Scan(&roleID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id=$1`, roleID); err != nil {
		return err
	}
	for _, permission := range localOperatorPermissions {
		if _, err := tx.ExecContext(ctx, `INSERT INTO role_permissions(role_id,permission) VALUES($1,$2)`, roleID, permission); err != nil {
			return err
		}
	}
	return nil
}

func seedAccount(ctx context.Context, tx *sql.Tx, username, passwordHash, accountType, roleKey string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `INSERT INTO app_users(id,username,password_hash,account_type,company_role_id)
		SELECT $1,$2,$3,$4,r.id FROM company_roles r WHERE r.role_key=$5
		ON CONFLICT(username) DO NOTHING RETURNING id::text`, stableUUID("account/"+username), username, passwordHash, accountType, roleKey).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if err = tx.QueryRowContext(ctx, `SELECT id::text FROM app_users WHERE username=$1`, username).Scan(&id); err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, `UPDATE app_users SET account_type=$2,company_role_id=(SELECT id FROM company_roles WHERE role_key=$3),is_active=TRUE,updated_at=now()
		WHERE id=$1 AND (account_type IS DISTINCT FROM $2 OR company_role_id IS DISTINCT FROM (SELECT id FROM company_roles WHERE role_key=$3) OR is_active=FALSE)`, id, accountType, roleKey)
	return id, err
}

func seedMasters(ctx context.Context, tx *sql.Tx, ids fixtureIDs, promoterUserID, memberUserID string) error {
	queries := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO promoters(id,user_id,name,phone,email,address,active) VALUES($1,$2,'Development Promoter','0000000000','promoter@example.invalid','Local development fixture',TRUE) ON CONFLICT(id) DO UPDATE SET user_id=EXCLUDED.user_id,name=EXCLUDED.name,phone=EXCLUDED.phone,email=EXCLUDED.email,address=EXCLUDED.address,active=TRUE,updated_at=now()`, []any{ids.promoter, promoterUserID}},
		{`INSERT INTO members(id,user_id,promoter_id,name,phone,email,address,active) VALUES($1,$2,$3,'Development Member One','0000000001','member.one@example.invalid','Local development fixture',TRUE) ON CONFLICT(id) DO UPDATE SET user_id=EXCLUDED.user_id,promoter_id=EXCLUDED.promoter_id,name=EXCLUDED.name,phone=EXCLUDED.phone,email=EXCLUDED.email,address=EXCLUDED.address,active=TRUE,updated_at=now()`, []any{ids.memberA, memberUserID, ids.promoter}},
		{`INSERT INTO members(id,promoter_id,name,phone,email,address,active) VALUES($1,$2,'Development Member Two','0000000002','member.two@example.invalid','Local development fixture',TRUE) ON CONFLICT(id) DO UPDATE SET promoter_id=EXCLUDED.promoter_id,name=EXCLUDED.name,phone=EXCLUDED.phone,email=EXCLUDED.email,address=EXCLUDED.address,active=TRUE,updated_at=now()`, []any{ids.memberB, ids.promoter}},
		{`INSERT INTO schemes(id,name,description,contribution_minor,duration_months,currency,active) VALUES($1,'Development Monthly Scheme','Local fixture for enrollment, payment, and receipt flows',100000,12,'INR',TRUE) ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,description=EXCLUDED.description,contribution_minor=EXCLUDED.contribution_minor,duration_months=EXCLUDED.duration_months,currency=EXCLUDED.currency,active=TRUE,updated_at=now()`, []any{ids.schemeMonthly}},
		{`INSERT INTO schemes(id,name,description,contribution_minor,duration_months,currency,active) VALUES($1,'Development Weekly Scheme','Local fixture for alternate payment frequency testing',25000,6,'INR',TRUE) ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,description=EXCLUDED.description,contribution_minor=EXCLUDED.contribution_minor,duration_months=EXCLUDED.duration_months,currency=EXCLUDED.currency,active=TRUE,updated_at=now()`, []any{ids.schemeWeekly}},
		{`INSERT INTO enrollments(id,member_id,scheme_id,start_month,ends_on,payment_frequency,status) VALUES($1,$2,$3,'2026-01-01','2026-12-31','monthly','active') ON CONFLICT(id) DO UPDATE SET member_id=EXCLUDED.member_id,scheme_id=EXCLUDED.scheme_id,start_month=EXCLUDED.start_month,ends_on=EXCLUDED.ends_on,payment_frequency=EXCLUDED.payment_frequency,status=EXCLUDED.status`, []any{ids.enrollmentA, ids.memberA, ids.schemeMonthly}},
		{`INSERT INTO enrollments(id,member_id,scheme_id,start_month,ends_on,payment_frequency,status) VALUES($1,$2,$3,'2026-11-01','2027-04-30','weekly','active') ON CONFLICT(id) DO UPDATE SET member_id=EXCLUDED.member_id,scheme_id=EXCLUDED.scheme_id,start_month=EXCLUDED.start_month,ends_on=EXCLUDED.ends_on,payment_frequency=EXCLUDED.payment_frequency,status=EXCLUDED.status`, []any{ids.enrollmentB, ids.memberB, ids.schemeWeekly}},
		{`INSERT INTO parties(id,party_type,member_id,name,phone,email,address,active) VALUES($1,'customer',$2,'Development Member One','0000000001','member.one@example.invalid','Local development fixture',TRUE) ON CONFLICT(id) DO UPDATE SET member_id=EXCLUDED.member_id,name=EXCLUDED.name,phone=EXCLUDED.phone,email=EXCLUDED.email,address=EXCLUDED.address,active=TRUE,updated_at=now()`, []any{ids.partyCustomer, ids.memberA}},
		{`INSERT INTO parties(id,party_type,name,phone,email,address,active) VALUES($1,'supplier','Development Office Supplier','0000000003','supplier@example.invalid','Local development fixture',TRUE) ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,phone=EXCLUDED.phone,email=EXCLUDED.email,address=EXCLUDED.address,active=TRUE,updated_at=now()`, []any{ids.partySupplier}},
	}
	for _, item := range queries {
		if _, err := tx.ExecContext(ctx, item.query, item.args...); err != nil {
			return err
		}
	}
	return nil
}

func seedLedger(ctx context.Context, tx *sql.Tx, ids fixtureIDs, promoterUserID string) error {
	queries := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO payments(id,member_id,enrollment_id,amount_minor,currency,paid_at,payment_method,reference,idempotency_key,received_by)
		VALUES($1,$2,$3,100000,'INR','2026-10-05T10:30:00Z','upi','DEV-UPI-1001',$4,$5) ON CONFLICT DO NOTHING`, []any{stableUUID("payment/member-one-october"), ids.memberA, ids.enrollmentA, "dev-seed-member-one-october", promoterUserID}},
		{`INSERT INTO payments(id,member_id,enrollment_id,amount_minor,currency,paid_at,payment_method,reference,idempotency_key,received_by)
		VALUES($1,$2,$3,100000,'INR','2026-11-05T10:30:00Z','cash','DEV-CASH-1002',$4,$5) ON CONFLICT DO NOTHING`, []any{stableUUID("payment/member-one-november"), ids.memberA, ids.enrollmentA, "dev-seed-member-one-november", promoterUserID}},
		{`INSERT INTO draw_results(id,scheme_id,draw_month,member_id,recorded_by,notes)
		VALUES($1,$2,'2026-11-01',$3,$4,'Development fixture: manually recorded chosen member') ON CONFLICT DO NOTHING`, []any{stableUUID("draw/monthly-2026-11"), ids.schemeMonthly, ids.memberA, promoterUserID}},
		{`INSERT INTO promoter_incentives(id,promoter_id,period,amount_minor,commission_minor,currency,description,status,created_by)
		VALUES($1,$2,'2026-11-01',500000,75000,'INR','Development fixture monthly incentive','approved',$3) ON CONFLICT(id) DO NOTHING`, []any{stableUUID("incentive/promoter-2026-11"), ids.promoter, promoterUserID}},
		{`INSERT INTO financial_entries(id,direction,party_id,amount_minor,currency,occurred_at,payment_method,reference,description,idempotency_key,recorded_by)
		VALUES($1,'receipt',$2,25000,'INR','2026-11-08T11:00:00Z','upi','DEV-CUSTOMER-2001','Local customer ledger receipt',$3,$4) ON CONFLICT DO NOTHING`, []any{stableUUID("financial/customer-receipt"), ids.partyCustomer, "dev-seed-customer-receipt", promoterUserID}},
		{`INSERT INTO financial_entries(id,direction,party_id,amount_minor,currency,occurred_at,payment_method,reference,description,idempotency_key,recorded_by)
		VALUES($1,'payment',$2,150000,'INR','2026-11-10T14:15:00Z','bank_transfer','DEV-SUPPLIER-3001','Local supplier ledger payment',$3,$4) ON CONFLICT DO NOTHING`, []any{stableUUID("financial/supplier-payment"), ids.partySupplier, "dev-seed-supplier-payment", promoterUserID}},
	}
	for _, item := range queries {
		if _, err := tx.ExecContext(ctx, item.query, item.args...); err != nil {
			return err
		}
	}
	return nil
}

func stableUUID(name string) string {
	namespace := []byte{0x7d, 0x43, 0x0f, 0x72, 0x8e, 0x26, 0x5a, 0xa1, 0x9c, 0x14, 0x65, 0x9b, 0x36, 0xc0, 0x8a, 0x51}
	hashInput := append(append([]byte{}, namespace...), []byte(name)...)
	value := sha1.Sum(hashInput)
	value[6] = (value[6] & 0x0f) | 0x50
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16])
}
