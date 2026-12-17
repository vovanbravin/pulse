package models

import (
	"fmt"
	"time"
	"uuid"
)


type ScheduledTask struct {
	CheckId   uuid.UUID `json:"check_id"`
	ServiceId int64     `json:"service_id"`
	URL       string    `json:"url"`
	TimeoutSeconds int `json:"timeout_seconds"`
}

type TaskResult struct {
	CheckID   uuid.UUID `json:"check_id"`
	ServiceID int64     `json:"service_id"`
	Status    int       `json:"status"`
	Error     string    `json:"error"`
	LatencyMs int64     `json:"latency_ms"`
	CheckedAt time.Time `json:"checked_at"`
}

func (r TaskResult) IsAvailable() bool {
	return r.Error == "" && r.Status >= 200 && r.Status < 300
}

func (r TaskResult) FailureReason() string {
    if r.Error != "" {
        return r.Error
    }

    if !r.IsAvailable() {
        return fmt.Sprintf("HTTP %d", r.Status)
    }

    return ""
}