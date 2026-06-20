package chats

import (
	"context"
	"testing"

	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

func TestChatsList(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	svc := New(client, nil)

	if err := svc.List(context.Background(), false); err != nil {
		t.Fatalf("list: %v", err)
	}
}

func TestChatsListJSON(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	svc := New(client, nil)

	if err := svc.List(context.Background(), true); err != nil {
		t.Fatalf("list json: %v", err)
	}
}
