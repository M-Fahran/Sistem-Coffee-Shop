-- 000003 — link the local staff profile to a Keycloak identity.
--
-- The API validates Keycloak tokens and maps them to an existing employee row
-- by email on first use; keycloak_sub makes that link stable across email
-- changes. It is nullable because seeded/local rows exist before first login.

ALTER TABLE users ADD COLUMN IF NOT EXISTS keycloak_sub text;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_keycloak_sub
  ON users (keycloak_sub)
  WHERE keycloak_sub IS NOT NULL;
