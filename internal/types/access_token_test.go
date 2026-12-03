package types

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestEffectiveUserRole(t *testing.T) {
	g := NewWithT(t)

	mk := func(tokenRole *UserRole, orgRole UserRole) AccessTokenWithOwner {
		return AccessTokenWithOwner{
			AccessToken: AccessToken{UserRole: tokenRole},
			UserRole:    orgRole,
		}
	}

	// Explicit PAT role caps the org role.
	g.Expect(mk(new(UserRoleReadOnly), UserRoleAdmin).EffectiveUserRole()).
		To(Equal(UserRoleReadOnly))
	g.Expect(mk(new(UserRoleReadWrite), UserRoleAdmin).EffectiveUserRole()).
		To(Equal(UserRoleReadWrite))

	// PAT role above org role is clamped to org role (e.g. user demoted after PAT issued).
	g.Expect(mk(new(UserRoleAdmin), UserRoleReadOnly).EffectiveUserRole()).
		To(Equal(UserRoleReadOnly))

	// No PAT role → inherit org role (legacy behavior for pre-migration tokens).
	g.Expect(mk(nil, UserRoleAdmin).EffectiveUserRole()).To(Equal(UserRoleAdmin))
	g.Expect(mk(nil, UserRoleReadOnly).EffectiveUserRole()).To(Equal(UserRoleReadOnly))

	// Equal roles return the role unchanged.
	g.Expect(mk(new(UserRoleReadWrite), UserRoleReadWrite).EffectiveUserRole()).
		To(Equal(UserRoleReadWrite))
}

func TestAccessTokenRoleAllowed(t *testing.T) {
	g := NewWithT(t)

	// A caller may issue a token up to their own role, but not beyond it.
	g.Expect(AccessTokenRoleAllowed(new(UserRoleAdmin), new(UserRoleAdmin), UserRoleAdmin)).To(BeTrue())
	g.Expect(AccessTokenRoleAllowed(new(UserRoleReadOnly), new(UserRoleReadWrite), UserRoleAdmin)).To(BeTrue())
	g.Expect(AccessTokenRoleAllowed(new(UserRoleAdmin), new(UserRoleReadWrite), UserRoleAdmin)).To(BeFalse())

	// A token without an explicit role acts under the role its owner has in the organization, so a
	// caller below that role cannot create one.
	g.Expect(AccessTokenRoleAllowed(nil, new(UserRoleReadOnly), UserRoleAdmin)).To(BeFalse())
	g.Expect(AccessTokenRoleAllowed(nil, new(UserRoleAdmin), UserRoleAdmin)).To(BeTrue())

	// A caller whose own role is unknown gets nothing.
	g.Expect(AccessTokenRoleAllowed(new(UserRoleReadOnly), nil, UserRoleReadOnly)).To(BeFalse())
}

func TestEffectiveUserRoleServiceAccount(t *testing.T) {
	g := NewWithT(t)

	mk := func(tokenRole *UserRole, serviceAccountRole UserRole) AccessTokenWithOwner {
		return AccessTokenWithOwner{
			AccessToken:    AccessToken{UserRole: tokenRole},
			ServiceAccount: &ServiceAccount{Name: "ci-bot"},
			UserRole:       serviceAccountRole,
		}
	}

	// A token with no explicit role acts under the service account's current role.
	g.Expect(mk(nil, UserRoleReadWrite).EffectiveUserRole()).To(Equal(UserRoleReadWrite))

	// An explicit token role below the service account's role is kept.
	g.Expect(mk(new(UserRoleReadOnly), UserRoleReadWrite).EffectiveUserRole()).To(Equal(UserRoleReadOnly))

	// Demoting the service account lowers the effective role of its existing tokens.
	g.Expect(mk(new(UserRoleReadWrite), UserRoleReadOnly).EffectiveUserRole()).To(Equal(UserRoleReadOnly))
}
