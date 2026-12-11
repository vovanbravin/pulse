package main

import (
	"context"
	"log"
	"pulse-scheduler/internal/config"
	"pulse-scheduler/internal/repository"
	"pulse-scheduler/internal/service"
	"sync"


	"github.com/segmentio/kafka-go"
)



func main() {

	conf, err := config.Load()
	if err != nil {
		log.Fatalf("Error to load config: %v", err)
	}

	var wg sync.WaitGroup

	kafkaWriter := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{conf.Broker},
		Topic:   conf.TopicWriter,
	})

	kafkaReader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{conf.Broker},
		Topic:   conf.TopicReader,
		GroupID: conf.GroupID,
	})

	repos, err := repository.NewRepository(&conf.Db)
	if err != nil {
		log.Fatalf("Error to create repository: %v", err)
	}

	scheduler := service.NewScheduler(repos, kafkaReader, kafkaWriter, conf)

	wg.Add(2)

	go func ()  {
		defer wg.Done()
		scheduler.StartRead(context.Background())
	}()

	go func ()  {
		defer wg.Done()
		scheduler.StartWrite(context.Background())
	}()

	wg.Wait()
}
