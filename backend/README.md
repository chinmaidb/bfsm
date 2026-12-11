# Benefit Scheme API

Go 1.25+ API using Echo v5, PostgreSQL, Argon2id password hashes, and RSA
RS256 access tokens. The API stores a manually recorded monthly draw result; it
does not run or simulate a lottery.

## Local setup

From `backend/`:

```sh
cp .env.example .env
mkdir -p secrets
go run ./cmd/keygen ./secrets/jwt-private.pem ./secrets/jwt-public.pem
go run ./cmd/migrate
go run ./cmd/seed-data seed
```

Edit `.env` with credentials for your local PostgreSQL instance before using
these commands. The migration command records applied versions so seeding can
be safely rerun.

The local setup expects a PostgreSQL instance reachable from your development
machine.

## Production without Docker

The Go API can serve the built frontend from the same origin. Build the frontend
first; Vite's default API URL is same-origin (`/api/v1`), while `npm run dev`
proxies API requests to `http://localhost:8080`:

```sh
cd ../frontend
pnpm install --frozen-lockfile
pnpm build
cd ../backend
```

For a non-Docker production deployment, prepare the environment file, update
`DATABASE_URL`, and let `run.sh` build the frontend and Go app, generate a JWT
keypair if missing, apply migrations, and launch the app under PM2:

```sh
bash run.sh env
# Edit .env and set the production DATABASE_URL.
bash run.sh all
```

The API serves static assets and frontend routes from `WEB_DIR`, falling back
to `index.html` for browser routes. Unknown `/api/...` endpoints remain API
404s. The PM2 config serves `build/bfsm-web` and listens on port 9562. If
`.env` already exists, it is left unchanged. Run the migrations before starting
the API so the company administrator role exists for super-admin provisioning.

Receipts and payment vouchers can be printed or saved as PDF in English or
Kannada from the document page. Company accounts with `firm_settings.update`
can edit the Kannada print phrases from Configuration → Print translations.
Phrase overrides are stored in PostgreSQL and every change is written to the
audit trail and outbox. Company identity fields and user-entered notes are
printed as recorded; the translation catalog only localizes fixed document
labels and explanatory text. Kannada print appearance uses fonts available in
the user's browser or operating system.

To create a separate company account, export the values from `.env` in your
shell, then run:

```sh
export DATABASE_URL='postgres://schemeapp:schemeapp@localhost:5432/schemeapp?sslmode=disable'
export JWT_PRIVATE_KEY=./secrets/jwt-private.pem
export NEW_USERNAME=admin
export NEW_PASSWORD='use-a-unique-password-of-12-or-more-characters'
export NEW_ACCOUNT_TYPE=company
go run ./cmd/create-user
go run ./cmd/api
```

To add a promoter or member login later, run `cmd/create-user` with the matching
`NEW_ACCOUNT_TYPE`, note the printed account ID, then set that `userId` on the
promoter or member record in the admin master screen.

To print an Argon2id hash without creating a database account, run
`go run ./cmd/create-user hash-password` from `backend/` and enter the password
at the prompt. The command writes the hash to standard output and does not
connect to the database.

The example Postgres password is for local development only. Keep production
database credentials and the private signing key in a secrets manager. The API
reads configuration from environment variables: `API_ADDRESS`, `APP_ENV`,
`DATABASE_URL`, optional `LOG_SQLITE_PATH` and `WEB_DIR`, `JWT_ISSUER`, `JWT_PRIVATE_KEY`,
`JWT_LIFETIME_MINUTES`, and `CORS_ALLOWED_ORIGINS` (comma-separated exact
origins). In production,
`SUPER_ADMIN_USERNAME` and `SUPER_ADMIN_PASSWORD` are required together; the
password must be at least 16 characters.

HTTP requests and failures are logged as structured JSON. Each log includes the
request ID, method, matched route, status, latency, and underlying error where
available. Error responses include the same request ID; use it to correlate a
client report with API or PM2 logs. Query strings, request bodies, and
authorization headers are excluded from request logs. Internal errors return a
generic response in all environments, while development and production logs
retain the error details; recovered panics also include the current goroutine's
stack trace.

Only when `APP_ENV=production`, logs are also queued for asynchronous writes to
`./data/logs.sqlite` by default; set `LOG_SQLITE_PATH` to choose another path.
SQLite logging is disabled in all other environments, even if that variable is
set.
JSON logs continue to be written to stdout. Log records are queued in memory
before the SQLite writer persists them; if the bounded queue fills, records
continue to stdout but may be dropped from SQLite. Graceful shutdown drains the
queue; an abrupt process termination can lose records still waiting in memory.

Company accounts with the `logs.read` permission can retrieve newest-first
pages with `GET /api/v1/logs?limit=50&offset=0` (page size 1–100). The response
includes `items`, `total`, pagination values, and dropped/write-error counters.
Accounts with `logs.truncate` can clear the log database using
`DELETE /api/v1/logs`. The configured super admin has both permissions.
These log endpoints are available only when production SQLite logging is active.
Protect the SQLite file and back it up separately from PostgreSQL; it may
contain operational error details.

