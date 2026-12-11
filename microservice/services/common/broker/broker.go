package broker

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
)

type MessageBroker interface {
	Publish(topic string, env Envelope) error
	Subscribe(topic string, handler func(Envelope)) error
	Close()
}

// Envelope — обёртка события
type Envelope struct {
	EventID       string          `json:"eventId"`
	EventType     string          `json:"eventType"`
	SchemaVersion int             `json:"schemaVersion"`
	OccurredAt    time.Time       `json:"occurredAt"`
	Payload       json.RawMessage `json:"payload"`
}

// Broker — обёртка над NATS
type Broker struct {
	conn *nats.Conn
	mu   sync.Mutex
}

func New(url string) (*Broker, error) {
	nc, err := nats.Connect(url,
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			log.Printf("[broker] error: %v", err)
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	log.Printf("[broker] connected to %s", url)
	return &Broker{conn: nc}, nil
}

func (b *Broker) Close() {
	if b.conn != nil {
		b.conn.Close()
	}
}

// публикует событие. Ключ партиции = eventId
func (b *Broker) Publish(topic string, env Envelope) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	data, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("marshal envelope: %w", err)
	}
	log.Printf("[broker] PUBLISH topic=%s eventType=%s eventId=%s",
		topic, env.EventType, env.EventID)
	return b.conn.Publish(topic, data)
}

// подписывается на топик
func (b *Broker) Subscribe(topic string, handler func(Envelope)) error {
	_, err := b.conn.Subscribe(topic, func(msg *nats.Msg) {
		var env Envelope
		if err := json.Unmarshal(msg.Data, &env); err != nil {
			log.Printf("[broker] unmarshal error: %v", err)
			return
		}
		log.Printf("[broker] RECEIVE topic=%s eventType=%s eventId=%s",
			topic, env.EventType, env.EventID)
		handler(env)
	})
	return err
}