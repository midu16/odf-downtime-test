package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	dataFile     = "/app/data/dummy.txt"
	writeInterval = 10 * time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.Println("odf-downtime-test started, writing to", dataFile, "every", writeInterval)

	ticker := time.NewTicker(writeInterval)
	defer ticker.Stop()

	writeAndRead()
	for {
		select {
		case <-ctx.Done():
			log.Println("shutdown signal received, exiting")
			return
		case <-ticker.C:
			writeAndRead()
		}
	}
}

func writeAndRead() {
	ts := time.Now().Format(time.RFC3339Nano)
	line := fmt.Sprintf("Hello midu! %s\n", ts)

	f, err := os.OpenFile(dataFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("[ERROR] open for write: %v", err)
		return
	}
	if _, err := f.WriteString(line); err != nil {
		log.Printf("[ERROR] write: %v", err)
		f.Close()
		return
	}
	if err := f.Sync(); err != nil {
		log.Printf("[ERROR] fsync: %v", err)
	}
	f.Close()

	data, err := os.ReadFile(dataFile)
	if err != nil {
		log.Printf("[ERROR] read: %v", err)
		return
	}
	fmt.Print(string(data))
	log.Printf("[OK] write cycle completed at %s", ts)
}
