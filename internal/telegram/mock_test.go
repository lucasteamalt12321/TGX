package telegram

import (
	"context"
	"testing"
)

func TestMockClient(t *testing.T) {
	dir := t.TempDir()
	c := NewMockClient(dir)

	if err := c.Connect(context.Background()); err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer c.Close()

	t.Run("GetMe_not_logged_in", func(t *testing.T) {
		_, err := c.GetMe(context.Background())
		if err == nil {
			t.Error("expected error when not logged in")
		}
	})

	t.Run("Login", func(t *testing.T) {
		user, err := c.Login(context.Background(), "+1234567890")
		if err != nil {
			t.Fatalf("login: %v", err)
		}
		if user.FirstName != "Test" {
			t.Errorf("expected first name 'Test', got '%s'", user.FirstName)
		}
	})

	t.Run("GetMe", func(t *testing.T) {
		user, err := c.GetMe(context.Background())
		if err != nil {
			t.Fatalf("getme: %v", err)
		}
		if user.ID == 0 {
			t.Error("expected non-zero user ID")
		}
	})

	t.Run("GetChats", func(t *testing.T) {
		chats, err := c.GetChats(context.Background())
		if err != nil {
			t.Fatalf("getchats: %v", err)
		}
		if len(chats) == 0 {
			t.Error("expected chats")
		}
	})

	t.Run("GetMessages", func(t *testing.T) {
		msgs, err := c.GetMessages(context.Background(), 1001, 10)
		if err != nil {
			t.Fatalf("getmessages: %v", err)
		}
		if len(msgs) == 0 {
			t.Error("expected messages")
		}
	})

	t.Run("SendMessage", func(t *testing.T) {
		err := c.SendMessage(context.Background(), 1001, "test")
		if err != nil {
			t.Fatalf("sendmessage: %v", err)
		}
	})
}
