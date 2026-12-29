package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/drzero42/nexorious/internal/enum"
	"github.com/drzero42/nexorious/internal/usergame"
)

var statusUpdateKeys = map[string]bool{
	"completion_type":   true,
	"completion_status": true,
	"completed_at":      true,
	"mastery":           true,
	"retired":           true,
	"retired_at":        true,
}

func readStatusFields(body map[string]any) (usergame.StatusFields, error) {
	var fields usergame.StatusFields
	for key, value := range body {
		if !statusUpdateKeys[key] {
			continue
		}
		var invalid bool
		switch key {
		case "completion_type":
			raw, ok := value.(string)
			kind := enum.CompletionType(raw)
			invalid = !ok || !kind.Valid()
			fields.CompletionType = &kind
		case "completion_status":
			raw, ok := value.(string)
			status := enum.CompletionStatus(raw)
			invalid = !ok || !status.Valid()
			fields.CompletionStatus = &status
		case "mastery":
			fields.ClearMastery = value == nil
			if value != nil {
				raw, ok := value.(string)
				mastery := enum.Mastery(raw)
				invalid = !ok || !mastery.Valid()
				fields.Mastery = &mastery
			}
		case "retired":
			retired, ok := value.(bool)
			invalid = !ok
			fields.Retired = &retired
		case "completed_at", "retired_at":
			var date *time.Time
			if value != nil {
				raw, ok := value.(string)
				parsed, err := time.Parse(time.RFC3339, raw)
				invalid = !ok || err != nil
				utc := parsed.UTC()
				date = &utc
			}
			if key == "completed_at" {
				fields.CompletedAt = date
				fields.ClearCompletedAt = value == nil
			} else {
				fields.RetiredAt = date
				fields.ClearRetiredAt = value == nil
			}
		}
		if invalid {
			return usergame.StatusFields{}, echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("invalid %s", key))
		}
	}
	return fields, nil
}
