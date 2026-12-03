package validation

import (
	"regexp"
	"strings"

	"github.com/distr-sh/distr/internal/types"
)

var emailFormatPattern = regexp.MustCompile(`^[^\s@.]+(\.[^\s@.]+)*@[^\s@.]+(\.[^\s@.]+)+$`)

func ValidateEmail(email string) error {
	if !emailFormatPattern.MatchString(email) {
		return NewValidationFailedError("invalid email format")
	}
	if strings.HasSuffix(strings.ToLower(email), "@"+types.ServiceAccountEmailDomain) {
		return NewValidationFailedError("this email address cannot be used")
	}
	return nil
}
