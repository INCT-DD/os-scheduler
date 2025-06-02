package rabbitmq

import (
	"context"
	"testing"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
)

const (
	showLogs = true
	isDocker = false
)

func TestRabbitMQConnection(t *testing.T) {
	ctx := context.Background()
	rmq := New(showLogs, isDocker)

	go rmq.ConnectWithRetry(ctx)
	time.Sleep(5 * time.Second) // Wait for the connection to stabilize

	ch, err := rmq.GetChannel()
	assert.NoError(t, err, "Error getting RabbitMQ channel")
	assert.NotNil(t, ch, "RabbitMQ channel should not be null")

	// Create the queue before publishing
	_, err = ch.QueueDeclare("testQueue", true, false, false, false, nil)
	assert.NoError(t, err, "Error declaring queue")

	// **Enable publishing confirmation**
	err = ch.Confirm(false)
	assert.NoError(t, err, "Error enabling publisher confirm")

	// Create a channel to wait for confirmation
	confirms := ch.NotifyPublish(make(chan amqp091.Confirmation, 1))

	// Publish message
	err = rmq.Publish("testQueue", "Hello, RabbitMQ!")
	assert.NoError(t, err, "Error publishing message")

	// Wait for publishing confirmation**
	select {
	case confirm := <-confirms:
		assert.True(t, confirm.Ack, "Message was not confirmed by RabbitMQ")
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for publish confirmation")
	}

	// Wait for queue processing**
	time.Sleep(1 * time.Second)

	// Test consumption**
	msgCount, err := rmq.CountQueueMsg("testQueue")
	assert.NoError(t, err, "Error counting messages in the queue")
	assert.Greater(t, msgCount, 0, "The queue should have at least 1 message")

	err = rmq.Close()
	assert.NoError(t, err, "Error closing RabbitMQ connection")
}
