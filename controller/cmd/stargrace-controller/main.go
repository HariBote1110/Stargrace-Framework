package main

import (
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/yuki/stargrace-framework/controller/stargrace/runtime"
	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
	"github.com/yuki/stargrace-framework/controller/stargrace/ui"
	"howett.net/plist"
)

const (
	defaultSocketPath      = "/tmp/stargrace.sock"
	defaultEventSocketPath = "/tmp/stargrace-events.sock"
	defaultMessage         = "Stargrace Counter"
	defaultMode            = "counter"
	maxFramePayloadSize    = 16 * 1024 * 1024
)

func main() {
	socketPath := flag.String("socket", defaultSocketPath, "接続先の Unix Domain Socket パス")
	eventSocketPath := flag.String("event-socket", defaultEventSocketPath, "イベント受信用 Unix Domain Socket パス")
	message := flag.String("message", defaultMessage, "表示する本文またはタイトル")
	mode := flag.String("mode", defaultMode, "送信モード: counter, linechart, linechart-fixed, linechart-stretch, dashboard, taskmanager, workbench, render, text")
	chartXAxisMode := flag.String("chart-x-axis-mode", runtime.LineChartXAxisModeStretch, "linechart の横軸モード: stretch, fixed")
	chartXAxisWindow := flag.Int("chart-x-axis-window", 60, "linechart の横軸サンプル幅")
	retries := flag.Int("retries", 40, "接続リトライ回数")
	retryInterval := flag.Duration("retry-interval", 250*time.Millisecond, "接続リトライ間隔")
	flag.Parse()

	if err := run(*mode, *socketPath, *eventSocketPath, *message, *chartXAxisMode, *chartXAxisWindow, *retries, *retryInterval); err != nil {
		log.Fatalf("実行に失敗しました: %v", err)
	}
}

func run(mode, socketPath, eventSocketPath, message, chartXAxisMode string, chartXAxisWindow, retries int, retryInterval time.Duration) error {
	switch strings.ToLower(mode) {
	case "text":
		if err := sendPayloadWithRetry(socketPath, []byte(message), retries, retryInterval); err != nil {
			return err
		}
		log.Printf("送信完了 mode=%s", mode)
		return nil
	case "render", "sdui":
		payload, err := buildRenderPayload(message)
		if err != nil {
			return fmt.Errorf("render payload 構築に失敗: %w", err)
		}
		if err := sendPayloadWithRetry(socketPath, payload, retries, retryInterval); err != nil {
			return err
		}
		log.Printf("送信完了 mode=%s size=%d", mode, len(payload))
		return nil
	case "counter", "interactive":
		return runCounterMode(socketPath, eventSocketPath, message, retries, retryInterval)
	case "linechart", "chart":
		return runLineChartMode(socketPath, message, chartXAxisMode, chartXAxisWindow, retries, retryInterval)
	case "linechart-fixed", "chart-fixed":
		return runLineChartMode(socketPath, message, runtime.LineChartXAxisModeFixed, chartXAxisWindow, retries, retryInterval)
	case "linechart-stretch", "chart-stretch":
		return runLineChartMode(socketPath, message, runtime.LineChartXAxisModeStretch, chartXAxisWindow, retries, retryInterval)
	case "dashboard":
		return runDashboardMode(socketPath, message, retries, retryInterval)
	case "taskmanager", "tm":
		return runTaskManagerMode(socketPath, eventSocketPath, message, retries, retryInterval)
	case "workbench":
		return runWorkbenchMode(socketPath, eventSocketPath, message, retries, retryInterval)
	default:
		return fmt.Errorf("不明なモードです: %s", mode)
	}
}

type persistentRenderSender struct {
	socketPath    string
	retries       int
	retryInterval time.Duration
	conn          net.Conn
}

func newPersistentRenderSender(socketPath string, retries int, retryInterval time.Duration) *persistentRenderSender {
	return &persistentRenderSender{
		socketPath:    socketPath,
		retries:       retries,
		retryInterval: retryInterval,
	}
}

func (s *persistentRenderSender) SendDocument(document schema.Document) error {
	payload, err := plist.Marshal(document, plist.BinaryFormat)
	if err != nil {
		return fmt.Errorf("ドキュメント plist 化に失敗: %w", err)
	}

	return s.sendPayload(payload)
}

func (s *persistentRenderSender) SendPatch(document schema.PatchDocument) error {
	payload, err := plist.Marshal(document, plist.BinaryFormat)
	if err != nil {
		return fmt.Errorf("差分ドキュメント plist 化に失敗: %w", err)
	}

	return s.sendPayload(payload)
}

