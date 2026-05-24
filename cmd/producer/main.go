package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"strings"
	"time"

	"ariiarty/search_top_wb/internal/config"

	"github.com/segmentio/kafka-go"
)

var normalQueries = []string{
	"кроссовки nike", "iphone 15", "платье летнее", "наушники беспроводные",
	"куртка зимняя", "ноутбук lenovo", "кофемашина", "телевизор samsung",
	"кроссовки adidas", "пылесос dyson", "смартфон xiaomi", "холодильник lg",
	"джинсы мужские", "платье вечернее", "apple watch", "наушники sony",
	"кроссовки женские", "ноутбук apple", "микроволновка", "стиральная машина",
	"велосипед горный", "самокат электрический", "airpods pro", "samsung galaxy",
	"кофе молотый", "чайник электрический", "игровая мышь", "клавиатура механическая",
}

var botQuery = "накрутка"
var botIP = "10.0.0.1"

var userIPs = []string{
	"5.3.4.1", "77.88.55.60", "213.180.193.3",
	"8.8.8.8", "1.1.1.1", "95.108.246.1",
	"194.87.0.1", "109.234.35.1", "46.17.41.1",
}

type Event struct {
	Query     string    `json:"query"`
	Timestamp time.Time `json:"timestamp"`
	UserID    string    `json:"user_id"`
	SourceIP  string    `json:"source_ip"`
}

func main() {
	brokers := strings.Split(config.EnvOr("KAFKA_BROKERS", "localhost:9092"), ",")
	topic := config.EnvOr("KAFKA_TOPIC", "search.events")

	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
	}
	defer w.Close()

	log.Printf("producer: sending events to %v topic=%s", brokers, topic)
	log.Println("producer: normal traffic")
	log.Println("producer: bot traffic")
	log.Println()

	ctx := context.Background()
	normalTick := time.NewTicker(100 * time.Millisecond) // 10 событиий
	botTick := time.NewTicker(20 * time.Millisecond)     // 50 событий
	statTick := time.NewTicker(5 * time.Second)

	var sent, botSent int64

	for {
		select {
		// нормальный запрос
		case <-normalTick.C:
			q := normalQueries[rand.IntN(len(normalQueries))]
			ip := userIPs[rand.IntN(len(userIPs))]
			if err := publish(ctx, w, q, ip, fmt.Sprintf("user-%d", rand.IntN(10000))); err != nil {
				log.Printf("publish error: %v", err)
			} else {
				sent++
			}

		// имитация ботов накрутки
		case <-botTick.C:
			if err := publish(ctx, w, botQuery, botIP, "bot-001"); err != nil {
				log.Printf("publish error: %v", err)
			} else {
				botSent++
			}

		// статистика для логов
		case <-statTick.C:
			log.Printf("sent: %d normal events, %d bot events (total %d)",
				sent, botSent, sent+botSent)
		}
	}
}

func publish(ctx context.Context, w *kafka.Writer, query, ip, userID string) error {
	e := Event{
		Query:     query,
		Timestamp: time.Now().UTC(),
		UserID:    userID,
		SourceIP:  ip,
	}
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return w.WriteMessages(ctx, kafka.Message{Value: data})
}

