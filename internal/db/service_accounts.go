package db

import (
	"context"
	"errors"
	"fmt"

	internalctx "github.com/distr-sh/distr/internal/context"
	"github.com/distr-sh/distr/internal/distrerr"
	"github.com/distr-sh/distr/internal/types"
	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const serviceAccountOutputExpr = `
	sa.id, sa.created_at, sa.organization_id, sa.name, sa.description, sa.user_role,
	sa.created_by_user_account_id, sa.user_account_id
`

// conflictOnUniqueViolation maps a Postgres unique-violation error to ErrConflict. pgx reports
// constraint violations from the row iteration, not from Query, so every error return has to go
// through this.
func conflictOnUniqueViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return distrerr.ErrConflict
	}
	return err
}

// CreateServiceAccount creates the service account together with its backing user account: a real
// UserAccount row without password and without organization membership, so created_by references
// resolve to it while it cannot log in, appears in no user list and counts for no billing seat.
func CreateServiceAccount(ctx context.Context, sa *types.ServiceAccount) error {
	db := internalctx.GetDb(ctx)
	rows, err := db.Query(
		ctx,
		`WITH backing AS (
			INSERT INTO UserAccount (email, name, email_verified_at, kind)
			VALUES (@backingEmail, @name, now(), 'service_account')
			RETURNING id
		)
		INSERT INTO ServiceAccount AS sa (organization_id, name, description, user_role,
			created_by_user_account_id, user_account_id)
		SELECT @orgId, @name, @description, @userRole, @createdBy, backing.id FROM backing
		RETURNING `+serviceAccountOutputExpr,
		pgx.NamedArgs{
			"orgId":        sa.OrganizationID,
			"name":         sa.Name,
			"description":  sa.Description,
			"userRole":     sa.UserRole,
			"createdBy":    sa.CreatedByUserAccountID,
			"backingEmail": "sa-" + uuid.NewString() + "@" + types.ServiceAccountEmailDomain,
		},
	)
	if err != nil {
		return fmt.Errorf("could not create service account: %w", conflictOnUniqueViolation(err))
	}
	if result, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[types.ServiceAccount]); err != nil {
		return fmt.Errorf("could not create service account: %w", conflictOnUniqueViolation(err))
	} else {
		*sa = result
		return nil
	}
}

func GetServiceAccountsByOrgID(ctx context.Context, orgID uuid.UUID) ([]types.ServiceAccount, error) {
	db := internalctx.GetDb(ctx)
	rows, err := db.Query(
		ctx,
		`SELECT `+serviceAccountOutputExpr+` FROM ServiceAccount sa
		WHERE sa.organization_id = @orgId ORDER BY sa.created_at`,
		pgx.NamedArgs{"orgId": orgID},
	)
	if err != nil {
		return nil, fmt.Errorf("error querying service accounts: %w", err)
	}
	if result, err := pgx.CollectRows(rows, pgx.RowToStructByName[types.ServiceAccount]); err != nil {
		return nil, fmt.Errorf("could not get service accounts: %w", err)
	} else {
		return result, nil
	}
}

func GetServiceAccountByID(ctx context.Context, id, orgID uuid.UUID) (*types.ServiceAccount, error) {
	db := internalctx.GetDb(ctx)
	rows, err := db.Query(
		ctx,
		`SELECT `+serviceAccountOutputExpr+` FROM ServiceAccount sa
		WHERE sa.id = @id AND sa.organization_id = @orgId`,
		pgx.NamedArgs{"id": id, "orgId": orgID},
	)
	if err != nil {
		return nil, fmt.Errorf("error querying service account: %w", err)
	}
	if result, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[types.ServiceAccount]); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = distrerr.ErrNotFound
		}
		return nil, fmt.Errorf("could not get service account: %w", err)
	} else {
		return &result, nil
	}
}

