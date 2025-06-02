package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jeffotoni/INCT-DD/os-scheduler/sdk/config"
	"github.com/rabbitmq/amqp091-go"
)

var (
	RABBITMQ_USERNAME = config.RABBITMQ_USERNAME
	RABBITMQ_PASSWORD = config.RABBITMQ_PASSWORD
	RABBITMQ_DOMAIN   = config.RABBITMQ_DOMAIN
	RABBITMQ_PORT     = config.RABBITMQ_PORT

	// rabbitMQURL = "amqp://" + RABBITMQ_USERNAME + ":" + RABBITMQ_PASSWORD + "@" + RABBITMQ_DOMAIN + ":" + RABBITMQ_PORT + "/"
	queueName   = config.RABBITMQ_QUEUE_NAME
	consumerTag = config.RABBITMQ_CONSUMER_TAG
)

const (
	initialBackoff = 2 * time.Second
	maxBackoff     = 60 * time.Second
	prefetchCount  = 1
)

// interface consumer
type ConsumerHandler interface {
	ProcessMessage(msg amqp091.Delivery) error
}

// MQConn manages the RabbitMQ connection securely
type MQConn struct {
	conn     *amqp091.Connection
	ch       *amqp091.Channel
	mu       sync.RWMutex
	showLogs bool
	isDocker bool
}

// New creates a new MQConn instance
func New(showLogs, isDocker bool) *MQConn {
	return &MQConn{
		showLogs: showLogs,
		isDocker: isDocker,
	}
}

func (r *MQConn) ConnectWithRetry(ctx context.Context) {
	backoff := initialBackoff
	var lastErr error

	for {
		err := r.reconnect()
		if err == nil {
			//log.Println("✅ 	")
			r.reconnectLoop(ctx)

			// go func() {
			// 	closeErrChan := make(chan *amqp091.Error)
			// 	r.conn.NotifyClose(closeErrChan)
			// 	err := <-closeErrChan
			// 	log.Printf("⚠️ Connection lost: %v", err)
			// }()
			go r.monitorConnection(ctx)
			return
		}

		if err != nil {
			if lastErr == nil || lastErr.Error() != err.Error() {
				if r.showLogs {
					log.Printf("⚠️ RabbitMQ connection error: %v", err)
				}
				lastErr = err
			}
		}

		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
		if r.showLogs {
			log.Printf("⏳ Trying to reconnect RabbitMQ in %v...", backoff)
		}
		time.Sleep(backoff)

	}
}

func (r *MQConn) monitorConnection(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if r.showLogs {
				log.Println("⏹️ Stopping RabbitMQ connection monitor")
			}
			return
		case <-ticker.C:
			r.mu.RLock()
			conn := r.conn
			r.mu.RUnlock()

			if conn == nil || conn.IsClosed() {
				if r.showLogs {
					log.Println("⚠️ RabbitMQ connection lost, attempting to reconnect...")
				}
				go r.ConnectWithRetry(ctx)
				return
			}
		}
	}
}

// reconnectLoop monitors connection loss and reestablishes connection if necessary
func (r *MQConn) reconnectLoop(ctx context.Context) {
	for {
		closeErrChan := make(chan *amqp091.Error)
		r.conn.NotifyClose(closeErrChan)

		select {
		case err := <-closeErrChan:
			if r.showLogs {
				log.Printf("⚠️ Connection lost: %v", err)
			}
			r.ConnectWithRetry(ctx)
			return
		case <-ctx.Done():
			if r.showLogs {
				log.Println("⏹️ Stopping RabbitMQ reconnect loop")
			}
			return
		}
	}
}

