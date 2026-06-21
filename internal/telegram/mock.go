package telegram

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type mockSession struct {
	loggedIn bool
	user     *User
}

type MockClient struct {
	mu      sync.Mutex
	session *mockSession
	dataDir string
}

func NewMockClient(dataDir string) *MockClient {
	return &MockClient{
		dataDir: dataDir,
		session: &mockSession{},
	}
}

func (c *MockClient) Connect(ctx context.Context) error {
	return os.MkdirAll(c.dataDir, 0700)
}

func (c *MockClient) Close() error {
	return nil
}

func (c *MockClient) GetMe(ctx context.Context) (*User, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.session.loggedIn {
		return nil, fmt.Errorf("not logged in")
	}

	return c.session.user, nil
}

func (c *MockClient) Login(ctx context.Context, phone string) (*User, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.session.loggedIn = true
	c.session.user = &User{
		ID:        int64(rand.Intn(1000000)),
		FirstName: "Test",
		LastName:  "User",
		Phone:     phone,
		Username:  "testuser",
	}

	return c.session.user, nil
}

func (c *MockClient) GetChats(ctx context.Context) ([]*Chat, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.session.loggedIn {
		return nil, fmt.Errorf("not logged in")
	}

	chats := []*Chat{
		{ID: 1001, Title: "Friends", Type: "private"},
		{ID: 1002, Title: "Go Developers", Type: "group"},
		{ID: 1003, Title: "TGX Testing", Type: "supergroup"},
	}

	return chats, nil
}

func (c *MockClient) GetMessages(ctx context.Context, chatID int64, limit int) ([]*Message, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.session.loggedIn {
		return nil, fmt.Errorf("not logged in")
	}

	now := time.Now().Unix()
	msgs := []*Message{
		{ID: 1, ChatID: chatID, SenderID: 100, Text: "Hello!", Date: now - 3600},
		{ID: 2, ChatID: chatID, SenderID: 200, Text: "Hi there!", Date: now - 1800},
		{ID: 3, ChatID: chatID, SenderID: 100, Text: "How are you?", Date: now},
	}

	if limit > 0 && limit < len(msgs) {
		msgs = msgs[len(msgs)-limit:]
	}

	return msgs, nil
}

func (c *MockClient) SendMessage(ctx context.Context, chatID int64, text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.session.loggedIn {
		return fmt.Errorf("not logged in")
	}

	return nil
}

func (c *MockClient) WaitMessage(ctx context.Context, chatID int64, timeout int) (*Message, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.session.loggedIn {
		return nil, fmt.Errorf("not logged in")
	}

	return nil, fmt.Errorf("timeout")
}

var _ Client = (*MockClient)(nil)

func GetSessionDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".tgx"
	}
	return filepath.Join(home, ".tgx")
}
