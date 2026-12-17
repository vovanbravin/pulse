package repository

import (
	"context"
	"errors"
	"fmt"
	"pulse-scheduler/internal/config"
	"pulse-scheduler/models"
	"strings"
	"time"
	"uuid"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type RepositoryInterface interface {
	DueCheck(ctx context.Context) ([]models.ScheduledTask, error)
	ApplyCheckResults(ctx context.Context, results []models.TaskResult) error
}

type Repository struct {
	db   *gorm.DB
	conf *config.DBConfig
}

func NewRepository(conf *config.DBConfig) (*Repository, error) {
	db, err := gorm.Open(postgres.Open(conf.DbAddr), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		return nil, err
	}

	return &Repository{
		db:   db,
		conf: conf,
	}, nil
}

func (r *Repository) dueCheckFind(tx *gorm.DB) ([]DueCheck, error) {
	var dueChecks []DueCheck

	err := tx.Clauses(clause.Locking{
		Strength: clause.LockingStrengthUpdate,
		Options:  clause.LockingOptionsSkipLocked,
		Table:    clause.Table{Name: "sc"},
	}).Table(fmt.Sprintf("%s as sc", r.conf.ServiceCheckTable)).
		Select("sc.service_id, s.url, s.interval_seconds, s.timeout_seconds, sc.next_check_at").
		Joins(fmt.Sprintf("JOIN %s as s ON s.id = sc.service_id", r.conf.ServiceTable)).
		Where("sc.next_check_at <= NOW() AND s.is_enabled = TRUE").
		Order("sc.next_check_at ASC").
		Limit(r.conf.LimitSelectDueCheck).
		Scan(&dueChecks).Error

	if err != nil {
		return nil, err
	}

	return dueChecks, nil
}

func (r *Repository) updateServiceCheck(tx *gorm.DB, servicesIDs []int64) error {
	if len(servicesIDs) == 0 {
		return nil
	}

	return tx.Exec(fmt.Sprintf(
		`UPDATE %s as sc
		SET next_check_at = NOW() + s.interval_seconds * INTERVAL '1 second'
		FROM %s as s
		WHERE s.id = sc.service_id
		AND sc.service_id IN ?`, r.conf.ServiceCheckTable, r.conf.ServiceTable), servicesIDs,
	).Error

}

func prepareTask(dueChecks []DueCheck) ([]Check, []int64, []models.ScheduledTask) {

	tasks := make([]models.ScheduledTask, 0, len(dueChecks))
	checks := make([]Check, 0, len(dueChecks))
	servicesIds := make([]int64, 0, len(dueChecks))

	for _, dueCheck := range dueChecks {

		check := Check{
			ID:          uuid.New(),
			ServiceID:   dueCheck.ServiceId,
			ScheduledAt: dueCheck.NextCheckAt,
			CreatedAt:   time.Now(),
		}

		checks = append(checks, check)
		servicesIds = append(servicesIds, dueCheck.ServiceId)

		task := models.ScheduledTask{
			CheckId:        check.ID,
			ServiceId:      dueCheck.ServiceId,
			URL:            dueCheck.URL,
			TimeoutSeconds: dueCheck.TimeoutSeconds,
		}

		tasks = append(tasks, task)
	}

	return checks, servicesIds, tasks
}

func (r *Repository) ProduceScheduledTask(ctx context.Context) ([]models.ScheduledTask, error) {

	var tasks []models.ScheduledTask

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		dueChecks, err := r.dueCheckFind(tx)
		if err != nil {
			return err
		}

		checks, servicesIDs, newTasks := prepareTask(dueChecks)

		tasks = append(tasks, newTasks...)

		err = r.updateServiceCheck(tx, servicesIDs)
		if err != nil {
			return err
		}

		err = tx.Table(r.conf.CheckTable).CreateInBatches(&checks, r.conf.InsertBatchCheck).Error
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return tasks, err
}

func (r *Repository) updateChecksBatch(tx *gorm.DB, checks []Check) error {

	placeholders := make([]string, 0, len(checks))
	args := make([]any, 0, len(checks)*5)

	for _, check := range checks {
		placeholders = append(placeholders, "(?::uuid, ?::timestamptz, ?::int, ?::int, ?::text)")

		args = append(args,
			check.ID,
			check.CheckedAt,
			check.HTTPStatus,
			check.LatencyMs,
			check.Error,
		)
	}

	query := fmt.Sprintf(
		`UPDATE %s as c
			SET checked_at = v.checked_at,
				http_status = v.http_status,
				latency_ms = v.latency_ms,
				error = v.error
			FROM (VALUES %s) AS v(id, checked_at, http_status, latency_ms, error)
			WHERE v.id = c.id AND c.checked_at IS NULL 
			RETURNING c.id, c.service_id`, r.conf.CheckTable, strings.Join(placeholders, ", "))

	return tx.Exec(query, args...).Error
}

func (r *Repository) createIncidentsBatch(tx *gorm.DB, incidents []*Incident, amount int) error {
	if len(incidents) == 0 {
		return nil
	}

	return tx.Table(r.conf.IncidentTable).CreateInBatches(&incidents, amount).Error
}

func (r *Repository) findActiveIncidents(tx *gorm.DB, servicesIds []int64) ([]Incident, error) {

	activeIncidents, err := gorm.G[Incident](tx).Table(r.conf.IncidentTable).Where("resolved_at is NULL AND service_id IN ?", servicesIds).Find(tx.Statement.Context)
	if err != nil {
		return nil, err
	}

	return activeIncidents, nil
}

func (r *Repository) resolveIncidents(tx *gorm.DB, incidents []*Incident) error {
	if len(incidents) == 0 {
		return nil
	}

	placeholders := make([]string, 0, len(incidents))
	args := make([]any, 0, len(incidents)*2)

	for _, updateIncident := range incidents {
		placeholders = append(placeholders, "(?::bigint, ?::timestamptz)")
		args = append(args,
			updateIncident.ID,
			updateIncident.ResolvedAt,
		)
	}

	query := fmt.Sprintf(`
				UPDATE %s AS i
				SET resolved_at = v.resolved_at
				FROM (VALUES %s) AS v(id, resolved_at)
				WHERE v.id = i.id
				AND i.resolved_at IS NULL
			`, r.conf.IncidentTable, strings.Join(placeholders, ", "))

	return tx.Exec(query, args...).Error
}

func prepareIncidents(results []models.TaskResult, activeIncidents []Incident) ([]*Incident, []*Incident) {
	incidentMap := make(map[int64]*Incident, len(activeIncidents))

	for i := range activeIncidents {
		incident := &activeIncidents[i]
		incidentMap[incident.ServiceId] = incident
	}

	createIncidents := make([]*Incident, 0, len(results))
	updateIncidents := make([]*Incident, 0, len(results))

	for _, result := range results {

		incident, exists := incidentMap[result.ServiceID]

		if !result.IsAvailable() {

			if exists {
				continue
			}

			incident = &Incident{
				ServiceId: result.ServiceID,
				StartedAt: result.CheckedAt,
				Reason:    result.FailureReason(),
			}

			incidentMap[result.ServiceID] = incident
			createIncidents = append(createIncidents, incident)

		} else {

			if !exists {
				continue
			}

			incident.ResolvedAt = &result.CheckedAt

			if incident.ID != 0 {
				updateIncidents = append(updateIncidents, incident)
			}

			delete(incidentMap, result.ServiceID)
		}

	}

	return createIncidents, updateIncidents
}

func (r *Repository) ApplyCheckResults(ctx context.Context, results []models.TaskResult) error {

	if len(results) == 0 {
		return nil
	}

	checks := make([]Check, 0, len(results))
	servicesIds := make([]int64, 0, len(results))

	for _, result := range results {
		check := Check{
			ID:         result.CheckID,
			ServiceID:  result.ServiceID,
			CheckedAt:  &result.CheckedAt,
			HTTPStatus: &result.Status,
			LatencyMs:  &result.LatencyMs,
			Error:      &result.Error,
		}

		checks = append(checks, check)
		servicesIds = append(servicesIds, result.ServiceID)
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		err := r.updateChecksBatch(tx, checks)
		if err != nil {
			return err
		}

		activeIncidents, err := r.findActiveIncidents(tx, servicesIds)
		if err != nil {
			return err
		}

		createIncidents, updateIncidents := prepareIncidents(results, activeIncidents)

		err = r.resolveIncidents(tx, updateIncidents)
		if err != nil {
			return err
		}

		err = r.createIncidentsBatch(tx, createIncidents, r.conf.InsertBatchIncident)
		if err != nil {
			return err
		}

		return nil
	})

	return err
}
