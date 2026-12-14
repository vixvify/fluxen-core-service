package factories

import (
	"encoding/json/jsontext"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var QueueJob = factory.New(func(_ *factory.Faker) models.QueueJob {
	return models.QueueJob{
		Type:    "email.send",
		Payload: db.NewJSON(jsontext.Value(`{}`)),
		Status:  models.QueueJobPending,
	}
})
