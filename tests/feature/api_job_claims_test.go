package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

func TestWorkersClaimJobsByQueueTypeAndPriority(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/worker/claims", nil).AssertUnauthorized()
	registerAPIAccount(client, "workers@example.com")
	registerAPIAccount(client, "unrelated@example.com")
	owner := client.WithToken(loginAPIAccount(t, client, "workers@example.com"))
	other := client.WithToken(loginAPIAccount(t, client, "unrelated@example.com"))
	owner.PostJSON("/api/worker/claims", map[string]any{"worker_id": "worker-1", "types": []string{}}).
		AssertUnprocessable().AssertJSONCount("errors.types", 1)
	low := enqueueClaimJob(t, owner, "reports", "report.generate", 0)
	first := enqueueClaimJob(t, owner, "reports", "report.generate", 50)
	second := enqueueClaimJob(t, owner, "reports", "report.generate", 50)
	email := enqueueClaimJob(t, owner, "reports", "email.send", 100)
	defaultJob := enqueueClaimJob(t, owner, "", "report.generate", 100)
	other.PostJSON("/api/worker/claims", workerRequest("reports", "other", "report.generate")).AssertNoContent()

	claim := claimJob(t, owner, "reports", "worker-1", "report.generate", first.ID)
	claimJob(t, owner, "reports", "worker-2", "report.generate", second.ID)
	claimJob(t, owner, "reports", "worker-3", "report.generate", low.ID)
	owner.PostJSON("/api/worker/claims", workerRequest("reports", "worker-4", "report.generate")).AssertNoContent()
	claimJob(t, owner, "reports", "mailer", "email.send", email.ID)
	claimJob(t, owner, "", "default-worker", "report.generate", defaultJob.ID)
	owner.GetJSON("/api/jobs?status=running&queue=reports").AssertOK().AssertJSONCount("data", 4)
	owner.GetJSON("/api/queues").AssertOK().AssertJSONCount("data", 2).AssertJSONPath("meta.total", 2).
		AssertJSONPath("data.0.queue", "default").AssertJSONPath("data.0.running", 1).
		AssertJSONPath("data.1.queue", "reports").AssertJSONPath("data.1.running", 4)
	other.GetJSON("/api/queues").AssertOK().AssertJSONCount("data", 0)
	owner.PatchJSON(fmt.Sprintf("/api/jobs/%d", first.ID), map[string]int{"priority": 100}).AssertConflict()
	owner.DeleteJSON(fmt.Sprintf("/api/jobs/%d", first.ID)).AssertConflict()

	path := fmt.Sprintf("/api/worker/claims/%d/outcome", first.ID)
	other.PostJSON(path, map[string]string{"lease_token": claim.LeaseToken, "status": "completed"}).AssertNotFound()
	owner.PostJSON(path, map[string]string{"lease_token": "invalid", "status": "completed"}).AssertConflict()
	owner.PostJSON(path, map[string]any{
		"lease_token": claim.LeaseToken, "status": "completed", "result": map[string]int{"rows": 12},
	}).AssertOK().AssertJSONPath("data.status", "completed").AssertJSONPath("data.result.rows", 12).
		AssertJSONPath("data.worker_id", "worker-1").AssertJSONMissingPath("data.lease_digest")
	owner.PostJSON(path, map[string]string{"lease_token": claim.LeaseToken, "status": "completed"}).AssertConflict()
}

func TestWorkersCanRenewRecoverAndRetryJobLeases(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	registerAPIAccount(client, "leases@example.com")
	owner := client.WithToken(loginAPIAccount(t, client, "leases@example.com"))
	job := enqueueClaimJob(t, owner, "", "report.generate", 0)
	path := fmt.Sprintf("/api/worker/claims/%d", job.ID)
	first := claimJob(t, owner, "", "first", "report.generate", job.ID)

	client.Travel(50 * time.Second)
	owner.PatchJSON(path+"/lease", map[string]string{"lease_token": first.LeaseToken}).AssertOK().
		AssertJSONPath("data.attempts", 1)
	client.Travel(20 * time.Second)
	owner.PostJSON("/api/worker/claims", workerRequest("", "second", "report.generate")).AssertNoContent()
	client.Travel(40 * time.Second)
	second := claimJob(t, owner, "", "second", "report.generate", job.ID)
	if second.LeaseToken == first.LeaseToken || second.Job.Attempts != 2 {
		t.Fatal("an expired claim should issue a fresh lease on the next attempt")
	}
	owner.PatchJSON(path+"/lease", map[string]string{"lease_token": first.LeaseToken}).AssertConflict()
	owner.PostJSON(path+"/outcome", map[string]any{
		"lease_token": second.LeaseToken, "status": "failed", "retry": true, "error": "Temporary upstream error",
	}).AssertOK().AssertJSONPath("data.status", "pending").AssertJSONPath("data.last_error", "Temporary upstream error")
	third := claimJob(t, owner, "", "third", "report.generate", job.ID)
	if third.Job.Attempts != 3 {
		t.Fatalf("expected three attempts, got %d", third.Job.Attempts)
	}
	client.Travel(time.Minute)
	owner.PostJSON("/api/worker/claims", workerRequest("", "fourth", "report.generate")).AssertNoContent()
	owner.GetJSON(fmt.Sprintf("/api/jobs/%d", job.ID)).AssertOK().
		AssertJSONPath("data.status", "failed").AssertJSONPath("data.last_error", "The last worker lease expired.")
}

func enqueueClaimJob(t *testing.T, client *laraveltest.Client, queue, jobType string, priority int) models.QueueJob {
	t.Helper()
	body := map[string]any{"type": jobType, "priority": priority, "payload": map[string]any{}}
	if queue != "" {
		body["queue"] = queue
	}
	response := client.PostJSON("/api/jobs", body).AssertCreated().AssertJSONPath("data.status", "pending")
	return decodeAPIResponse[models.QueueJob](t, response.Body)
}

func workerRequest(queue, worker, jobType string) map[string]any {
	return map[string]any{"queue": queue, "worker_id": worker, "types": []string{jobType}}
}

func claimJob(t *testing.T, client *laraveltest.Client, queue, worker, jobType string, id int64) models.QueueJobClaim {
	t.Helper()
	response := client.PostJSON("/api/worker/claims", workerRequest(queue, worker, jobType)).AssertCreated().
		AssertHeader("Cache-Control", "no-store").AssertJSONPath("data.job.id", id).
		AssertJSONPath("data.job.status", "running").AssertJSONPath("data.job.worker_id", worker)
	return decodeAPIResponse[models.QueueJobClaim](t, response.Body)
}
