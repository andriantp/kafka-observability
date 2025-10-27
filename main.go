package main

import (
	"os"

	"kafka-observability/kafka"
)

func main() {
	config := kafka.Config{
		Brokers: []string{"localhost:29092"}, // kafka:9092
		Topic:   "performance-test",
		GroupID: "group-1",
	}
	if len(os.Args) < 2 {
		panic("Usage: go run main.go [producer|consumer]")
	}

	switch os.Args[1] {
	case "producer1":
		kafka.RunProducer1(config, 100000)
	case "consumer1":
		kafka.RunConsumer1(config)
	default:
		panic("Unknown command: use producer or consumer")
	}
}