func (r *MQConn) reconnect() error {
	rabbitMQURL := ""
	if r.isDocker {

		rabbitMQURL = "amqp://" + RABBITMQ_USERNAME + ":" + RABBITMQ_PASSWORD + "@" + RABBITMQ_DOMAIN + ":" + RABBITMQ_PORT + "/"

		fmt.Println("Setting RabbitMQ URL for Docker...")
		fmt.Println(rabbitMQURL)

	} else {

		rabbitMQURL = "amqp://" + RABBITMQ_USERNAME + ":" + RABBITMQ_PASSWORD + "@" + RABBITMQ_DOMAIN + ":" + RABBITMQ_PORT + "/"

		fmt.Println("Setting RabbitMQ URL for local...")
		fmt.Println(rabbitMQURL)
	}

	conn, err := amqp091.Dial(rabbitMQURL)
	if err != nil {
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		ch.Close()
		conn.Close()
		return err
	}

	err = ch.Qos(prefetchCount, 0, false)
	if err != nil {
		ch.Close()
		conn.Close()
		return err
	}

	r.mu.Lock()
	if r.ch != nil {
		r.ch.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
	r.conn = conn
	r.ch = ch
	r.mu.Unlock()

	if r.showLogs {
		log.Println("✅ RabbitMQ connected successfully!")
	}
	return nil
}

// GetChannel returns an active RabbitMQ channel
func (r *MQConn) GetChannel() (*amqp091.Channel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.conn == nil || r.conn.IsClosed() {
		return nil, fmt.Errorf("⚠️ connection is closed")
	}

	if r.ch != nil && !r.ch.IsClosed() {
		return r.ch, nil
	}

	var err error
	r.ch, err = r.conn.Channel()
	if err != nil {
		return nil, err
	}

	return r.ch, nil
}

// Publish a message to the queue
func (r *MQConn) Publish(queueName, body string) error {
	if r.conn.IsClosed() {
		return errors.New("⚠️ connection is closed")
	}

	ch, err := r.GetChannel()
	if err != nil {
		return fmt.Errorf("❌ RabbitMQ unavailable: %v", err)
	}

	// create queue if it does not exist
	_, err = ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		return fmt.Errorf("❌ Error declaring queue: %v", err)
	}

	err = ch.Publish(
		"",
		queueName,
		false,
		false,
		amqp091.Publishing{
			ContentType: "text/plain",
			Body:        []byte(body),
			Timestamp:   time.Now(),
		})
	if err != nil {
		if r.showLogs {
			log.Printf("❌ Error publishing message: %v", err)
		}
		// go r.ConnectWithRetry(context.Background()) // let the monitor do it
		return err
	}

	if r.showLogs {
		log.Printf("📨 Message published successfully: %s", body)
	}
	return nil
}

func (r *MQConn) ConsumerExample() {
	for {
		ch, err := r.GetChannel()
		if err != nil {
			if r.showLogs {
				log.Printf("⚠️ Consumer channel unavailable: %v", err)
			}
			time.Sleep(initialBackoff)
			continue
		}

		msgs, err := ch.Consume(queueName, consumerTag, false, false, false, false, nil)
		if err != nil {
			if r.showLogs {
				log.Printf("⚠️ Consumer error: %v", err)
			}
			time.Sleep(initialBackoff)
			continue
		}

		if r.showLogs {
			log.Println("🚀 Consumer active and processing messages!")
		}
		for msg := range msgs {
			// If connection fails, try to reconnect
			if r.conn.IsClosed() {
				if r.showLogs {
					log.Println("⚠️ Connection lost, reconnecting consumer...")
				}
				break
			}

			if r.showLogs {
				log.Printf("📩 Message received: %s", msg.Body)
			}
			if err := msg.Ack(false); err != nil {
				if r.showLogs {
					log.Printf("⚠️ Error acknowledging message: %v", err)
				}
			}
		}

		if r.showLogs {
			log.Println("⚠️ Consumer channel closed, reconnecting...")
		}
		time.Sleep(initialBackoff)
	}
}

// CountQueueMsg returns the number of messages in the queue
func (r *MQConn) CountQueueMsg(queueName string) (int, error) {
	ch, err := r.GetChannel()
	if err != nil {
		if r.showLogs {
			log.Printf("⚠️ Error getting RabbitMQ channel: %v", err)
		}
		return 0, err
	}

	// Passive queue queue queue without modifying it
	queue, err := ch.QueueDeclarePassive(queueName, true, false, false, false, nil)
	if err != nil {
		return 0, fmt.Errorf("Error querying queue: %v", err)
	}

	return queue.Messages, nil
}

// CreateQueue dynamically creates a queue in RabbitMQ
func (r *MQConn) CreateQueue(queueName string, durable bool) error {
	ch, err := r.GetChannel()
	if err != nil {
		return fmt.Errorf("⚠️ RabbitMQ unavailable: %v", err)
	}

	_, err = ch.QueueDeclare(
		queueName, // Queue name
		durable,   // Durable (persist across restarts)
		false,     // Auto-delete when unused
		false,     // Exclusive to this connection
		false,     // No-wait
		nil,       // Extra arguments
	)

	if err != nil {
		return fmt.Errorf("❌ Error creating queue '%s': %v", queueName, err)
	}

	if r.showLogs {
		log.Printf("✅ Queue '%s' created successfully!", queueName)
	}
	return nil
}

