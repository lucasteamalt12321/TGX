package telegram

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

type RealClient struct {
	appID    int
	appHash  string
	client   *telegram.Client
	api      *tg.Client
	session  string
	loggedIn bool
	mu       sync.Mutex
}

func NewRealClient(appID int, appHash string, sessionDir string) *RealClient {
	return &RealClient{
		appID:   appID,
		appHash: appHash,
		session: filepath.Join(sessionDir, "session.json"),
	}
}

func (c *RealClient) Connect(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Dir(c.session), 0700); err != nil {
		return fmt.Errorf("create session dir: %w", err)
	}

	storage := &session.FileStorage{
		Path: c.session,
	}

	c.client = telegram.NewClient(c.appID, c.appHash, telegram.Options{
		SessionStorage: storage,
	})

	return nil
}

func (c *RealClient) Run(ctx context.Context, f func(ctx context.Context) error) error {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}
	return c.client.Run(ctx, func(ctx context.Context) error {
		c.api = c.client.API()
		return f(ctx)
	})
}

func (c *RealClient) Close() error {
	return nil
}

func (c *RealClient) Login(ctx context.Context, phone string) error {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}

	return c.client.Run(ctx, func(ctx context.Context) error {
		c.api = c.client.API()

		codeAsk := func(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
			fmt.Print("Enter code: ")
			code, err := bufio.NewReader(os.Stdin).ReadString('\n')
			if err != nil {
				return "", err
			}
			return strings.TrimSpace(code), nil
		}

		flow := auth.NewFlow(
			auth.CodeOnly(phone, auth.CodeAuthenticatorFunc(codeAsk)),
			auth.SendCodeOptions{},
		)

		if err := flow.Run(ctx, c.client.Auth()); err != nil {
			return fmt.Errorf("auth flow: %w", err)
		}

		c.mu.Lock()
		c.loggedIn = true
		c.mu.Unlock()

		return nil
	})
}

func (c *RealClient) GetMe(ctx context.Context) (*User, error) {
	if c.api == nil {
		return nil, fmt.Errorf("not connected")
	}

	users, err := c.api.UsersGetUsers(ctx, []tg.InputUserClass{
		&tg.InputUserSelf{},
	})
	if err != nil {
		return nil, fmt.Errorf("get me: %w", err)
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("no user found")
	}

	u, ok := users[0].(*tg.User)
	if !ok {
		return nil, fmt.Errorf("unexpected user type")
	}

	return &User{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Phone:     u.Phone,
		Username:  u.Username,
	}, nil
}

func (c *RealClient) GetChats(ctx context.Context) ([]*Chat, error) {
	if c.api == nil {
		return nil, fmt.Errorf("not connected")
	}

	result, err := c.api.MessagesGetChats(ctx, []int64{})
	if err != nil {
		return nil, fmt.Errorf("get chats: %w", err)
	}

	var chats []*Chat
	switch r := result.(type) {
	case *tg.MessagesChats:
		for _, chat := range r.Chats {
			ch := parseChat(chat)
			if ch != nil {
				chats = append(chats, ch)
			}
		}
	case *tg.MessagesChatsSlice:
		for _, chat := range r.Chats {
			ch := parseChat(chat)
			if ch != nil {
				chats = append(chats, ch)
			}
		}
	}

	return chats, nil
}

func parseChat(chat tg.ChatClass) *Chat {
	switch c := chat.(type) {
	case *tg.Chat:
		return &Chat{ID: c.ID, Title: c.Title, Type: "group"}
	case *tg.Channel:
		chType := "channel"
		if c.Megagroup {
			chType = "supergroup"
		}
		return &Chat{ID: c.ID, Title: c.Title, Type: chType}
	}
	return nil
}

func (c *RealClient) GetMessages(ctx context.Context, chatID int64, limit int) ([]*Message, error) {
	if c.api == nil {
		return nil, fmt.Errorf("not connected")
	}

	inputPeer, err := c.resolveChat(ctx, chatID)
	if err != nil {
		return nil, err
	}

	result, err := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
		Peer:  inputPeer,
		Limit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	var msgs []*Message
	switch r := result.(type) {
	case *tg.MessagesMessages:
		for _, m := range r.Messages {
			if msg, ok := m.(*tg.Message); ok {
				text := ""
				if msg.Message != "" {
					text = msg.Message
				}
				msgs = append(msgs, &Message{
					ID:     int64(msg.ID),
					ChatID: chatID,
					Text:   text,
					Date:   int64(msg.Date),
				})
			}
		}
	case *tg.MessagesMessagesSlice:
		for _, m := range r.Messages {
			if msg, ok := m.(*tg.Message); ok {
				text := ""
				if msg.Message != "" {
					text = msg.Message
				}
				msgs = append(msgs, &Message{
					ID:     int64(msg.ID),
					ChatID: chatID,
					Text:   text,
					Date:   int64(msg.Date),
				})
			}
		}
	case *tg.MessagesChannelMessages:
		for _, m := range r.Messages {
			if msg, ok := m.(*tg.Message); ok {
				text := ""
				if msg.Message != "" {
					text = msg.Message
				}
				msgs = append(msgs, &Message{
					ID:     int64(msg.ID),
					ChatID: chatID,
					Text:   text,
					Date:   int64(msg.Date),
				})
			}
		}
	}

	return msgs, nil
}

func (c *RealClient) SendMessage(ctx context.Context, chatID int64, text string) error {
	if c.api == nil {
		return fmt.Errorf("not connected")
	}

	inputPeer, err := c.resolveChat(ctx, chatID)
	if err != nil {
		return err
	}

	_, err = c.api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
		Peer:     inputPeer,
		Message:  text,
		RandomID: generateRandomID(),
	})

	return err
}

func (c *RealClient) WaitMessage(ctx context.Context, chatID int64, timeout int) (*Message, error) {
	return nil, fmt.Errorf("timeout")
}

func (c *RealClient) resolveChat(ctx context.Context, chatID int64) (tg.InputPeerClass, error) {
	if c.api == nil {
		return nil, fmt.Errorf("not connected")
	}

	users, err := c.api.UsersGetUsers(ctx, []tg.InputUserClass{
		&tg.InputUser{UserID: chatID},
	})
	if err == nil && len(users) > 0 {
		if u, ok := users[0].(*tg.User); ok {
			return &tg.InputPeerUser{
				UserID:     u.ID,
				AccessHash: u.AccessHash,
			}, nil
		}
	}

	chats, err := c.api.MessagesGetChats(ctx, []int64{chatID})
	if err == nil {
		switch r := chats.(type) {
		case *tg.MessagesChats:
			for _, ch := range r.Chats {
				switch c := ch.(type) {
				case *tg.Chat:
					if c.ID == chatID {
						return &tg.InputPeerChat{ChatID: c.ID}, nil
					}
				case *tg.Channel:
					if c.ID == chatID {
						return &tg.InputPeerChannel{
							ChannelID:  c.ID,
							AccessHash: c.AccessHash,
						}, nil
					}
				}
			}
		}
	}

	return nil, fmt.Errorf("could not resolve chat %d", chatID)
}

func generateRandomID() int64 {
	return int64(os.Getpid()) ^ 0xDEADBEEF
}
