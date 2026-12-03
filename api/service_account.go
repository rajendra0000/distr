package api

import (
	"fmt"
	"strings"

	"github.com/distr-sh/distr/internal/types"
	"github.com/distr-sh/distr/internal/validation"
)

const serviceAccountNameMaxLength = 100

type CreateServiceAccountRequest struct {
	Name        string         `json:"name"`
	Description *string        `json:"description"`
	UserRole    types.UserRole `json:"userRole"`
}

func (r *CreateServiceAccountRequest) Validate() error {
	return validateServiceAccountRequest(&r.Name, r.Description, r.UserRole)
}

type UpdateServiceAccountRequest struct {
	Name        string         `json:"name"`
	Description *string        `json:"description"`
	UserRole    types.UserRole `json:"userRole"`
}

func (r *UpdateServiceAccountRequest) Validate() error {
	return validateServiceAccountRequest(&r.Name, r.Description, r.UserRole)
}

// validateServiceAccountRequest normalizes name and description in place and reports the first
// validation failure.
func validateServiceAccountRequest(name *string, description *string, userRole types.UserRole) error {
	*name = strings.TrimSpace(*name)
	if description != nil {
		*description = strings.TrimSpace(*description)
	}
	if *name == "" {
		return validation.NewValidationFailedError("name is required")
	}
	if len(*name) > serviceAccountNameMaxLength {
		return validation.NewValidationFailedError(
			fmt.Sprintf("name must be at most %v characters", serviceAccountNameMaxLength))
	}
	if _, err := types.ParseUserRole(string(userRole)); err != nil {
		return validation.NewValidationFailedError("invalid user role")
	}
	return nil
}
