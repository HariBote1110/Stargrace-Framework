package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

const (
	defaultSocketPath = "/tmp/stargrace.sock"
	defaultMessage    = "Hello Stargrace"
)

func main() {
	socketPath := flag.String("socket", defaultSocketPath, "接続先の Unix Domain Socket パス")
	message := flag.String("message", defaultMessage, "送信する文字列")
	retries := flag.Int("retries", 40, "接続リトライ回数")
	retryInterval := flag.Duration("retry-interval", 250*time.Millisecond, "接続リトライ間隔")
	flag.Parse()

	conn, err := dialWithRetry(*socketPath, *retries, *retryInterval)
	if err != nil {
		log.Fatalf("ソケット接続に失敗しました: %v", err)
	}
	defer conn.Close()

	if _, err := io.WriteString(conn, *message+"\n"); err != nil {
		log.Fatalf("メッセージ送信に失敗しました: %v", err)
	}

	log.Printf("メッセージを送信しました: %q", *message)
}

func dialWithRetry(socketPath string, retries int, retryInterval time.Duration) (net.Conn, error) {
	if retries < 0 {
		retries = 0
	}

	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		conn, err := net.Dial("unix", socketPath)
		if err == nil {
			return conn, nil
		}

		lastErr = err
		if attempt == retries {
			break
		}

		time.Sleep(retryInterval)
	}

	return nil, fmt.Errorf("リトライ上限に達しました: %w", lastErr)
}
