package automation

import (
	"context"
	"testing"

	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

func TestWait(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	svc := New(client)

	if err := svc.Wait(context.Background(), 1001, 1, false); err != nil {
		t.Fatalf("wait: %v", err)
	}
}

func TestAsk(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	svc := New(client)

	if err := svc.Ask(context.Background(), 1001, "/start", 1, false); err != nil {
		t.Fatalf("ask: %v", err)
	}
}

func TestAssert(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	svc := New(client)

	if err := svc.Assert(context.Background(), 1001, "Hello", false); err != nil {
		t.Fatalf("assert: %v", err)
	}
}

func TestLast(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	svc := New(client)

	if err := svc.Last(context.Background(), 1001, 3, false); err != nil {
		t.Fatalf("last: %v", err)
	}
}
