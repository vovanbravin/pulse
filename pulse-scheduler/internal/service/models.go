package service

import (
	"time"
	"uuid"
)

type Task struct {
	CheckId   uuid.UUID `json:"check_id"`
	ServiceId int64     `json:"service_id"`
	URL       string    `json:"url"`
	TimeoutSeconds int `json:"timeout_seconds"`
}

type TaskResult struct {
	CheckId   uuid.UUID `json:"check_id"`
	ServiceId int64	`json:"service_id"`
	Status    int `json:"status"`
	Error     string `json:"error"`
	LatencyMs     int64 `json:"latency_ms"`
	CheckedAt time.Time `json:"checked_at"`
}