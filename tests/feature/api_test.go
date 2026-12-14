package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSONPath("success", true).AssertJSONPath("data.laravel", laravel.Version)
}

func TestAPIErrorsUseTheSharedEnvelope(t *testing.T) {
	client := tests.New(t)
	client.Get("/api/unknown").AssertNotFound().AssertJSONPath("success", false).
		AssertJSONPath("message", "Not Found").AssertJSONMissingPath("errors")
	client.GetJSON("/api/jobs").AssertUnauthorized().AssertJSONPath("success", false).
		AssertJSONMissingPath("data")
}
