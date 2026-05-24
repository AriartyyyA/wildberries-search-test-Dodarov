package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"ariiarty/search_top_wb/internal/antifraud"
	"ariiarty/search_top_wb/internal/api"
	"ariiarty/search_top_wb/internal/config"
	"ariiarty/search_top_wb/internal/consumer"
	"ariiarty/search_top_wb/internal/stoplist"
	"ariiarty/search_top_wb/internal/toplist"
)

func main() {
	kafkaBrokers := strings.Split(config.EnvOr("KAFKA_BROKERS", "localhost:9092"), ",")
	kafkaTopic := config.EnvOr("KAFKA_TOPIC", "search.events")
	kafkaGroup := config.EnvOr("KAFKA_GROUP", "search-top-consumer")
	addr := config.EnvOr("HTTP_ADDR", ":8080")

	fraudThreshold, _ := strconv.ParseInt(config.EnvOr("FRAUD_THRESHOLD", "10"), 10, 64)
	fraudWindow, _ := time.ParseDuration(config.EnvOr("FRAUD_WINDOW", "1m"))

	window := toplist.NewWindow()
	sl := stoplist.NewStopList()
	detector := antifraud.NewDetector(fraudThreshold, fraudWindow)

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			window.RebuildCache(sl.Snapshot())
		}
	}()

	c := consumer.NewConsumer(kafkaBrokers, kafkaTopic, kafkaGroup, func(query, sourceIP string) {
		if detector.Allow(sourceIP, query) {
			window.Add(query)
		} else {
			log.Printf("antifraud: blocked ip=%s query=%q", sourceIP, query)
		}
	})
	defer c.Close()

	srv := &http.Server{
		Addr:         addr,
		Handler:      api.NewHandler(window, sl),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

