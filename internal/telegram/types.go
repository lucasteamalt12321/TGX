package telegram

import "context"

type User struct {
	ID        int64
	FirstName string
	LastName  string
	Phone     string
	Username  string
}

type Chat struct {
	ID    int64
	Title string
	Type  string
}

type Message struct {
	ID       int64
	ChatID   int64
	SenderID int64
	Text     string
	Date     int64
}

type Client interface {
	Connect(ctx context.Context) error
	Close() error
	GetMe(ctx context.Context) (*User, error)
	GetChats(ctx context.Context) ([]*Chat, error)
	GetMessages(ctx context.Context, chatID int64, limit int) ([]*Message, error)
	SendMessage(ctx context.Context, chatID int64, text string) error
	WaitMessage(ctx context.Context, chatID int64, timeout int) (*Message, error)
}
