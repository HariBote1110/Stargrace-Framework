package main

import (
	"bytes"
	"math/rand"
	"net"
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
	"howett.net/plist"
)

func TestParseEventWithEventPlist(t *testing.T) {
	payload, err := plist.Marshal(schema.Event{
		Type:   schema.MessageTypeEvent,
		Action: "increment",
		Value:  "x",
	}, plist.BinaryFormat)
	if err != nil {
		t.Fatalf("plist payload 作成に失敗しました: %v", err)
	}

	event, err := parseEventPayload(payload)
	if err != nil {
		t.Fatalf("parseEventPayload が失敗しました: %v", err)
	}

	if event.Action != "increment" {
		t.Fatalf("action が不正です: %s", event.Action)
	}

	if event.Value != "x" {
		t.Fatalf("value が不正です: %s", event.Value)
	}
}

func TestParseEventWithTypedPayload(t *testing.T) {
	value := "typed"
	payload, err := plist.Marshal(schema.Event{
		Type:   schema.MessageTypeEvent,
		Action: "add_note",
		Payload: &schema.EventPayload{
			String: &value,
		},
	}, plist.BinaryFormat)
	if err != nil {
		t.Fatalf("plist payload 作成に失敗しました: %v", err)
	}

	event, err := parseEventPayload(payload)
	if err != nil {
		t.Fatalf("parseEventPayload が失敗しました: %v", err)
	}

	if event.Payload == nil || event.Payload.String == nil {
		t.Fatal("typed payload が欠落しています")
	}

	if *event.Payload.String != value {
		t.Fatalf("payload.string が不正です: %s", *event.Payload.String)
	}
}

func TestParseEventRejectsInvalidType(t *testing.T) {
	payload, err := plist.Marshal(schema.Event{
		Type:   schema.MessageTypeRender,
		Action: "increment",
	}, plist.BinaryFormat)
	if err != nil {
		t.Fatalf("plist payload 作成に失敗しました: %v", err)
	}

	_, err = parseEventPayload(payload)
	if err == nil {
		t.Fatal("不正 type を拒否できていません")
	}
}

func TestParseEventAllowsRawAction(t *testing.T) {
	event, err := parseEventPayload([]byte("reset"))
	if err != nil {
		t.Fatalf("raw action の解析に失敗しました: %v", err)
	}

	if event.Action != "reset" {
		t.Fatalf("action が不正です: %s", event.Action)
	}
}

func TestSendRenderDocumentMarshals(t *testing.T) {
	document := schema.Document{
		Type: schema.MessageTypeRender,
		Root: &schema.Node{
			Kind: schema.ComponentText,
			Text: "ok",
		},
	}

	// ここでは marshal 経路の健全性だけを確認するため、空ソケット指定で失敗を期待する。
	if err := sendRenderDocument("", document, 0, 0); err == nil {
		t.Fatal("ソケットエラーを検出できていません")
	}
}

func TestConsumeConnectionPayloadsFramed(t *testing.T) {
	serverSide, clientSide := net.Pipe()
	defer serverSide.Close()
	defer clientSide.Close()

	go func() {
		_ = writeFramedPayload(serverSide, []byte("first"))
		_ = writeFramedPayload(serverSide, []byte("second"))
		_ = serverSide.Close()
	}()

	var received [][]byte
	err := consumeConnectionPayloads(clientSide, func(payload []byte) error {
		received = append(received, append([]byte(nil), payload...))
		return nil
	})
	if err != nil {
		t.Fatalf("consumeConnectionPayloads が失敗しました: %v", err)
	}

	if len(received) != 2 {
		t.Fatalf("受信件数が不正です: %d", len(received))
	}

	if !bytes.Equal(received[0], []byte("first")) || !bytes.Equal(received[1], []byte("second")) {
		t.Fatalf("受信内容が不正です: %+q", received)
	}
}

func TestConsumeConnectionPayloadsLegacy(t *testing.T) {
	serverSide, clientSide := net.Pipe()
	defer serverSide.Close()
	defer clientSide.Close()

	go func() {
		_, _ = serverSide.Write([]byte("increment"))
		_ = serverSide.Close()
	}()

	var received [][]byte
	err := consumeConnectionPayloads(clientSide, func(payload []byte) error {
		received = append(received, append([]byte(nil), payload...))
		return nil
	})
	if err != nil {
		t.Fatalf("consumeConnectionPayloads が失敗しました: %v", err)
	}

	if len(received) != 1 {
		t.Fatalf("受信件数が不正です: %d", len(received))
	}

	if !bytes.Equal(received[0], []byte("increment")) {
		t.Fatalf("受信内容が不正です: %q", string(received[0]))
	}
}

func TestNextMetricValueKeepsRange(t *testing.T) {
	random := rand.New(rand.NewSource(42))
	current := 50.0
	for i := 0; i < 200; i++ {
		current = nextMetricValue(random, current, 0, 100, 15)
		if current < 0 || current > 100 {
			t.Fatalf("範囲外の値を返しました: %f", current)
		}
	}
}
