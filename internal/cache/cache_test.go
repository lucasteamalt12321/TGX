package cache

import (
	"testing"
	"time"
)

func TestCacheOperations(t *testing.T) {
	dir := t.TempDir()
	c, err := New(dir + "/test.db")
	if err != nil {
		t.Fatalf("failed to create cache: %v", err)
	}
	defer c.Close()

	t.Run("Chats", func(t *testing.T) {
		chat := &Chat{
			ID:        123,
			Title:     "Test Chat",
			Type:      "private",
			UpdatedAt: time.Now(),
		}

		if err := c.SaveChat(chat); err != nil {
			t.Fatalf("save chat: %v", err)
		}

		chats, err := c.GetChats()
		if err != nil {
			t.Fatalf("get chats: %v", err)
		}

		if len(chats) != 1 {
			t.Fatalf("expected 1 chat, got %d", len(chats))
		}

		if chats[0].Title != "Test Chat" {
			t.Errorf("expected title 'Test Chat', got '%s'", chats[0].Title)
		}
	})

	t.Run("Messages", func(t *testing.T) {
		msg := &Message{
			ID:     456,
			ChatID: 123,
			Text:   "Hello World",
			Date:   time.Now(),
		}

		if err := c.SaveMessage(msg); err != nil {
			t.Fatalf("save message: %v", err)
		}

		msgs, err := c.GetMessages(123, 10)
		if err != nil {
			t.Fatalf("get messages: %v", err)
		}

		if len(msgs) != 1 {
			t.Fatalf("expected 1 message, got %d", len(msgs))
		}

		if msgs[0].Text != "Hello World" {
			t.Errorf("expected text 'Hello World', got '%s'", msgs[0].Text)
		}
	})

	t.Run("Settings", func(t *testing.T) {
		if err := c.SetSetting("theme", "dark"); err != nil {
			t.Fatalf("set setting: %v", err)
		}

		val, err := c.GetSetting("theme")
		if err != nil {
			t.Fatalf("get setting: %v", err)
		}

		if val != "dark" {
			t.Errorf("expected 'dark', got '%s'", val)
		}
	})
}
