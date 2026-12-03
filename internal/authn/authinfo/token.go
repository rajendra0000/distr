package authinfo

import (
	"context"
	"errors"
	"fmt"

	"github.com/distr-sh/distr/internal/authkey"
	"github.com/distr-sh/distr/internal/authn"
	"github.com/distr-sh/distr/internal/db"
	"github.com/distr-sh/distr/internal/distrerr"
)

func FromAuthKey(ctx context.Context, token authkey.Token) (AuthInfo, error) {
	at, err := db.AuthenticateAccessToken(ctx, token)
	if err != nil {
		if errors.Is(err, distrerr.ErrNotFound) {
			err = fmt.Errorf("%w: %w", authn.ErrBadAuthentication, err)
		}
		return nil, err
	}

	role := at.EffectiveUserRole()
	if at.ServiceAccount != nil {
		// A service-account token carries the service account's ID where a user token carries the
		// user's ID. DbAuthenticator recognizes it by the missing membership and loads the service
		// account instead.
		return &SimpleAuthInfo{
			userID:         at.ServiceAccount.ID,
			organizationID: &at.OrganizationID,
			emailVerified:  true,
			isAccessToken:  true,
			userRole:       &role,
			rawToken:       token,
		}, nil
	}
	return &SimpleAuthInfo{
		userID:                 at.UserAccount.ID,
		userEmail:              at.UserAccount.Email,
		emailVerified:          at.UserAccount.EmailVerifiedAt != nil,
		organizationID:         &at.OrganizationID,
		customerOrganizationID: at.CustomerOrganizationID,
		isAccessToken:          true,
		userRole:               &role,
		rawToken:               token,
	}, nil
}

func AuthKeyAuthenticator() authn.Authenticator[authkey.Token, AuthInfo] {
	return authn.AuthenticatorFunc[authkey.Token, AuthInfo](FromAuthKey)
}
