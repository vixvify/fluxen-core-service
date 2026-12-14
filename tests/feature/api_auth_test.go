package feature_test

import (
	"encoding/json/v2"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/tests"
)

const testPassword = "a test password for the API"

func TestAPIAccountCanRegisterLoginAndRevokeOnlyTheCurrentToken(t *testing.T) {
	client := tests.New(t)
	credentials := map[string]string{"name": "Example User", "email": "Taylor@example.com", "password": "short"}
	client.PostJSON("/api/auth/register", credentials).AssertUnprocessable().
		AssertJSONPath("success", false).AssertJSONCount("errors.password", 1)
	credentials["password"] = testPassword
	client.PostJSON("/api/auth/register", credentials).AssertCreated().
		AssertJSONPath("success", true).AssertJSONPath("data.email", "taylor@example.com").
		AssertJSONMissingPath("data.password")
	client.PostJSON("/api/auth/register", credentials).AssertUnprocessable().
		AssertJSONCount("errors.email", 1)

	for _, email := range []string{credentials["email"], "missing@example.com"} {
		client.PostJSON("/api/auth/login", map[string]string{"email": email, "password": "incorrect"}).
			AssertUnauthorized().AssertJSONPath("success", false).AssertJSONPath("message", "The email or password is incorrect.")
	}
	client.GetJSON("/api/auth/me").AssertUnauthorized()

	first := client.WithToken(loginAPIAccount(t, client, credentials["email"]))
	second := client.WithToken(loginAPIAccount(t, client, credentials["email"]))
	first.GetJSON("/api/auth/me").AssertOK().AssertJSONPath("data.name", credentials["name"]).
		AssertJSONMissingPath("data.password")
	first.PostJSON("/api/auth/logout", nil).AssertNoContent()
	first.GetJSON("/api/auth/me").AssertUnauthorized()
	second.GetJSON("/api/auth/me").AssertOK()
}

func TestAPIAccountTokenExpires(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	registerAPIAccount(client, "expiry@example.com")
	signedIn := client.WithToken(loginAPIAccount(t, client, "expiry@example.com"))
	client.Travel(24*time.Hour - time.Second)
	signedIn.GetJSON("/api/auth/me").AssertOK()
	client.Travel(time.Second)
	signedIn.GetJSON("/api/auth/me").AssertUnauthorized()
}

func registerAPIAccount(client *laraveltest.Client, email string) {
	client.PostJSON("/api/auth/register", map[string]string{
		"name": "Queue API User", "email": email, "password": testPassword,
	}).AssertCreated()
}

func loginAPIAccount(t *testing.T, client *laraveltest.Client, email string) string {
	t.Helper()
	response := client.PostJSON("/api/auth/login", map[string]string{"email": email, "password": testPassword}).
		AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONPath("data.token_type", "Bearer")
	return decodeAPIResponse[struct {
		AccessToken string `json:"access_token"`
	}](t, response.Body).AccessToken
}

func decodeAPIResponse[T any](t *testing.T, body string) T {
	t.Helper()
	var decoded struct {
		Success bool `json:"success"`
		Data    T    `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatalf("decode API response: %v", err)
	}
	if !decoded.Success {
		t.Fatal("expected an API success envelope")
	}
	return decoded.Data
}
