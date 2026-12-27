package biz

import (
	"context"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

type SeedRepo interface {
	WithSeedTransaction(context.Context, func(SeedWriter) error) error
}

type SeedWriter interface {
	EnsureSystemRole(Role) (string, error)
	ReplaceGrants(string, []string) error
	EnsureAdministrator(User, string) error
}

func Seed(ctx context.Context, repo SeedRepo, email, password string) error {
	digest, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	admin := User{ID: id.String(), Email: NormalizeEmail(email), Name: "Administrator", PasswordDigest: digest, EmailVerified: true}
	return repo.WithSeedTransaction(ctx, func(tx SeedWriter) error {
		for _, name := range []string{DefaultRole, AdminRole} {
			roleID, err := uuid.NewV7()
			if err != nil {
				return err
			}
			existingID, err := tx.EnsureSystemRole(Role{ID: roleID.String(), Name: name, IsSystem: true})
			if err != nil {
				return err
			}
			if name == AdminRole {
				// The account comes first, as users are locked before roles.
				if err := tx.EnsureAdministrator(admin, existingID); err != nil {
					return err
				}
				return tx.ReplaceGrants(existingID, Permissions())
			}
		}
		return nil
	})
}
