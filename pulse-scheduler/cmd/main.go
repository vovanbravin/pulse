package main

import (
	"context"
	"log"
	"pulse-scheduler/internal/config"
	"pulse-scheduler/internal/repository"
	"pulse-scheduler/internal/service"
	"sync"

)

func main() {

	conf, err := config.Load()
	if err != nil {
		log.Fatalf("error to load config: %v", err)
	}

	var wg sync.WaitGroup


	repos, err := repository.NewRepository(&conf.Db)
	if err != nil {
		log.Fatalf("error to create repository: %v", err)
	}

	wrirerTasks, err := service.NewKafkaBrokerWriter(service.KafkaBrokerWriterConfig{
		Brokers: conf.Kafka.Brokers,
		Topic: conf.Kafka.TopicTask,
	})
	if err != nil {
		log.Fatalf("error to create writer tasks broker: %v", err)
	}

	readerResults, err := service.NewKafkaBrokerReader(service.KafkaBrokerReaderConfig{
		Brokers: conf.Kafka.Brokers,
		Topic: conf.Kafka.TopicResult,
		GroupID: conf.Kafka.GroupID,
	})
	if err != nil {
		log.Fatalf("error to create reader results broker: %v",err)
	}

	scheduler := service.NewScheduler(repos, readerResults, wrirerTasks, conf)

	wg.Add(2)
	
	ctx := context.Background()

	go func ()  {
		defer wg.Done()
		scheduler.ProduceTasks(ctx)
	}()

	go func ()  {
		defer wg.Done()
		scheduler.ComsumeResults(ctx)
	}()

	wg.Wait()
}
