package config

import (
	"os"
	"strconv"
)

type Kafka interface{}

type KafkaConfig struct {
	KafkaBrokers   []string
	KafkaPartition int
}

func KafkaNew() Kafka {
	KafkaPartitionData, err := strconv.Atoi(os.Getenv("KAFKA_PARTITION"))
	if err != nil {
		KafkaPartitionData = 1
	}
	return &KafkaConfig{
		KafkaBrokers: []string{
			os.Getenv("KAFKA_HOST"),
		},
		KafkaPartition: KafkaPartitionData,
	}
}
