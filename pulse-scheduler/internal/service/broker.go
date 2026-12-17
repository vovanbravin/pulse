package service

import (
	"context"
	"errors"
	"time"

	"github.com/segmentio/kafka-go"
)

type Message struct {
	Key []byte
	Value []byte
}

type Batch struct {
	Messages []Message
	commit func(context.Context) error
}

func (b Batch) Commit(ctx context.Context) error {
	return b.commit(ctx)
}

type BrokerReaderInterface interface {
	FetchBatch(ctx context.Context, amount int) (*Batch, error)
	Close() error
}

type BrokerWriterInterface interface {
	WriteMessages(ctx context.Context, messages []Message) error
	Close () error
}

func checkBrokers(brokers []string) (error) {

	if len(brokers) == 0 {
		return errors.New("list of broker is empty")
	}

	var lastErr error
	
	for _, broker := range brokers {

		ctx, cancel := context.WithTimeout(context.Background(), time.Second * 2)
		defer cancel()

		conn, err := kafka.DialContext(ctx, "tcp", broker)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}

		_, err = conn.Brokers()
		conn.Close()
		cancel()

		if err == nil {
			return nil
		}

		lastErr = err
	}	

	return lastErr
}


type KafkaBrokerReaderConfig struct {
	Brokers []string
	Topic string
	GroupID string
}

type KafkaBrokerReader struct {
	reader *kafka.Reader
	conf KafkaBrokerReaderConfig
}

func NewKafkaBrokerReader(conf KafkaBrokerReaderConfig) (*KafkaBrokerReader, error) {

	err := checkBrokers(conf.Brokers)
	if err != nil {
		return nil, err
	}
	
	kafkaReader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: conf.Brokers,
		Topic: conf.Topic,
		GroupID: conf.GroupID,
	})

	return &KafkaBrokerReader{
		reader: kafkaReader,
		conf: conf,
	}, nil
}

func (s *KafkaBrokerReader) FetchBatch(ctx context.Context, amount int) (*Batch, error) {

	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	messages := make([]Message, 0, amount)
	kafkaMessages := make([]kafka.Message, 0, amount)

	batch := &Batch{
		commit: func(ctx context.Context) error {
			return s.reader.CommitMessages(ctx, kafkaMessages...)
		},
	}

	for len(messages) < amount {
		msg, err := s.reader.FetchMessage(ctx)
		if err != nil {
			batch.Messages = messages
			return batch, err
		}

		message := Message{
			Key: msg.Key,
			Value: msg.Value,
		}

		messages = append(messages, message)
		kafkaMessages = append(kafkaMessages, msg)
		
	}

	batch.Messages = messages
	return batch, nil
}

func (s *KafkaBrokerReader) Close() error {
	return s.reader.Close()
}

type KafkaBrokerWriterConfig struct {
	Brokers []string
	Topic string
}

type KafkaBrokerWriter struct {
	writer *kafka.Writer
	conf KafkaBrokerWriterConfig
}

func NewKafkaBrokerWriter(conf KafkaBrokerWriterConfig) (*KafkaBrokerWriter, error) {

	err := checkBrokers(conf.Brokers)
	if err != nil {
		return nil, err
	}

	kafkaWriter := kafka.NewWriter(kafka.WriterConfig{
		Brokers: conf.Brokers,
		Topic: conf.Topic,
		Async: false,
		BatchSize: 100,
		BatchTimeout: 10 * time.Millisecond,
	})

	return &KafkaBrokerWriter{
		writer: kafkaWriter,
		conf: conf,
	}, nil
}

func (s *KafkaBrokerWriter) WriteMessages(ctx context.Context, messages []Message) error {
	
	kafkaMessages := make([]kafka.Message, 0, len(messages))

	for _, message := range messages { 
		
		kafkaMessage := kafka.Message{
			Key: message.Key,
			Value: message.Value,
		}

		kafkaMessages = append(kafkaMessages, kafkaMessage)
	}

	return s.writer.WriteMessages(ctx, kafkaMessages...)
}

func (s * KafkaBrokerWriter) Close() error {
	return s.writer.Close()
}

