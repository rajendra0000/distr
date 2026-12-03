package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/distr-sh/distr/api"
	"github.com/distr-sh/distr/internal/auth"
	"github.com/distr-sh/distr/internal/authkey"
	"github.com/distr-sh/distr/internal/db"
	"github.com/distr-sh/distr/internal/distrerr"
	"github.com/distr-sh/distr/internal/mapping"
	"github.com/distr-sh/distr/internal/middleware"
	"github.com/distr-sh/distr/internal/respond"
	"github.com/distr-sh/distr/internal/types"
	"github.com/google/uuid"
	"github.com/oaswrap/spec/adapter/chiopenapi"
	"github.com/oaswrap/spec/option"
)

const serviceAccountTokenRoleExceedsMessage = "token role cannot exceed the service account's role"

func ServiceAccountsRouter(r chiopenapi.Router) {
	r.WithOptions(option.GroupTags("Service Accounts"))
	r.Use(middleware.RequireVendor, middleware.RequireOrgAndRole)
	// Service accounts may not create or manage other service accounts: their tokens are CI
	// credentials that must not outlive their own revocation by minting successors.
	adminMutations := []func(http.Handler) http.Handler{
		middleware.RequireAdmin, middleware.BlockSuperAdmin, middleware.RequireNonServiceAccount,
	}
	r.Get("/", respond.Handler(getServiceAccountsHandler)).
		With(option.Description("List all service accounts")).
		With(option.Response(http.StatusOK, []types.ServiceAccount{}))
	r.With(adminMutations...).
		Post("/", respond.Handler(createServiceAccountHandler)).
		With(option.Description("Create a new service account")).
		With(option.Request(api.CreateServiceAccountRequest{})).
		With(option.Response(http.StatusCreated, types.ServiceAccount{}))
	r.Route("/{serviceAccountId}", func(r chiopenapi.Router) {
		type ServiceAccountRequest struct {
			ServiceAccountId string `json:"-" path:"serviceAccountId"`
		}
		r.Get("/", respond.Handler(getServiceAccountHandler)).
			With(option.Description("Get a service account")).
			With(option.Request(ServiceAccountRequest{})).
			With(option.Response(http.StatusOK, types.ServiceAccount{}))
		r.With(adminMutations...).
			Put("/", respond.Handler(updateServiceAccountHandler)).
			With(option.Description("Update a service account")).
			With(option.Request(api.UpdateServiceAccountRequest{})).
			With(option.Response(http.StatusOK, types.ServiceAccount{}))
		r.With(adminMutations...).
			Delete("/", respond.Handler(deleteServiceAccountHandler)).
			With(option.Description("Delete a service account")).
			With(option.Request(ServiceAccountRequest{}))
		r.Route("/access-tokens", func(r chiopenapi.Router) {
			r.Get("/", respond.Handler(getServiceAccountAccessTokensHandler)).
				With(option.Description("List the access tokens of a service account")).
				With(option.Request(ServiceAccountRequest{})).
				With(option.Response(http.StatusOK, []api.AccessToken{}))
			r.With(adminMutations...).
				Post("/", respond.Handler(createServiceAccountAccessTokenHandler)).
				With(option.Description("Create an access token for a service account")).
				With(option.Request(api.CreateAccessTokenRequest{})).
				With(option.Response(http.StatusCreated, api.AccessTokenWithKey{}))
			r.With(adminMutations...).
				Delete("/{accessTokenId}", respond.Handler(deleteServiceAccountAccessTokenHandler)).
				With(option.Description("Delete an access token of a service account")).
				With(option.Request(struct {
					ServiceAccountRequest
					AccessTokenId string `json:"-" path:"accessTokenId"`
				}{}))
		})
	})
}

func getServiceAccountsHandler(r *http.Request) (respond.Responder, error) {
	ctx := r.Context()
	auth := auth.Authentication.Require(ctx)
	if accounts, err := db.GetServiceAccountsByOrgID(ctx, *auth.CurrentOrgID()); err != nil {
		return nil, fmt.Errorf("error getting service accounts: %w", err)
	} else {
		return respond.JSON(accounts), nil
	}
}

func createServiceAccountHandler(r *http.Request) (respond.Responder, error) {
	ctx := r.Context()
	auth := auth.Authentication.Require(ctx)
	if request, resp := decodeJSON[api.CreateServiceAccountRequest](r); resp != nil {
		return resp, nil
	} else if err := request.Validate(); err != nil {
		return respond.BadRequest(err.Error()), nil
	} else {
		userID := auth.CurrentUserID()
		sa := types.ServiceAccount{
			OrganizationID:         *auth.CurrentOrgID(),
			Name:                   request.Name,
			Description:            request.Description,
			UserRole:               request.UserRole,
			CreatedByUserAccountID: &userID,
		}
		if err := db.CreateServiceAccount(ctx, &sa); errors.Is(err, distrerr.ErrConflict) {
			return respond.BadRequest("a service account with this name already exists"), nil
		} else if err != nil {
			return nil, fmt.Errorf("error creating service account: %w", err)
		} else {
			return respond.JSON(sa).WithStatus(http.StatusCreated), nil
		}
	}
}