func (s *persistentRenderSender) sendPayload(payload []byte) error {
	if err := s.ensureConnected(); err != nil {
		return err
	}

	if err := writeFramedPayload(s.conn, payload); err == nil {
		return nil
	}

	_ = s.Close()
	if err := s.ensureConnected(); err != nil {
		return err
	}

	return writeFramedPayload(s.conn, payload)
}

func (s *persistentRenderSender) ensureConnected() error {
	if s.conn != nil {
		return nil
	}

	conn, err := dialWithRetry(s.socketPath, s.retries, s.retryInterval)
	if err != nil {
		return fmt.Errorf("ソケット接続に失敗しました: %w", err)
	}

	s.conn = conn
	return nil
}

func (s *persistentRenderSender) Close() error {
	if s.conn == nil {
		return nil
	}

	err := s.conn.Close()
	s.conn = nil
	return err
}

func runCounterMode(socketPath, eventSocketPath, title string, retries int, retryInterval time.Duration) error {
	sender := newPersistentRenderSender(socketPath, retries, retryInterval)
	defer sender.Close()

	app := runtime.NewCounterApp(title)
	if err := sender.SendDocument(app.RenderDocument()); err != nil {
		return fmt.Errorf("初回レンダリング送信に失敗: %w", err)
	}

	log.Printf("counter mode 起動: event_socket=%s", eventSocketPath)
	return serveEvents(eventSocketPath, func(event schema.Event) error {
		if !app.ApplyEvent(event) {
			log.Printf("未対応アクションを受信しました: %s", event.Action)
			return nil
		}

		log.Printf("イベント受信: action=%s count=%d", event.Action, app.Count())
		if err := sender.SendDocument(app.RenderDocument()); err != nil {
			return fmt.Errorf("再レンダリング送信に失敗: %w", err)
		}
		return nil
	})
}

