package messages

import (
	"context"
	"testing"

	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

func TestMessagesList(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	svc := New(client)

	if err := svc.List(context.Background(), 1001, false); err != nil {
		t.Fatalf("list: %v", err)
	}
}

func TestMessagesSend(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	svc := New(client)

	if err := svc.Send(context.Background(), 1001, "hello"); err != nil {
		t.Fatalf("send: %v", err)
	}
}
