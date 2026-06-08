package main

import (
	"context"
	"fmt"
	"github.com/segmentio/kafka-go" // package responsible for interacting with kafka and creating producers
)

func main() {

	// Message to send
	msgText := "Hello Adaps"

	// Create Kafka Producer (Writer)
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "hello-topic",
	})

	// Create Kafka Message
	msg := kafka.Message{
		Value: []byte(msgText),
	}

	// Send message to Kafka
	err := writer.WriteMessages(
		context.Background(),
		msg,
	)

	// Check if any error occurred
	if err != nil {
		fmt.Println("Error sending message:", err)
		return
	}

	fmt.Println("Message sent successfully!")
}