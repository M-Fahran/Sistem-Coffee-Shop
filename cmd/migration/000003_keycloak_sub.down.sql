DROP INDEX IF EXISTS idx_users_keycloak_sub;
ALTER TABLE users DROP COLUMN IF EXISTS keycloak_sub;
