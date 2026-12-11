package service

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log"
	"pulse-scheduler/internal/config"
	"pulse-scheduler/internal/repository"
	"strconv"
	"time"
	"uuid"

	"github.com/segmentio/kafka-go"
)

type Scheduler struct {
	repo repository.RepositoryInterface
	kafkaReader *kafka.Reader
	kafkaWriter *kafka.Writer
	conf *config.Config
}

func NewScheduler(
	repo repository.RepositoryInterface,
	kafkaReader *kafka.Reader,
	kafkaWriter *kafka.Writer,
	conf *config.Config,
) *Scheduler {
	return &Scheduler{
		repo: repo,
		kafkaReader: kafkaReader,
		kafkaWriter: kafkaWriter,
		conf: conf,
	}
}

func (s *Scheduler) StartRead(ctx context.Context) {

	for {

		dueChecks, err := s.repo.DueCheckFind(ctx)
		if err != nil {
			log.Printf("Error to find due checks: %v", err)
			continue	
		}

		for _, dueCheck := range dueChecks {

			check := &repository.Check{
				ID:          uuid.New(),
				ServiceID:   dueCheck.ServiceId,
				ScheduledAt: dueCheck.NextCheckAt,
				CreatedAt:   time.Now(),
			}

			err := s.repo.CheckCreate(ctx, check)
			if err != nil {
				log.Printf("Error to create check: %v", err)
				continue
			}

			task := &Task{
				CheckId:   check.ID,
				ServiceId: dueCheck.ServiceId,
				URL:       dueCheck.URL,
				TimeoutSeconds: dueCheck.TimeoutSeconds,
			}

			msgValue, err := json.Marshal(task)
			if err != nil {
				log.Printf("Error to marshal task: %v", err)
			}

			msg := kafka.Message{
				Key:   []byte(strconv.Itoa(int(dueCheck.ServiceId))),
				Value: msgValue,
			}

			err = s.kafkaWriter.WriteMessages(ctx, msg)
			if err != nil {
				log.Printf("Error to write message: %v", err)
			}

			serviceCheck := &repository.ServiceCheck{
				ServiceId: dueCheck.ServiceId,
				NextCheckAt: dueCheck.NextCheckAt.Add(time.Second * time.Duration(dueCheck.IntervalSeconds)),
			}

			err = s.repo.ServiceCheckUpdate(ctx, serviceCheck)
			if err != nil {
				log.Printf("Error to update service check: %v", err)
			}

		}
	}
}

func (s *Scheduler) StartWrite(ctx context.Context) {

	for {
		msg, err := s.kafkaReader.FetchMessage(ctx)
		if err != nil {
			log.Printf("Error to fetch message: %v", err)
		}

		var result TaskResult

		err = json.Unmarshal(msg.Value, &result)
		if err != nil {
			log.Printf("Error to unmarshal message: %v", err)
			s.kafkaReader.CommitMessages(ctx, msg)
		}

		now := time.Now()

		check := repository.Check{
			ID: result.CheckId,
			CheckedAt: &result.CheckedAt,
			HTTPStatus: &result.Status,
			LatencyMs: &result.LatencyMs,
			Error: &result.Error,
		}

		err = s.repo.CheckUpdate(ctx, &check)
		if err != nil {
			log.Printf("Error to update check: %v", err)
			continue
		}

		if result.Error == "" {
			incident, err := s.repo.IncidentActiveFind(ctx, result.ServiceId)
			
			if err == nil {
				incident.ResolvedAt = &now
				err = s.repo.IncidentUpdate(ctx, incident)
				if err != nil {
					log.Printf("Error to update incident: %v", err)
				}
			}
			
		}

		if result.Error != "" {
			incident, err := s.repo.IncidentActiveFind(ctx, result.ServiceId)
			
			if errors.Is(err, repository.ErrRecordNotFound) {
				incident = &repository.Incident{
					ServiceId: result.ServiceId,
					StartedAt: now,
					Reason: result.Error,
				}

				err = s.repo.IncidentCreate(ctx, incident)
				if err != nil {
					log.Printf("Error to create incident: %v", err)
				}
			}

		}


	}
}
