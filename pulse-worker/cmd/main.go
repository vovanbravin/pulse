package main

import (
	"context"
	"log"


	"pulse-worker/internal/config"
	"pulse-worker/internal/service"



	"uuid"

	"github.com/segmentio/kafka-go"

)


type Task struct {
	CheckId   uuid.UUID `json:"check_id"`
	ServiceId int       `json:"service_id"`
	URL       string    `json:"url"`
}

type TaskResult struct {
	CheckId   uuid.UUID `json:"check_id"`
	ServiceId int	`json:"service_id"`
	Status    int	`json:"status"`
	Error     string `json:"error"`
	LatencyMs     int `json:"latency_ms"`
}

func main() {

	conf, err := config.Load()
	if err != nil {
		log.Fatalf("Error to load config: %v", err)
	}

	kafkaReader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{conf.Broker},
		Topic:   conf.TopicReader,
		GroupID: conf.GroupId,
	})

	kafkaWriter := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{conf.Broker},
		Topic:   conf.TopicWriter,
	})

	checker := service.NewChecker(kafkaReader, kafkaWriter)
	
	checker.Start(context.Background())
}