### Lifecycle

Run these commands from `backend/`:

```sh
bash run.sh build       # build frontend and linux/amd64 Go executable
bash run.sh frontend    # build/copy frontend only
bash run.sh backend     # cross-compile Go executable only
bash run.sh env         # create .env from .env.example if absent
bash run.sh keygen      # generate keypair only if both keys are absent
bash run.sh migrate     # apply pending database migrations
bash run.sh start       # start or reload app under PM2
bash run.sh restart     # rebuild, migrate, then restart under PM2
bash run.sh stop        # stop PM2 process without removing it
bash run.sh status      # show PM2 status
bash run.sh logs        # follow app logs; accepts PM2 log options
bash run.sh delete      # remove PM2 process (builds and data are preserved)
```

`bash run.sh` or `bash run.sh all` performs the full build, environment and key
setup, migration, and PM2 start sequence. The script requires `pnpm`, Go,
OpenSSL, and PM2. The Go executable is cross-compiled for Linux amd64 with CGO
disabled. Keep `.env` and `secrets/jwt-private.pem` protected and backed up;
the generated super-admin password is stored in the protected `.env` file.

### Local development seed data

From `backend/`, with `APP_ENV=development` and `DATABASE_URL` pointed at your
local development database:

```sh
go run ./cmd/seed-data seed
go run ./cmd/seed-data revert --confirm-reset
go run ./cmd/seed-data reseed --confirm-reset
```

`seed` applies pending migrations and inserts a deterministic local fixture;
running it repeatedly does not duplicate records. It includes a local operator,
promoter and member accounts, schemes, enrollments, contribution receipts, a
draw result, an incentive, customer/supplier records, and ledger entries. The
person/contact details are development examples, not real customer records.
KYC files are not seeded and S3 is not accessed.

All three local accounts use `LocalDemo-2026!`. Company accounts sign in with
their username; promoters and members sign in with their profile email:

- `dev.operator@schemeapp.local` — local operator username
- `promoter@example.invalid` — promoter portal
- `member.one@example.invalid` — member portal

`revert` and `reseed` remove all application tables and data in the configured
database, reapply every migration, and optionally add the fixture again. These
commands require both `APP_ENV=development` and `--confirm-reset`; do not point
them at a database containing data you need to keep. Migrations recreate the
standard roles, permissions, and firm profile.

Migrations are applied in filename order and recorded in `schema_migrations`;
each SQL migration and its version record commit in one transaction. This works
for a fresh database. When running `go run ./cmd/migrate` from `backend/`, the
migrator reads `migrations/`; set `MIGRATIONS_DIR` to use another directory.
The `.env` file is optional when `DATABASE_URL` is already exported or provided
by the runtime. If the original schema files `001`–`003` were already
applied manually, baseline those exact versions before the first production
run so they are not re-applied; leave `004_access_control.sql` and
`005_limit_company_admin.sql` unrecorded so the access-control schema and
restricted administrator grants are installed:

```sql
CREATE TABLE IF NOT EXISTS schema_migrations (
  version text PRIMARY KEY,
  applied_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO schema_migrations(version) VALUES
  ('001_foundation.sql'),
  ('002_scheme_domain.sql'),
  ('003_customer_supplier_ledger.sql');
```

Only baseline versions whose schema is already present. If migration `004` was
also applied manually, include `('004_access_control.sql')`. If `005` was also
applied manually, include that version too.
Back up the database before deploying schema changes.

The configured super admin is provisioned when the API starts. Use the account
and role screens to create other company accounts and grant operation-specific
access. For local development, `cmd/create-user` can create company, promoter,
or member accounts after migrations have been applied.

To create a promoter or member login:

```sh
export NEW_USERNAME=collector
export NEW_PASSWORD='use-a-unique-password-of-12-characters'
export NEW_ACCOUNT_TYPE=promoter
go run ./cmd/create-user
```

The same command can create member accounts by changing `NEW_ACCOUNT_TYPE`. Link their
returned user IDs to promoter/member records in the admin screen. Company staff
accounts are created in the access control screen and assigned a custom role.

## Structure

- `cmd/api`: process startup and graceful shutdown
- `cmd/create-user`, `cmd/keygen`, `cmd/migrate`: account provisioning, signing key setup, and versioned schema migrations
- `internal/application/access.go`: audited account and company-role management, permission catalog, super admin provisioning
- `internal/httpapi`: Echo routes, auth middleware, and request/response mapping
- `internal/application`: use cases, transactions, reports, audit, and outbox writes
- `internal/domain`: business event types
- `internal/postgres`: database connection and pool configuration
- `internal/security`: Argon2id and RS256 token primitives
- `migrations`: PostgreSQL schema

Handlers depend on application use cases. Business changes, audit entries, and
outbox events commit together in one PostgreSQL transaction. The outbox is the
event boundary for future consumers; this MVP does not require a broker or run a
background event worker. Reads stay direct SQL queries. Master records use
ordinary REST CRUD; financial and draw facts are recorded as append-only
records.

