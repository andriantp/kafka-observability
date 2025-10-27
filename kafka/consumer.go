package kafka

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

// "localhost:29092"
func RunConsumer1(conf Config) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{conf.Brokers[0]},
		Topic:    conf.Topic,
		GroupID:  conf.GroupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	log.Println("Consume started...")
	for {
		m, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Println("Error reading:", err)
			continue
		}
		log.Printf("Consumed: key=%s value=%s\n", string(m.Key), string(m.Value))

		// Optional: tambahin delay biar consumer tertinggal (lag naik)
		// time.Sleep(30 * time.Second)
	}
}
