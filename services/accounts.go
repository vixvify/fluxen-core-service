package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/models"
	"app/repositories"
)

const (
	tokenBytes    = 32
	tokenLifetime = 24 * time.Hour
)

type Accounts struct {
	repository repositories.Accounts
}

type AccessToken struct {
	Value     string
	ExpiresAt time.Time
}

func (a Accounts) Register(ctx context.Context, name, email, password string) (models.User, error) {
	passwordHash, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, fmt.Errorf("hash account password: %w", err)
	}
	user := models.User{Name: name, Email: strings.ToLower(email), Password: passwordHash}
	taken, err := a.repository.EmailExists(ctx, user.Email)
	if err != nil {
		return models.User{}, err
	}
	if !taken {
		err = a.repository.CreateUser(ctx, &user)
		taken = db.IsUniqueViolation(err)
	}
	if taken {
		return models.User{}, invalid("email", "The email has already been taken.")
	}
	return user, err
}

func (a Accounts) Login(ctx context.Context, email, password string) (AccessToken, error) {
	user, err := a.checkCredentials(ctx, email, password)
	if normalized := strings.ToLower(email); err == nil && user == nil && normalized != email {
		user, err = a.checkCredentials(ctx, normalized, password)
	}
	if err != nil {
		return AccessToken{}, err
	}
	if user == nil {
		return AccessToken{}, fail(ErrorUnauthorized, "The email or password is incorrect.")
	}

	var secret [tokenBytes]byte
	rand.Read(secret[:])
	token := AccessToken{
		Value:     base64.RawURLEncoding.EncodeToString(secret[:]),
		ExpiresAt: date.Now(ctx).UTC().Add(tokenLifetime),
	}
	if err := a.repository.StoreToken(ctx, user.ID, tokenDigest(token.Value), token.ExpiresAt); err != nil {
		return AccessToken{}, err
	}
	return token, nil
}

func (a Accounts) Logout(ctx context.Context, token string) error {
	return a.repository.DeleteToken(ctx, tokenDigest(token))
}

func (a Accounts) UserForToken(ctx context.Context, token string) (*models.User, error) {
	if len(token) != base64.RawURLEncoding.EncodedLen(tokenBytes) {
		return nil, nil
	}
	user, err := a.repository.FindUserByToken(ctx, tokenDigest(token), date.Now(ctx))
	if db.IsNotFound(err) {
		return nil, nil
	}
	return user, err
}

func (a Accounts) checkCredentials(ctx context.Context, email, password string) (*models.User, error) {
	user, err := a.repository.FindUserByEmail(ctx, email)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	var storedHash string
	if user != nil {
		storedHash = user.Password
	}
	hasher := hash.From(ctx)
	if !hasher.CheckLogin(password, storedHash) {
		return nil, nil
	}
	if hasher.NeedsRehash(storedHash) {
		newHash, err := hasher.Make(password)
		if err != nil {
			return nil, fmt.Errorf("rehash account password: %w", err)
		}
		if err := a.repository.UpdatePassword(ctx, user.ID, storedHash, newHash); err != nil {
			return nil, err
		}
	}
	return user, nil
}

func tokenDigest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
