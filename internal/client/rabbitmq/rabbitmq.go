package rabbitmq

import (
	"errors"
	"fmt"
	"log"
	"quest1/config"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	cfg  config.RabbitMQConfig
	lock sync.RWMutex

	conn    *amqp.Connection
	channel *amqp.Channel
	closed  bool
	done    chan struct{}
}

func NewClient(cfg config.RabbitMQConfig) (*Client, error) {
	if !cfg.Enable {
		return nil, nil
	}

	client := &Client{
		cfg:  cfg,
		done: make(chan struct{}),
	}

	if err := client.connect(); err != nil {
		return nil, err
	}

	go client.reconnectLoop()

	return client, nil
}

func (r *Client) Connection() (*amqp.Connection, error) {
	r.lock.RLock()
	defer r.lock.RUnlock()
	if r.conn == nil || r.conn.IsClosed() {
		return nil, errors.New("rabbitmq channel is closed or reconnecting")
	}
	return r.conn, nil
}

func (r *Client) GetConnection() (*amqp.Connection, error) {
	conn, err := r.Connection()
	if err != nil {
		log.Printf("Failed to get RabbitMQ connection: %v", err)
		return nil, err
	}
	return conn, nil
}

func (r *Client) connect() error {
	r.lock.Lock()
	defer r.lock.Unlock()

	dsn := fmt.Sprintf("amqp://%s:%s@%s:%d/",
		r.cfg.Username,
		r.cfg.Password,
		r.cfg.Host,
		r.cfg.Port,
	)

	conn, err := amqp.Dial(dsn)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("channel: %w", err)
	}

	r.conn = conn
	r.channel = ch
	log.Printf("RabbitMQ connected: %v", r.cfg.Host)

	return nil
}

func (r *Client) reconnectLoop() {
	for {
		select {
		case <-r.done:
			return
		default:
		}

		r.lock.RLock()
		conn := r.conn
		r.lock.RUnlock()

		if conn == nil {
			time.Sleep(time.Duration(r.cfg.ReconnectDuration) * time.Second)
			continue
		}

		reason, ok := <-conn.NotifyClose(make(chan *amqp.Error))
		if !ok {
			if r.isClosed() {
				return
			}
		} else {
			log.Printf("RabbitMQ connection lost, reconnecting...: %v", reason)
		}

		for {
			if r.isClosed() {
				return
			}

			time.Sleep(time.Duration(r.cfg.ReconnectDuration) * time.Second)

			if err := r.connect(); err == nil {
				log.Printf("RabbitMQ reconnected: %v", err)
				break
			} else {
				log.Printf("Failed to reconnect RabbitMQ, retrying...: %v", err)
			}
		}
	}
}

func (r *Client) isClosed() bool {
	r.lock.RLock()
	defer r.lock.RUnlock()
	return r.closed
}

// get channel
func (r *Client) GetChannel() (*amqp.Channel, error) {
	ch, err := r.Channel()
	if err != nil {
		return nil, err
	}
	return ch, nil
}

// channel
func (r *Client) Channel() (*amqp.Channel, error) {
	r.lock.RLock()
	defer r.lock.RUnlock()
	if r.channel == nil || r.channel.IsClosed() {
		return nil, errors.New("rabbitmq channel is closed or reconnecting")
	}
	return r.channel, nil
}

// Close gracefully shuts down the client and the reconnect monitor.
func (r *Client) Close() error {
	r.lock.Lock()
	defer r.lock.Unlock()

	if r.closed {
		return nil
	}
	r.closed = true
	close(r.done)

	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}
