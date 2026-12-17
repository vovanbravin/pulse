package service

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log"
	"pulse-scheduler/internal/config"
	"pulse-scheduler/internal/repository"
	"pulse-scheduler/models"
	"strconv"
	"time"
)

type Scheduler struct {
	repo          repository.RepositoryInterface
	readerResults BrokerReaderInterface
	writerTasks   BrokerWriterInterface
	conf          *config.Config
}

func NewScheduler(
	repo repository.RepositoryInterface,
	readerResults BrokerReaderInterface,
	writerTasks BrokerWriterInterface,
	conf *config.Config,
) *Scheduler {
	return &Scheduler{
		repo:          repo,
		readerResults: readerResults,
		writerTasks:   writerTasks,
		conf:          conf,
	}
}

func (s *Scheduler) ProduceTasks(ctx context.Context) {

	for {

		if ctx.Err() != nil {
			return
		}

		tasks, err := s.repo.DueCheck(ctx)
		if err != nil {
			continue
		}

		messages := make([]Message, 0, len(tasks))

		for _, task := range tasks {

			value, err := json.Marshal(task)
			if err != nil {
				continue
			}

			message := Message{
				Key:   []byte(strconv.Itoa(int(task.ServiceId))),
				Value: value,
			}

			messages = append(messages, message)
		}

		err = s.writerTasks.WriteMessages(ctx, messages)
		if err != nil {
			log.Printf("Error to write tasks: %v", err)
		}
		
	}
}

func (s *Scheduler) ComsumeResults(ctx context.Context) {

	for {

		fetchCtx, cancel := context.WithTimeout(ctx, time.Duration(s.conf.Kafka.FetchBatchTimeoutMilliseconds) * time.Millisecond)
		batch, err := s.readerResults.FetchBatch(fetchCtx, s.conf.Kafka.FetcthBatch)
		cancel()

		if ctx.Err() != nil {
			return
		}

		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			log.Printf("error fetching batch: %v", err)
		}

		if batch == nil || len(batch.Messages) == 0 {
			continue
		}

		results := make([]models.TaskResult, 0, len(batch.Messages))

		for _, msg := range batch.Messages {

			var result models.TaskResult

			err = json.Unmarshal(msg.Value, &result)
			if err != nil {
				log.Printf("Error to unmarshal message: %v", err)
				continue
			}

			results = append(results, result)
		}

		err = s.repo.ApplyCheckResults(ctx, results)
		if err != nil {
			log.Printf("erro applying results: %v", err)
		}

		err = batch.Commit(context.Background())
		if err != nil {
			  log.Printf("error committing batch: %v", err)
		}
	}
}
