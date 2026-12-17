package config

import "go-simpler.org/env"

type Config struct {
	Db    DBConfig
	Kafka KafkaConfig
}

type DBConfig struct {
	DbAddr              string `env:"DB_ADDR,required"`
	ServiceCheckTable   string `env:"SERVICE_CHECK_TABLE,required"`
	ServiceTable        string `env:"SERVICE_TABLE,required"`
	CheckTable          string `env:"CHECK_TABLE,required"`
	IncidentTable       string `env:"INCIDENT_TABLE,required"`
	LimitSelectDueCheck int    `env:"LIMIT_SELECT_DUE_CHECK,required"`
	InsertBatchCheck    int    `env:"INSERT_BATCH_CHECK"`
	InsertBatchIncident int    `env:"INSERT_BATCH_INCIDENT"`
}

type KafkaConfig struct {
	Brokers                       []string `env:"BROKERS,required"`
	TopicTask                     string   `env:"TOPIC_TASK,required"`
	TopicResult                   string   `env:"TOPIC_RESULT,required"`
	GroupID                       string   `env:"GROUP_ID,required"`
	FetcthBatch                   int      `env:"FETCH_BATCH" default:"100"`
	FetchBatchTimeoutMilliseconds int      `env:"FETCH_BATCH_TIMEOUT_MILLISECONDS" default:"50"`
}

func Load() (*Config, error) {
	var conf Config
	err := env.Load(&conf, nil)
	return &conf, err
}
