package config

import "go-simpler.org/env"

type Config struct {
	Broker string `env:"BROKER,required"`
	TopicReader string `env:"TOPIC_READER,required"`
	TopicWriter string `env:"TOPIC_WRITER,required"`
	GroupId string `env:"GROUP_ID,required"`
}

func Load() (*Config, error) {
	var conf Config
	err := env.Load(&conf, nil)
	return &conf, err
}