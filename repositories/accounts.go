package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrEmailTaken = errors.New("email already taken")

type Accounts struct{}

func (Accounts) CreateUser(ctx context.Context, user *models.User) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		exists, err := model.Query[models.User]().WhereRaw("lower(email) = ?", user.Email).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			return ErrEmailTaken
		}
		return model.Create(ctx, user)
	})
	if db.IsUniqueViolation(err) {
		return ErrEmailTaken
	}
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}
	return nil
}

func (Accounts) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(db.Writer(ctx))
	return foundUser(user, err)
}

func (Accounts) UpdatePassword(ctx context.Context, userID int64, oldHash, newHash string) error {
	_, err := model.Query[models.User]().WhereEq("id", userID).WhereEq("password", oldHash).
		Update(ctx, db.Values{"password": newHash})
	if err != nil {
		return fmt.Errorf("update password hash: %w", err)
	}
	return nil
}

func (Accounts) StoreToken(ctx context.Context, userID int64, digest string, expiresAt time.Time) error {
	if err := db.Table("api_tokens").Insert(ctx, db.Values{
		"digest": digest, "user_id": userID, "expires_at": expiresAt,
	}); err != nil {
		return fmt.Errorf("store API token: %w", err)
	}
	return nil
}

func (Accounts) FindUserByToken(ctx context.Context, digest string, validAt time.Time) (*models.User, error) {
	ctx = db.Writer(ctx)
	var userID int64
	err := db.Table("api_tokens").Select("user_id").WhereEq("digest", digest).
		WhereGt("expires_at", validAt).FirstInto(ctx, &userID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find API token: %w", err)
	}
	user, err := model.Find[models.User](ctx, userID)
	return foundUser(user, err)
}

func (Accounts) DeleteToken(ctx context.Context, digest string) error {
	if _, err := db.Table("api_tokens").WhereEq("digest", digest).Delete(ctx); err != nil {
		return fmt.Errorf("delete API token: %w", err)
	}
	return nil
}

func foundUser(user models.User, err error) (*models.User, error) {
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find account: %w", err)
	}
	return &user, nil
}
