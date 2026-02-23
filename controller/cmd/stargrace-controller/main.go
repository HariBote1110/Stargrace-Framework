package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"time"

	"github.com/yuki/stargrace-framework/controller/stargrace/ui"
)

const (
	defaultSocketPath = "/tmp/stargrace.sock"
	defaultMessage    = "Hello Stargrace"
	defaultMode       = "render"
)

func main() {
	socketPath := flag.String("socket", defaultSocketPath, "接続先の Unix Domain Socket パス")
	message := flag.String("message", defaultMessage, "表示する本文")
	mode := flag.String("mode", defaultMode, "送信モード: render または text")
	retries := flag.Int("retries", 40, "接続リトライ回数")
	retryInterval := flag.Duration("retry-interval", 250*time.Millisecond, "接続リトライ間隔")
	flag.Parse()

	conn, err := dialWithRetry(*socketPath, *retries, *retryInterval)
	if err != nil {
		log.Fatalf("ソケット接続に失敗しました: %v", err)
	}
	defer conn.Close()

	payload, err := buildPayload(*mode, *message)
	if err != nil {
		log.Fatalf("送信データの構築に失敗しました: %v", err)
	}

	if _, err := io.WriteString(conn, string(payload)+"\n"); err != nil {
		log.Fatalf("送信に失敗しました: %v", err)
	}

	log.Printf("送信完了 mode=%s size=%d", *mode, len(payload))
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

func buildPayload(mode, message string) ([]byte, error) {
	switch strings.ToLower(mode) {
	case "text":
		return []byte(message), nil
	case "render", "sdui":
		return buildRenderPayload(message)
	default:
		return nil, fmt.Errorf("不明なモードです: %s", mode)
	}
}

func buildRenderPayload(message string) ([]byte, error) {
	document := ui.Document(
		ui.VStack(
			ui.Text("Stargrace Phase 2").ID("title"),
			ui.Text(message).ID("body"),
			ui.HStack(
				ui.Button("Primary").Action("primary_tap"),
				ui.Button("Secondary").Action("secondary_tap"),
			).ID("actions").Spacing(12),
		).ID("root").Spacing(16),
	)

	return json.Marshal(document)
}