// UpdateServiceAccount updates the service account and renames its backing user account, so the
// activity feed shows the new name.
func UpdateServiceAccount(ctx context.Context, sa *types.ServiceAccount) error {
	return RunTx(ctx, func(ctx context.Context) error {
		db := internalctx.GetDb(ctx)
		rows, err := db.Query(
			ctx,
			`UPDATE ServiceAccount AS sa
			SET name = @name, description = @description, user_role = @userRole
			WHERE sa.id = @id AND sa.organization_id = @orgId
			RETURNING `+serviceAccountOutputExpr,
			pgx.NamedArgs{
				"id":          sa.ID,
				"orgId":       sa.OrganizationID,
				"name":        sa.Name,
				"description": sa.Description,
				"userRole":    sa.UserRole,
			},
		)
		if err != nil {
			return fmt.Errorf("could not update service account: %w", conflictOnUniqueViolation(err))
		}
		if result, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[types.ServiceAccount]); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("could not update service account: %w", distrerr.ErrNotFound)
			}
			return fmt.Errorf("could not update service account: %w", conflictOnUniqueViolation(err))
		} else if _, err := db.Exec(
			ctx,
			"UPDATE UserAccount SET name = @name WHERE id = @userAccountId",
			pgx.NamedArgs{"name": result.Name, "userAccountId": result.UserAccountID},
		); err != nil {
			return fmt.Errorf("could not update service account backing user: %w", err)
		} else {
			*sa = result
			return nil
		}
	})
}

// DeleteServiceAccount removes the service account. Its access tokens are removed by the ON DELETE
// CASCADE on their service_account_id. The backing user account stays: the created_by columns of
// what the service account did set null, cascade or block when a user account is deleted, so
// removing it would silently rewrite or destroy that history. The activity feed keeps showing the
// service account's name, flagged as deleted, exactly like the membership-less user it always was.
func DeleteServiceAccount(ctx context.Context, id, orgID uuid.UUID) error {
	db := internalctx.GetDb(ctx)
	if cmd, err := db.Exec(
		ctx,
		"DELETE FROM ServiceAccount WHERE id = @id AND organization_id = @orgId",
		pgx.NamedArgs{"id": id, "orgId": orgID},
	); err != nil {
		return fmt.Errorf("could not delete service account: %w", err)
	} else if cmd.RowsAffected() == 0 {
		return fmt.Errorf("could not delete service account: %w", distrerr.ErrNotFound)
	}
	return nil
}

func GetAccessTokensForServiceAccount(
	ctx context.Context,
	serviceAccountID, orgID uuid.UUID,
) ([]types.AccessToken, error) {
	db := internalctx.GetDb(ctx)
	rows, err := db.Query(
		ctx,
		`SELECT `+accessTokenOutputExpr+` FROM AccessToken tok
		WHERE tok.service_account_id = @serviceAccountId AND tok.organization_id = @orgId`,
		pgx.NamedArgs{"serviceAccountId": serviceAccountID, "orgId": orgID},
	)
	if err != nil {
		return nil, fmt.Errorf("error querying access tokens: %w", err)
	}
	if result, err := pgx.CollectRows(rows, pgx.RowToStructByName[types.AccessToken]); err != nil {
		return nil, fmt.Errorf("could not get tokens: %w", err)
	} else {
		return result, nil
	}
}

func DeleteServiceAccountAccessToken(ctx context.Context, id, serviceAccountID uuid.UUID) error {
	db := internalctx.GetDb(ctx)
	if cmd, err := db.Exec(
		ctx,
		"DELETE FROM AccessToken WHERE id = @id AND service_account_id = @serviceAccountId",
		pgx.NamedArgs{"id": id, "serviceAccountId": serviceAccountID},
	); err != nil {
		return fmt.Errorf("could not delete token: %w", err)
	} else if cmd.RowsAffected() == 0 {
		return fmt.Errorf("could not delete token: %w", distrerr.ErrNotFound)
	}
	return nil
}