func requireServiceAccount(r *http.Request) (*types.ServiceAccount, respond.Responder, error) {
	ctx := r.Context()
	auth := auth.Authentication.Require(ctx)
	if id, err := uuid.Parse(r.PathValue("serviceAccountId")); err != nil {
		return nil, serviceAccountNotFound, nil
	} else if sa, err := db.GetServiceAccountByID(ctx, id, *auth.CurrentOrgID()); errors.Is(err, distrerr.ErrNotFound) {
		return nil, serviceAccountNotFound, nil
	} else if err != nil {
		return nil, nil, fmt.Errorf("error getting service account: %w", err)
	} else {
		return sa, nil, nil
	}
}

func getServiceAccountHandler(r *http.Request) (respond.Responder, error) {
	if sa, resp, err := requireServiceAccount(r); resp != nil || err != nil {
		return resp, err
	} else {
		return respond.JSON(*sa), nil
	}
}

func updateServiceAccountHandler(r *http.Request) (respond.Responder, error) {
	ctx := r.Context()
	if request, resp := decodeJSON[api.UpdateServiceAccountRequest](r); resp != nil {
		return resp, nil
	} else if err := request.Validate(); err != nil {
		return respond.BadRequest(err.Error()), nil
	} else if sa, resp, err := requireServiceAccount(r); resp != nil || err != nil {
		return resp, err
	} else {
		sa.Name = request.Name
		sa.Description = request.Description
		sa.UserRole = request.UserRole
		if err := db.UpdateServiceAccount(ctx, sa); errors.Is(err, distrerr.ErrConflict) {
			return respond.BadRequest("a service account with this name already exists"), nil
		} else if err != nil {
			return nil, fmt.Errorf("error updating service account: %w", err)
		} else {
			return respond.JSON(*sa), nil
		}
	}
}

func deleteServiceAccountHandler(r *http.Request) (respond.Responder, error) {
	ctx := r.Context()
	auth := auth.Authentication.Require(ctx)
	if id, err := uuid.Parse(r.PathValue("serviceAccountId")); err != nil {
		return serviceAccountNotFound, nil
	} else if err := db.DeleteServiceAccount(ctx, id, *auth.CurrentOrgID()); errors.Is(err, distrerr.ErrNotFound) {
		return serviceAccountNotFound, nil
	} else if err != nil {
		return nil, fmt.Errorf("error deleting service account: %w", err)
	} else {
		return respond.NoContent(), nil
	}
}

func getServiceAccountAccessTokensHandler(r *http.Request) (respond.Responder, error) {
	ctx := r.Context()
	if sa, resp, err := requireServiceAccount(r); resp != nil || err != nil {
		return resp, err
	} else if tokens, err := db.GetAccessTokensForServiceAccount(ctx, sa.ID, sa.OrganizationID); err != nil {
		return nil, fmt.Errorf("error getting tokens: %w", err)
	} else {
		return respond.JSON(mapping.List(tokens, mapping.AccessTokenToAPI)), nil
	}
}

func createServiceAccountAccessTokenHandler(r *http.Request) (respond.Responder, error) {
	ctx := r.Context()
	if request, resp := decodeJSON[api.CreateAccessTokenRequest](r); resp != nil {
		return resp, nil
	} else if err := request.Validate(); err != nil {
		return respond.BadRequest(err.Error()), nil
	} else if sa, resp, err := requireServiceAccount(r); resp != nil || err != nil {
		return resp, err
	} else if newToken, err := authkey.NewToken(); err != nil {
		return nil, fmt.Errorf("error creating token: %w", err)
	} else {
		role := sa.UserRole
		if request.UserRole != nil {
			if request.UserRole.GreaterThan(sa.UserRole) {
				return respond.BadRequest(serviceAccountTokenRoleExceedsMessage), nil
			}
			role = *request.UserRole
		}
		rolePtr := role
		token := types.AccessToken{
			Label:            request.Label,
			ServiceAccountID: &sa.ID,
			Key:              newToken.Key(),
			Secret1: &types.AccessTokenSecret{
				Hash:      newToken.Secret().Hash(),
				ExpiresAt: request.ExpiresAt,
			},
			OrganizationID: sa.OrganizationID,
			UserRole:       &rolePtr,
		}
		if err := db.CreateAccessToken(ctx, &token); err != nil {
			return nil, fmt.Errorf("error creating token: %w", err)
		} else {
			return respond.JSON(mapping.AccessTokenToAPI(token).WithKey(newToken.Serialize())).
				WithStatus(http.StatusCreated), nil
		}
	}
}

func deleteServiceAccountAccessTokenHandler(r *http.Request) (respond.Responder, error) {
	ctx := r.Context()
	if sa, resp, err := requireServiceAccount(r); resp != nil || err != nil {
		return resp, err
	} else if tokenID, err := uuid.Parse(r.PathValue("accessTokenId")); err != nil {
		return accessTokenNotFound, nil
	} else if err := db.DeleteServiceAccountAccessToken(ctx, tokenID, sa.ID); errors.Is(err, distrerr.ErrNotFound) {
		return accessTokenNotFound, nil
	} else if err != nil {
		return nil, fmt.Errorf("error deleting token: %w", err)
	} else {
		return respond.NoContent(), nil
	}
}
