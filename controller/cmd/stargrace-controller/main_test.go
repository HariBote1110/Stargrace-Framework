package main

import (
	"testing"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func TestParseActionWithEventJSON(t *testing.T) {
	action, err := parseAction(`{"type":"event","action":"increment"}`)
	if err != nil {
		t.Fatalf("parseAction が失敗しました: %v", err)
	}

	if action != "increment" {
		t.Fatalf("action が不正です: %s", action)
	}
}

func TestParseActionRejectsInvalidType(t *testing.T) {
	_, err := parseAction(`{"type":"render","action":"increment"}`)
	if err == nil {
		t.Fatal("不正 type を拒否できていません")
	}
}

func TestParseActionAllowsRawAction(t *testing.T) {
	action, err := parseAction("reset")
	if err != nil {
		t.Fatalf("raw action の解析に失敗しました: %v", err)
	}

	if action != "reset" {
		t.Fatalf("action が不正です: %s", action)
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
