package kafka

import (
	"context"
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"
)

type Config struct {
	Brokers []string
	Topic   string
	GroupID string
}

func RunProducer1(conf Config, qty int) {
	// Setup writer (producer)
	writer := &kafka.Writer{
		Addr:     kafka.TCP(conf.Brokers...), // host listener Kafka
		Topic:    conf.Topic,
		Balancer: &kafka.LeastBytes{},
	}

	// Kirim message tiap detik
	for i := 0; i < qty; i++ {
		msg := fmt.Sprintf("%s Hello Kafka %d", conf.GroupID, i)
		err := writer.WriteMessages(context.Background(),
			kafka.Message{
				Key:   []byte(fmt.Sprintf("Key-%d", i)),
				Value: []byte(msg),
			},
		)
		if err != nil {
			log.Fatal("Failed to write message:", err)
		}
		log.Println("Produced:", msg)
		// time.Sleep(10 * time.Millisecond)
		// time.Sleep(1 * time.Second)
	}
}
