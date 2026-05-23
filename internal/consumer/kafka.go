package consumer

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

type Event struct {
	Query     string    `json:"query"`
	Timestamp time.Time `json:"timestamp"`
	UserID    string    `json:"user_id"`
	SourceIP  string    `json:"source_ip"`
}

type HandlerFunc func(query, sourceIP string)

type Consumer struct {
	reader *kafka.Reader
	cancel context.CancelFunc
}

func NewConsumer(brokers []string, topic, groupID string, handler HandlerFunc) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})

	ctx, cancel := context.WithCancel(context.Background())
	c := &Consumer{reader: r, cancel: cancel}
	go c.run(ctx, handler)
	return c
}

func (c *Consumer) run(ctx context.Context, handler HandlerFunc) {
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("consumer: read error: %v", err)
			continue
		}

		var e Event
		if err := json.Unmarshal(m.Value, &e); err != nil {
			log.Printf("consumer: bad message at offset %d: %v", m.Offset, err)
			continue
		}

		q := strings.ToLower(strings.TrimSpace(e.Query))
		if q == "" {
			continue
		}
		handler(q, e.SourceIP)
	}
}

func (c *Consumer) Close() {
	c.cancel()
	_ = c.reader.Close()
}
