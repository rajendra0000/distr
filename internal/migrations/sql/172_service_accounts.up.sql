ALTER TABLE UserAccount
  ADD COLUMN kind TEXT NOT NULL DEFAULT 'user' CHECK (kind IN ('user', 'service_account'));

CREATE TABLE ServiceAccount (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  organization_id UUID NOT NULL REFERENCES Organization (id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  description TEXT,
  user_role USER_ROLE NOT NULL,
  created_by_user_account_id UUID REFERENCES UserAccount (id) ON DELETE SET NULL,
  user_account_id UUID NOT NULL UNIQUE REFERENCES UserAccount (id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX ServiceAccount_organization_id_name ON ServiceAccount (organization_id, name);
CREATE INDEX fk_ServiceAccount_organization_id ON ServiceAccount (organization_id);

ALTER TABLE AccessToken
  ALTER COLUMN user_account_id DROP NOT NULL,
  ADD COLUMN service_account_id UUID REFERENCES ServiceAccount (id) ON DELETE CASCADE,
  ADD CONSTRAINT access_token_owner_check CHECK (
    (user_account_id IS NOT NULL AND service_account_id IS NULL)
    OR
    (user_account_id IS NULL AND service_account_id IS NOT NULL)
  );

CREATE INDEX fk_AccessToken_service_account_id ON AccessToken (service_account_id);
