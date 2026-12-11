package repository

import (
	"time"
	"uuid"
)

type DueCheck struct {
	ServiceId       int64
	URL             string
	IntervalSeconds int
	TimeoutSeconds int
	NextCheckAt     time.Time
}

type Check struct {
	ID          uuid.UUID  `gorm:"column:id;primary_key"`
	ServiceID   int64      `gorm:"column:service_id"`
	ScheduledAt time.Time  `gorm:"column:scheduled_at"`
	CheckedAt   *time.Time `gorm:"column:checked_at"`
	HTTPStatus  *int       `gorm:"column:http_status"`
	LatencyMs   *int64     `gorm:"column:latency_ms"`
	Error       *string    `gorm:"column:error"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
}

type Incident struct {
	ID         int64      `gorm:"column:id;primary_key"`
	ServiceId  int64      `gorm:"column:service_id"`
	StartedAt  time.Time  `gorm:"column:started_at"`
	ResolvedAt *time.Time `gorm:"column:resolved_at"`
	Reason     string     `gorm:"column:reason"`
}

type ServiceCheck struct {
	ServiceId   int64     `gorm:"column:service_id;primary_key"`
	NextCheckAt time.Time `gorm:"column:next_check_at"`
}
