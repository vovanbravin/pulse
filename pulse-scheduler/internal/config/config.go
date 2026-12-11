package config

import "go-simpler.org/env"

type Config struct {
	Broker      string `env:"BROKER,required"`
	TopicWriter string `env:"TOPIC_WRITER,required"`
	TopicReader string `env:"TOPIC_READER,required"`
	GroupID     string `env:"GROUP_ID,required"`
	Db          DBConfig
}

type DBConfig struct {
	DbAddr            string `env:"DB_ADDR,required"`
	ServiceCheckTable string `env:"SERVICE_CHECK_TABLE,required"`
	ServiceTable      string `env:"SERVICE_TABLE,required"`
	CheckTable        string `env:"CHECK_TABLE,required"`
	IncidentTable     string `env:"INCIDENT_TABLE,required"`
}

func Load() (*Config, error) {
	var conf Config
	err := env.Load(&conf, nil)
	return &conf, err
}
