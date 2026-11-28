-- Separate the kind of account from its company permission role. Promoter and
-- member access is intrinsic to those portal account types, not company roles.
ALTER TABLE app_users ADD COLUMN account_type TEXT;

UPDATE app_users
SET account_type = CASE
    WHEN role IN ('admin', 'staff') THEN 'company'
    WHEN role = 'promoter' THEN 'promoter'
    WHEN role = 'member' THEN 'member'
END;

UPDATE app_users
SET company_role_id = (SELECT id FROM company_roles WHERE role_key = 'company_admin')
WHERE account_type = 'company' AND company_role_id IS NULL;

UPDATE app_users
SET company_role_id = (SELECT id FROM company_roles WHERE role_key = 'company_admin')
WHERE account_type = 'company' AND company_role_id IN (
    SELECT id FROM company_roles WHERE role_key IN ('promoter', 'customer')
);

UPDATE app_users SET company_role_id = NULL WHERE account_type IN ('promoter', 'member');

ALTER TABLE app_users ALTER COLUMN account_type SET NOT NULL;
ALTER TABLE app_users DROP CONSTRAINT app_users_role_check;
ALTER TABLE app_users DROP COLUMN role;
ALTER TABLE app_users ADD CONSTRAINT app_users_account_type_check
    CHECK (account_type IN ('company', 'promoter', 'member'));
ALTER TABLE app_users ADD CONSTRAINT app_users_company_role_check
    CHECK ((account_type = 'company' AND company_role_id IS NOT NULL)
        OR (account_type IN ('promoter', 'member') AND company_role_id IS NULL));
CREATE INDEX app_users_account_type_idx ON app_users(account_type);

-- Remove the duplicate portal role definitions. Portal permissions are now
-- derived from account_type; company_roles only describe company operators.
DELETE FROM role_permissions
WHERE role_id IN (SELECT id FROM company_roles WHERE role_key IN ('promoter', 'customer'));
DELETE FROM company_roles WHERE role_key IN ('promoter', 'customer');
