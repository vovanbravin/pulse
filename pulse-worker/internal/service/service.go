package service

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"
)

type Checker struct {
	kafkaReader *kafka.Reader
	kafkaWriter *kafka.Writer
}

func NewChecker(
	kafkaReader *kafka.Reader,
	kafkaWriter *kafka.Writer,
) *Checker {
	return &Checker{
		kafkaReader: kafkaReader,
		kafkaWriter: kafkaWriter,
	}
}

func (s *Checker) check(task *Task) (*TaskResult, error) {
	result := TaskResult{
		ServiceId: task.ServiceId,
		CheckId:   task.CheckId,
	}

	client := http.Client{
		Timeout: time.Duration(task.Timeout) * time.Second,
	}

	start := time.Now()

	res, err := client.Get(task.URL)
	if err != nil {
		var requestErr *url.Error
		if errors.As(err, &requestErr) && requestErr.Timeout() {
			result.Error = "timeout"
		} else {
			result.Error = "request_failed"
		}
		
		return &result, nil
	}

	defer res.Body.Close()
	elapsed := time.Since(start)

	result.Status = res.StatusCode
	result.LatencyMs = int(elapsed.Milliseconds())
	result.CheckedAt = time.Now()

	return &result, nil	
}

func (s *Checker) Start(ctx context.Context) {
	for {

		msg, err := s.kafkaReader.FetchMessage(context.Background())
		if err != nil {
			continue
		}

		var task Task
		err = json.Unmarshal(msg.Value, &task)
		if err != nil {
			log.Printf("Error unmarshal message: %v", err)
			s.kafkaReader.CommitMessages(context.Background(), msg)
			continue
		}

		result, err := s.check(&task)
		if err != nil {
			log.Printf("Error check: %v", err)
			continue
		}

		value, err := json.Marshal(result)
		if err != nil {
			log.Printf("Error marshal result: %v", err)
			s.kafkaReader.CommitMessages(context.Background(), msg)
			continue
		}

		m := kafka.Message{
			Key:   []byte(strconv.Itoa(result.ServiceId)),
			Value: value,
		}

		err = s.kafkaWriter.WriteMessages(context.Background(), m)
		if err != nil {
			log.Printf("Error write message: %v", err)
			s.kafkaReader.CommitMessages(context.Background(), msg)
			continue
		}

		err = s.kafkaReader.CommitMessages(context.Background(), msg)
		if err != nil {
			log.Printf("Error commit message: %v", err)
			continue
		}

	}
}
