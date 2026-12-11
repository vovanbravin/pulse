package repository

import (
	"context"
	"errors"
	"fmt"
	"pulse-scheduler/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type RepositoryInterface interface {
	CheckCreate(ctx context.Context, check *Check) error
	CheckUpdate(ctx context.Context, check *Check) error
	ServiceCheckUpdate(ctx context.Context, serviceCheck *ServiceCheck) error
	IncidentActiveFind(ctx context.Context, serviceId int64) (*Incident, error)
	IncidentUpdate(ctx context.Context, incident *Incident) error
	IncidentCreate(ctx context.Context, incident *Incident) error
	DueCheckFind(ctx context.Context) ([]DueCheck, error)
}

type Repository struct {
	db *gorm.DB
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
		db: db,
		conf: conf,
	}, nil
}

func (r *Repository) CheckCreate(ctx context.Context, check *Check) error {
	return gorm.G[Check](r.db).Table(r.conf.CheckTable).Create(ctx, check)
}

func (r *Repository) CheckUpdate(ctx context.Context, check *Check) error {
	_, err := gorm.G[Check](r.db).Table(r.conf.CheckTable).Where("id = ?", check.ID).Updates(ctx, *check)
	return err
}

func (r *Repository) ServiceCheckUpdate(ctx context.Context, serviceCheck *ServiceCheck) error {
	_, err := gorm.G[ServiceCheck](r.db).Table(r.conf.ServiceCheckTable).Where("service_id = ?", serviceCheck.ServiceId).Updates(ctx, *serviceCheck)
	return err
}

func (r *Repository) IncidentActiveFind(ctx context.Context, serviceId int64) (*Incident, error) {
	incident, err := gorm.G[Incident](r.db).Table(r.conf.IncidentTable).Where("resolved_at is NULL AND service_id = ?", serviceId).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: %v", ErrRecordNotFound, err)
	}

	return &incident, err
}

func (r *Repository) IncidentUpdate(ctx context.Context, incident *Incident) error {
	_, err := gorm.G[Incident](r.db).Table(r.conf.IncidentTable).Where("id = ?", incident.ID).Updates(ctx, *incident)
	return err
}

func (r *Repository) IncidentCreate(ctx context.Context, incident *Incident) error {
	return gorm.G[Incident](r.db).Table(r.conf.IncidentTable).Create(ctx, incident)
}

func (r *Repository) DueCheckFind(ctx context.Context) ([]DueCheck, error) {
	var dueChecks []DueCheck

	err := r.db.WithContext(ctx).
		Table(fmt.Sprintf("%s as sc", r.conf.ServiceCheckTable)).
		Select("sc.service_id, s.url, s.interval_seconds, s.timeout_seconds, sc.next_check_at").
		Joins(fmt.Sprintf("JOIN %s as s ON s.id = sc.service_id", r.conf.ServiceTable)).
		Where("sc.next_check_at <= NOW() AND s.is_enabled = TRUE").
		Order("sc.next_check_at ASC").
		Limit(100).
		Scan(&dueChecks).Error

	return dueChecks, err
}