func runLineChartMode(socketPath, title, xAxisMode string, xAxisWindow, retries int, retryInterval time.Duration) error {
	sender := newPersistentRenderSender(socketPath, retries, retryInterval)
	defer sender.Close()

	app := runtime.NewLineChartApp(title, 60)
	app.SetXAxisMode(xAxisMode)
	app.SetXAxisWindow(xAxisWindow)
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	cpuValue := 35.0 + random.Float64()*25.0
	memoryValue := 45.0 + random.Float64()*20.0

	app.PushSamples(map[string]float64{
		"cpu":    cpuValue,
		"memory": memoryValue,
	})
	if err := sender.SendDocument(app.RenderDocument()); err != nil {
		return fmt.Errorf("linechart 初回レンダリング送信に失敗: %w", err)
	}

	log.Printf(
		"linechart mode 起動: interval=1s series=cpu,memory x_axis_mode=%s x_axis_window=%d",
		app.XAxisMode(),
		app.XAxisWindow(),
	)
	updateLoop := runtime.NewPeriodicLoop(time.Second)
	if err := updateLoop.Run(context.Background(), func() error {
		cpuValue = nextMetricValue(random, cpuValue, 0, 100, 12)
		memoryValue = nextMetricValue(random, memoryValue, 0, 100, 7)
		app.PushSamples(map[string]float64{
			"cpu":    cpuValue,
			"memory": memoryValue,
		})
		if err := sender.SendPatch(app.RenderPatchDocument()); err != nil {
			return fmt.Errorf("linechart 差分更新送信に失敗: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("linechart 更新ループに失敗: %w", err)
	}

	return nil
}

func runDashboardMode(socketPath, title string, retries int, retryInterval time.Duration) error {
	sender := newPersistentRenderSender(socketPath, retries, retryInterval)
	defer sender.Close()

	app := runtime.NewDashboardApp(title)
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	app.Update(random)
	if err := sender.SendDocument(app.RenderDocument()); err != nil {
		return fmt.Errorf("dashboard 初回レンダリング送信に失敗: %w", err)
	}

	log.Printf("dashboard mode 起動: interval=1s")
	updateLoop := runtime.NewPeriodicLoop(time.Second)
	if err := updateLoop.Run(context.Background(), func() error {
		app.Update(random)
		if err := sender.SendPatch(app.RenderPatchDocument()); err != nil {
			return fmt.Errorf("dashboard 差分更新送信に失敗: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("dashboard 更新ループに失敗: %w", err)
	}

	return nil
}

func runTaskManagerMode(socketPath, eventSocketPath, title string, retries int, retryInterval time.Duration) error {
	sender := newPersistentRenderSender(socketPath, retries, retryInterval)
	defer sender.Close()

	app := runtime.NewTaskManagerApp(title, 60)
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	app.Update(random)
	if err := sender.SendDocument(app.RenderDocument()); err != nil {
		return fmt.Errorf("taskmanager 初回レンダリング送信に失敗: %w", err)
	}

	var stateMu sync.Mutex
	go func() {
		if err := serveEvents(eventSocketPath, func(event schema.Event) error {
			stateMu.Lock()
			defer stateMu.Unlock()

			if !app.ApplyEvent(event) {
				log.Printf("taskmanager 未対応アクションを受信しました: %s", event.Action)
				return nil
			}

			patch := app.RenderPatchDocument()
			if len(patch.Updates) == 0 {
				return nil
			}
			if err := sender.SendPatch(patch); err != nil {
				return fmt.Errorf("taskmanager タブ切替送信に失敗: %w", err)
			}
			return nil
		}); err != nil {
			log.Printf("taskmanager イベントループに失敗: %v", err)
		}
	}()

	log.Printf("taskmanager mode 起動: interval=1s event_socket=%s", eventSocketPath)
	updateLoop := runtime.NewPeriodicLoop(time.Second)
	if err := updateLoop.Run(context.Background(), func() error {
		stateMu.Lock()
		defer stateMu.Unlock()

		app.Update(random)
		if err := sender.SendPatch(app.RenderPatchDocument()); err != nil {
			return fmt.Errorf("taskmanager 差分更新送信に失敗: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("taskmanager 更新ループに失敗: %w", err)
	}

	return nil
}

func runWorkbenchMode(socketPath, eventSocketPath, title string, retries int, retryInterval time.Duration) error {
	sender := newPersistentRenderSender(socketPath, retries, retryInterval)
	defer sender.Close()

	app := runtime.NewWorkbenchApp(title)
	if err := sender.SendDocument(app.RenderDocument()); err != nil {
		return fmt.Errorf("workbench 初回レンダリング送信に失敗: %w", err)
	}

	log.Printf("workbench mode 起動: event_socket=%s", eventSocketPath)
	return serveEvents(eventSocketPath, func(event schema.Event) error {
		if !app.ApplyEvent(event) {
			log.Printf("未対応アクションを受信しました: %s", event.Action)
			return nil
		}

		patch := app.RenderPatchDocument()
		if len(patch.Updates) == 0 {
			return nil
		}
		if err := sender.SendPatch(patch); err != nil {
			return fmt.Errorf("workbench 差分更新送信に失敗: %w", err)
		}
		return nil
	})
}

func nextMetricValue(random *rand.Rand, current, min, max, maxDelta float64) float64 {
	delta := (random.Float64()*2 - 1) * maxDelta
	next := current + delta
	if next < min {
		return min
	}
	if next > max {
		return max
	}
	return next
}

func sendRenderDocument(socketPath string, document schema.Document, retries int, retryInterval time.Duration) error {
	payload, err := plist.Marshal(document, plist.BinaryFormat)
	if err != nil {
		return fmt.Errorf("ドキュメント plist 化に失敗: %w", err)
	}

	return sendPayloadWithRetry(socketPath, payload, retries, retryInterval)
}

func sendPayloadWithRetry(socketPath string, payload []byte, retries int, retryInterval time.Duration) error {
	conn, err := dialWithRetry(socketPath, retries, retryInterval)
	if err != nil {
		return fmt.Errorf("ソケット接続に失敗しました: %w", err)
	}
	defer conn.Close()

	if err := writeAll(conn, payload); err != nil {
		return fmt.Errorf("送信に失敗しました: %w", err)
	}

	return nil
}

func writeAll(writer io.Writer, payload []byte) error {
	written := 0
	for written < len(payload) {
		n, err := writer.Write(payload[written:])
		if err != nil {
			return err
		}
		written += n
	}
	return nil
}

func writeFramedPayload(writer io.Writer, payload []byte) error {
	if len(payload) == 0 {
		return errors.New("空ペイロードは送信できません")
	}
	if len(payload) > maxFramePayloadSize {
		return fmt.Errorf("ペイロードサイズが上限を超えています: %d", len(payload))
	}

	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(payload)))
	if err := writeAll(writer, header); err != nil {
		return err
	}

	return writeAll(writer, payload)
}

func consumeConnectionPayloads(conn net.Conn, onPayload func(payload []byte) error) error {
	var hasProcessedFrame bool

	for {
		header := make([]byte, 4)
		readBytes, err := readAtLeast(conn, header, 4)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			if errors.Is(err, io.ErrUnexpectedEOF) {
				if hasProcessedFrame {
					return err
				}

				legacyPayload := append([]byte{}, header[:readBytes]...)
				tail, readErr := io.ReadAll(conn)
				if readErr != nil {
					return readErr
				}
				legacyPayload = append(legacyPayload, tail...)
				if len(legacyPayload) == 0 {
					return nil
				}
				return onPayload(legacyPayload)
			}
			return err
		}

		frameSize := int(binary.BigEndian.Uint32(header))
		if frameSize <= 0 || frameSize > maxFramePayloadSize {
			if hasProcessedFrame {
				return fmt.Errorf("不正なフレームサイズ: %d", frameSize)
			}

			legacyPayload := append([]byte{}, header...)
			tail, readErr := io.ReadAll(conn)
			if readErr != nil {
				return readErr
			}
			legacyPayload = append(legacyPayload, tail...)
			if len(legacyPayload) == 0 {
				return nil
			}
			return onPayload(legacyPayload)
		}

		payload := make([]byte, frameSize)
		if _, err := io.ReadFull(conn, payload); err != nil {
			return err
		}

		hasProcessedFrame = true
		if err := onPayload(payload); err != nil {
			return err
		}
	}
}

func readAtLeast(reader io.Reader, buffer []byte, min int) (int, error) {
	offset := 0
	for offset < min {
		readCount, err := reader.Read(buffer[offset:])
		if readCount > 0 {
			offset += readCount
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				if offset == 0 {
					return 0, io.EOF
				}
				return offset, io.ErrUnexpectedEOF
			}
			return offset, err
		}
	}

	return offset, nil
}

func serveEvents(eventSocketPath string, handler func(event schema.Event) error) error {
	if eventSocketPath == "" {
		return errors.New("event socket path が空です")
	}

	if err := os.Remove(eventSocketPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("既存イベントソケット削除に失敗: %w", err)
	}

	listener, err := net.Listen("unix", eventSocketPath)
	if err != nil {
		return fmt.Errorf("イベントソケット待受に失敗: %w", err)
	}
	defer listener.Close()
	defer func() {
		_ = os.Remove(eventSocketPath)
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("イベント接続受理に失敗: %w", err)
		}

		if err := consumeConnectionPayloads(conn, func(payload []byte) error {
			if len(payload) == 0 {
				return nil
			}

			event, parseErr := parseEventPayload(payload)
			if parseErr != nil {
				log.Printf("イベント解析に失敗しました: %v", parseErr)
				return nil
			}

			if handlerErr := handler(event); handlerErr != nil {
				log.Printf("イベント処理に失敗しました: %v", handlerErr)
			}
			return nil
		}); err != nil {
			log.Printf("イベント接続処理に失敗しました: %v", err)
		}

		_ = conn.Close()
	}
}

func parseEventPayload(payload []byte) (schema.Event, error) {
	var event schema.Event
	if _, err := plist.Unmarshal(payload, &event); err == nil {
		if event.Type != "" && event.Type != schema.MessageTypeEvent {
			return schema.Event{}, fmt.Errorf("不正なイベント type: %s", event.Type)
		}
		event.Action = strings.TrimSpace(event.Action)
		if event.Action == "" {
			return schema.Event{}, errors.New("action が空です")
		}
		event.Value = strings.TrimSpace(event.Value)
		if event.Value == "" && event.Payload != nil && event.Payload.String != nil {
			event.Value = strings.TrimSpace(*event.Payload.String)
		}
		event.Type = schema.MessageTypeEvent
		return event, nil
	}

	if !utf8.Valid(payload) {
		return schema.Event{}, errors.New("未対応のイベント形式です")
	}

	action := strings.TrimSpace(string(payload))
	if action == "" {
		return schema.Event{}, errors.New("action が空です")
	}

	return schema.Event{
		Type:   schema.MessageTypeEvent,
		Action: action,
	}, nil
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

func buildRenderPayload(message string) ([]byte, error) {
	document := ui.Document(
		ui.VStack(
			ui.Text("Stargrace Render Mode").ID("title"),
			ui.Text(message).ID("body"),
			ui.HStack(
				ui.Button("Primary").Action("primary_tap"),
				ui.Button("Secondary").Action("secondary_tap"),
			).ID("actions").Spacing(12),
		).ID("root").Spacing(16),
	)

	return plist.Marshal(document, plist.BinaryFormat)
}
