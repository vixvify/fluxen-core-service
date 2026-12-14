package feature_test

import (
	"testing"

	"app/tests"
)

func TestDashboardRoutes(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertRedirect("/dashboard")

	pages := []struct{ path, section string }{
		{"/dashboard", "overview"},
		{"/dashboard/jobs", "jobs"},
		{"/dashboard/queues", "queues"},
		{"/dashboard/workers", "workers"},
		{"/dashboard/scheduled-jobs", "scheduled"},
		{"/dashboard/projects", "projects"},
		{"/dashboard/api-keys", "keys"},
		{"/dashboard/playground", "playground"},
	}
	for _, page := range pages {
		client.Get(page.path).AssertOK().AssertInertia("Dashboard").AssertProp("section", page.section)
	}
	client.Get("/dashboard/jobs/42").AssertOK().AssertInertia("Dashboard").
		AssertProp("section", "job").AssertProp("jobId", "42")
	client.Get("/dashboard/jobs/invalid").AssertNotFound()
}
