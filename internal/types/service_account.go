package types

import (
	"time"

	"github.com/google/uuid"
)

// ServiceAccountEmailDomain is the reserved domain of the synthetic email every service account's
// backing user account gets. Registration rejects addresses at this domain.
const ServiceAccountEmailDomain = "service-accounts.invalid"

// ServiceAccount is an organization-owned identity for CI/CD pipelines and bots. Its access tokens authenticate
// like a user's PAT, but the account exists independently of any human user account.
type ServiceAccount struct {
	ID                     uuid.UUID  `db:"id" json:"id"`
	CreatedAt              time.Time  `db:"created_at" json:"createdAt"`
	OrganizationID         uuid.UUID  `db:"organization_id" json:"-"`
	Name                   string     `db:"name" json:"name"`
	Description            *string    `db:"description" json:"description,omitempty"`
	UserRole               UserRole   `db:"user_role" json:"userRole"`
	CreatedByUserAccountID *uuid.UUID `db:"created_by_user_account_id" json:"-"`
	// UserAccountID is the backing user account row that activity stamps reference. It has no
	// organization membership, so it appears in no user list and is not counted as a seat.
	UserAccountID uuid.UUID `db:"user_account_id" json:"-"`
}
