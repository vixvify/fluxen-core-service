package feature_test

import (
	"encoding/json/v2"
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestQueueJobsAreManagedByTheirOwner(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/jobs").AssertUnauthorized()
	registerAPIAccount(client, "owner@example.com")
	registerAPIAccount(client, "other@example.com")
	owner := client.WithToken(loginAPIAccount(t, client, "owner@example.com"))
	other := client.WithToken(loginAPIAccount(t, client, "other@example.com"))

	owner.PostJSON("/api/jobs", map[string]any{"type": "email.send", "payload": []string{"invalid"}}).
		AssertUnprocessable().AssertJSONCount("errors.payload", 1)
	created := owner.PostJSON("/api/jobs", map[string]any{
		"type": "email.send", "payload": map[string]any{"message": "  hello  ", "tracking_id": int64(9007199254740993)},
		"status": "canceled",
	}).AssertCreated().AssertJSONPath("status", "pending")
	job := decodeAPIResponse[models.QueueJob](t, created.Body)
	path := fmt.Sprintf("/api/jobs/%d", job.ID)

	other.GetJSON("/api/jobs").AssertOK().AssertJSONCount("data", 0)
	other.GetJSON(path).AssertNotFound()
	other.PatchJSON(path, map[string]string{"type": "other.update"}).AssertNotFound()
	other.DeleteJSON(path).AssertNotFound()

	owner.GetJSON("/api/jobs").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", job.ID)
	storedResponse := owner.GetJSON(path).AssertOK().AssertJSONPath("payload.message", "  hello  ")
	stored := decodeAPIResponse[models.QueueJob](t, storedResponse.Body)
	var payload struct {
		TrackingID int64 `json:"tracking_id"`
	}
	if err := json.Unmarshal(stored.Payload.V, &payload); err != nil || payload.TrackingID != 9007199254740993 {
		t.Fatalf("stored payload %s lost the tracking ID: %v", stored.Payload.V, err)
	}
	owner.PatchJSON(path, map[string]any{"payload": nil}).AssertUnprocessable().
		AssertJSONCount("errors.payload", 1)
	owner.PatchJSON(path, map[string]any{"payload": map[string]string{"message": "changed"}}).
		AssertOK().AssertJSONPath("type", "email.send").AssertJSONPath("payload.message", "changed")
	owner.DeleteJSON(path).AssertNoContent()
	owner.DeleteJSON(path).AssertNoContent()
	owner.GetJSON(path).AssertOK().AssertJSONPath("status", "canceled")
	owner.PatchJSON(path, map[string]string{"type": "email.resend"}).AssertConflict()
	owner.GetJSON("/api/jobs?status=pending").AssertOK().AssertJSONCount("data", 0)
	owner.GetJSON("/api/jobs?status=canceled").AssertOK().AssertJSONCount("data", 1)
}

func TestQueueJobsListPaginatesNewestFirst(t *testing.T) {
	client := tests.New(t)
	registerAPIAccount(client, "pages@example.com")
	owner := client.WithToken(loginAPIAccount(t, client, "pages@example.com"))
	user := decodeAPIResponse[models.User](t, owner.GetJSON("/api/auth/me").AssertOK().Body)
	jobs, err := factories.QueueJob.CreateMany(client.Context(), 26, func(job *models.QueueJob) {
		job.UserID = user.ID
	})
	if err != nil {
		t.Fatal(err)
	}

	owner.GetJSON("/api/jobs").AssertOK().AssertJSONCount("data", 25).
		AssertJSONPath("data.0.id", jobs[25].ID).AssertJSONPath("total", 26)
	owner.GetJSON("/api/jobs?page=2").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", jobs[0].ID).AssertJSONPath("current_page", 2)
}
