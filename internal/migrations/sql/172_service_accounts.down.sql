DELETE FROM AccessToken WHERE service_account_id IS NOT NULL;

ALTER TABLE AccessToken
  DROP CONSTRAINT access_token_owner_check,
  DROP COLUMN service_account_id;

DROP TABLE ServiceAccount;

-- Backing user accounts are deleted like any deleted user account: every remaining foreign
-- key to UserAccount either cascades (access tokens, organization memberships) or is set null
-- (created_by/updated_by attribution). Set-null references lose their attribution, which the
-- soft delete at runtime avoids while the migration is applied.
DELETE FROM UserAccount WHERE kind = 'service_account';

ALTER TABLE UserAccount DROP COLUMN kind;

ALTER TABLE AccessToken
  ALTER COLUMN user_account_id SET NOT NULL;
