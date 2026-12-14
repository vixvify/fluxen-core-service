package repositories

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Accounts struct{}

func (Accounts) EmailExists(ctx context.Context, email string) (bool, error) {
	return model.Query[models.User]().WhereRaw("lower(email) = ?", email).Exists(db.Writer(ctx))
}

func (Accounts) CreateUser(ctx context.Context, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, user)
	})
}

func (Accounts) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (Accounts) UpdatePassword(ctx context.Context, userID int64, oldHash, newHash string) error {
	_, err := model.Query[models.User]().WhereEq("id", userID).WhereEq("password", oldHash).
		Update(ctx, db.Values{"password": newHash})
	return err
}

func (Accounts) StoreToken(ctx context.Context, userID int64, digest string, expiresAt time.Time) error {
	return db.Table("api_tokens").Insert(ctx, db.Values{
		"digest": digest, "user_id": userID, "expires_at": expiresAt,
	})
}

func (Accounts) FindUserByToken(ctx context.Context, digest string, validAt time.Time) (*models.User, error) {
	ctx = db.Writer(ctx)
	var userID int64
	err := db.Table("api_tokens").Select("user_id").WhereEq("digest", digest).
		WhereGt("expires_at", validAt).FirstInto(ctx, &userID)
	if err != nil {
		return nil, err
	}
	user, err := model.Find[models.User](ctx, userID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (Accounts) DeleteToken(ctx context.Context, digest string) error {
	_, err := db.Table("api_tokens").WhereEq("digest", digest).Delete(ctx)
	return err
}