## API overview

All routes use `/api/v1`. Login is public; all other routes need
`Authorization: Bearer <accessToken>`.

| Account type | Routes |
| --- | --- |
| Public | `POST /auth/login`; `GET /catalog/schemes` |
| Company roles | Operation-specific access to master data, enrollments, payments, draw records, incentives, parties, financial ledger, reports, audit, accounts, and roles |
| Admin | `GET/POST /promoters`, `/members`, `/schemes`, `/parties`; `PUT/DELETE /{resource}/:id`; `GET/POST /enrollments`; `PATCH /enrollments/:id/status`; `POST /draw-results`; `POST /promoter-incentives`; `PATCH /promoter-incentives/:id/status`; `GET/POST /cash-receipts`; `GET/POST /supplier-payments`; `GET /financial-entries/:id/receipt`; `GET /reports/{payments,daybook,dues,incentives,draw-results,cashbook,customer-receipts,supplier-payments,party-ledger}?from=YYYY-MM-DD&to=YYYY-MM-DD`; `GET /audit`; `GET /accounts`; `POST/PUT/DELETE /accounts`; `GET /roles`; `POST/PUT/DELETE /roles`; `GET /permissions`; `GET /payments/:id/receipt` |
| Company/promoter | `POST /payments`; `GET /members/mine`; `GET /payments/mine`; `GET /enrollments/mine`; `GET /collections/due?page=1&pageSize=10`; `GET /promoter/incentives/mine`; `GET /payments/:id/receipt` |
| Member | `GET /member/me`; `GET /member/payments`; `GET /member/payments/:id/receipt`; `GET /member/enrollments` |

Company operators use the `company` account type and receive a company role.
Routes check operation permissions on every request; the frontend hides screens
outside the session's current grants. The built-in Company administrator role
can manage accounts and role definitions, but has no operational grants by
default. Operational access is assigned through explicit roles. Custom role
grants and account changes are audited, and role managers cannot grant or assign
permissions they do not themselves hold. Account and role deletes are audited
deactivations to retain history and foreign key references. The configured
super admin bypasses permission checks and is managed only through production
configuration.

The overview's paginated upcoming collection schedule uses the
`collections.schedule.read` permission. The built-in company administrator and
promoter roles receive it in migration `014_collection_schedule_permission.sql`;
other company roles can be granted it from Roles & permissions. Promoters only
see schedules for their own linked members. The page's collection total sums
the scheduled amounts on that page.

Company role definitions are permission bundles for company accounts. Promoter
and member access comes from the account type and does not create duplicate
entries in the company role catalog. The catalog is shared by this application
deployment; it is not currently scoped to separate company records.

Master list endpoints accept `limit` (1–200, default 100) and `offset`. Master
deletes are soft deactivations. Financial payment and draw result rows cannot be
edited or deleted; corrections should be represented by a separately audited
adjustment workflow when that policy is defined.

The cash ledger supports `customer` and `supplier` parties. Customer receipts
and supplier payments use separate immutable entries and separate receipt or
voucher numbers; both are idempotent and audited. A customer can optionally link
to a scheme member. Scheme contribution payments stay in their existing ledger
so they cannot be confused with other customer receipts. The cashbook and party
ledger reports include only these general customer/supplier entries.

Amounts are integer minor units (for INR, paise). Incentive and commission
amounts are entered by an admin because the source notes do not define their
calculation rules. Payment requests require a unique `idempotencyKey` to avoid
duplicate receipts when a client retries. KYC stores the document type and last four digits only; do
not send complete government ID numbers to this API. Reports cap output at 5,000
rows.

KYC objects are written under the `S3_KEY_PREFIX` object-key prefix (defaults
to `bfsm`), followed by `kyc/<member-id>/<random-slug>`. For example, the
default key is `bfsm/kyc/<member-id>/<random-slug>`. The prefix is a logical
folder within the configured bucket; no bucket folder needs to be created.
Each object's full key is saved in the database and used for presigned
downloads, so existing uploads under an earlier key layout remain accessible.

## Authorization and security

Accounts have one `account_type`: `company`, `promoter`, or `member`. Promoter
and member portal access is derived from that account type. Company accounts
receive one assignable company permission role; that role name is not an
account type. The config-managed super admin is a company account with an
explicit permission bypass. Migration `010_unify_account_types.sql` converts
existing users and removes the duplicate promoter/customer company-role rows.

Use Argon2id for account password hashes; passwords are never stored in
plaintext. `cmd/keygen` writes a 3072-bit RSA keypair with restrictive private
key permissions. The API signs with RS256 and verifies against the public key
derived from that private key. Access tokens default to 15 minutes and can be
configured up to 24 hours. Give each account a unique password and keep the
private key outside source control.

Audit state snapshots exclude password data. KYC fields are restricted to the
document type and last four digits. The audit table rejects update/delete
operations. Audit entries and event outbox records are written in the same
transaction as each implemented mutation.