// Close closes the RabbitMQ connection
func (r *MQConn) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.ch != nil {
		r.ch.Close()
		r.ch = nil
	}
	if r.conn != nil {
		err := r.conn.Close()
		r.conn = nil
		return err
	}
	return nil
}

// Checks RabbitMQ connection and channel
func (r *MQConn) CheckConn() error {
	if r == nil {
		return fmt.Errorf("❌ RabbitMQ connection is nil, retrying...")
	}

	_, err := r.GetChannel()
	if err != nil {
		return fmt.Errorf("⚠️ RabbitMQ unavailable: %s", err.Error())
	}
	return nil
}

func GetQueueName() string {
	return "orders_queue"
}

func GetInitialBackoff() time.Duration {
	return initialBackoff
}

// / new implementation
func (r *MQConn) Consumer(ctx context.Context, queueName, consumerTag string, numWorkers int, handler ConsumerHandler) {
	backoff := initialBackoff

	for {
		select {
		case <-ctx.Done():
			if r.showLogs {
				log.Println("🔴 Consumer shutting down gracefully...")
			}
			return
		default:
		}

		ch, err := r.GetChannel()
		if err != nil {
			if r.showLogs {
				log.Printf("⚠️ Consumer channel unavailable: %v", err)
			}
			time.Sleep(backoff)
			backoff = min(backoff*2, maxBackoff)
			continue
		}

		// Re-declare the queue to ensure that
		// it exists in this new channel
		_, err = ch.QueueDeclare(
			queueName,
			true,  // durable or according to your config
			false, // autoDelete
			false, // exclusive
			false, // noWait
			nil,   // args
		)

		if err != nil {
			if r.showLogs {
				log.Printf("⚠️ Error declaring queue '%s': %v", queueName, err)
			}
			ch.Close()
			time.Sleep(backoff)
			backoff = min(backoff*2, maxBackoff)
			continue
		}

		msgs, err := ch.Consume(queueName, consumerTag, false, false, false, false, nil)
		if err != nil {
			if r.showLogs {
				log.Printf("⚠️ Consumer error: %v", err)
			}
			ch.Close()
			time.Sleep(backoff)
			backoff = min(backoff*2, maxBackoff)
			continue
		}

		if r.showLogs {
			log.Printf("🚀 Consumer active with %d workers processing messages!", numWorkers)
		}
		backoff = initialBackoff // reset backoff after success

		var wg sync.WaitGroup
		wg.Add(numWorkers)

		// Worker errors
		workerErrors := make(chan error, numWorkers)

		// It's create the workers
		for i := 0; i < numWorkers; i++ {
			go func(workerID int) {
				defer wg.Done()
				if r.showLogs {
					log.Printf("⚡ Worker %d started!", workerID)
				}

				for {
					select {
					case <-ctx.Done():
						if r.showLogs {
							log.Printf("🔴 Worker %d stopping...", workerID)
						}
						return
					case msg, ok := <-msgs:
						if !ok {
							// If the message channel closes
							// we exit the loop and notify you that there was a problem
							if r.showLogs {
								log.Printf("⚠️ Worker %d: Consumer channel closed, waiting before reconnect...", workerID)
							}
							workerErrors <- fmt.Errorf("channel closed")
							return
						}

						// Normal message processing
						if r.showLogs {
							log.Printf("📩 Worker %d processing message: %s", workerID, msg.Body)
						}

						if err := handler.ProcessMessage(msg); err != nil {
							if r.showLogs {
								log.Printf("⚠️ Worker %d error processing message: %v", workerID, err)
							}
							// Nack/Requeue
							msg.Nack(false, true)
							continue
						}

						// It's got this far, everything is fine, do Ack
						if err := msg.Ack(false); err != nil {
							if r.showLogs {
								log.Printf("⚠️ Worker %d error acknowledging message: %v", workerID, err)
							}
						}
					}
				}
			}(i + 1)
		}

		// It's monitor worker errors asynchronously
		go func() {
			for err := range workerErrors {
				if err != nil {
					if r.showLogs {
						log.Println("⚠️ A worker encountered an error, checking remaining workers...")
					}
				}
			}
		}()

		// It's Wait for all workers to finish
		wg.Wait()

		// When we get here, all workers have stopped
		if r.showLogs {
			log.Println("⚠️ All workers stopped, reconnecting consumer...")
		}

		// close the old channel to free up resources
		_ = ch.Close()

		// It's wait before trying to reconnect
		time.Sleep(backoff)
		backoff = min(backoff*2, maxBackoff)
	}
}
