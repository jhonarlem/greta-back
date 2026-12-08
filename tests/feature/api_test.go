package feature_test

import (
	"testing"
	"time"

	"app/tests"
)

func TestTheAPIVersionEndpointReportsTheApplicationStatus(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/version").
		AssertOK().
		AssertJSON(map[string]string{
			"status":      "success",
			"app_name":    "Greta Veterinaria API",
			"version":     "0.1.0",
			"environment": "testing",
		}).
		AssertJSONPathWhere("timestamp", func(value string) bool {
			parsed, err := time.Parse(time.RFC3339, value)
			if err != nil {
				return false
			}

			_, offset := parsed.Zone()

			return offset == -5*60*60
		})
}
