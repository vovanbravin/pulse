package service

import (
	"time"
	"uuid"
)

type Task struct {
	CheckId   uuid.UUID `json:"check_id"`
	ServiceId int       `json:"service_id"`
	URL       string    `json:"url"`
	Timeout   int       `json:"timeout_seconds"`
}

type TaskResult struct {
	CheckId   uuid.UUID `json:"check_id"`
	ServiceId int       `json:"service_id"`
	Status    int       `json:"status"`
	Error     string    `json:"error"`
	LatencyMs int       `json:"latency_ms"`
	CheckedAt time.Time `json:"checked_at"`
}
