package telegram

import (
	"context"
	"fmt"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type BotClient struct {
	bot    *tgbotapi.BotAPI
	userID int64
}

func NewBotClient(token string) (*BotClient, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("create bot: %w", err)
	}

	return &BotClient{
		bot:    bot,
		userID: 0,
	}, nil
}

func (c *BotClient) Connect(ctx context.Context) error {
	return nil
}

func (c *BotClient) Close() error {
	return nil
}

func (c *BotClient) GetMe(ctx context.Context) (*User, error) {
	botUser := c.bot.Self
	return &User{
		ID:        int64(botUser.ID),
		FirstName: botUser.FirstName,
		LastName:  botUser.LastName,
		Phone:     "",
		Username:  botUser.UserName,
	}, nil
}

func (c *BotClient) GetChats(ctx context.Context) ([]*Chat, error) {
	return nil, fmt.Errorf("bot API does not support chat listing - use specific chat IDs")
}

func (c *BotClient) GetMessages(ctx context.Context, chatID int64, limit int) ([]*Message, error) {
	if limit <= 0 {
		limit = 10
	}

	cfg := tgbotapi.UpdateConfig{
		Offset:  0,
		Limit:   limit,
		Timeout: 1,
	}

	updates, err := c.bot.GetUpdates(cfg)
	if err != nil {
		return nil, fmt.Errorf("get updates: %w", err)
	}

	var msgs []*Message
	for _, update := range updates {
		if update.Message != nil && update.Message.Chat.ID == chatID {
			msgs = append(msgs, &Message{
				ID:       int64(update.Message.MessageID),
				ChatID:   update.Message.Chat.ID,
				SenderID: int64(update.Message.From.ID),
				Text:     update.Message.Text,
				Date:     int64(update.Message.Date),
			})
		}
	}

	return msgs, nil
}

func (c *BotClient) SendMessage(ctx context.Context, chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := c.bot.Send(msg)
	return err
}

func (c *BotClient) WaitMessage(ctx context.Context, chatID int64, timeout int) (*Message, error) {
	if timeout <= 0 {
		timeout = 30
	}

	cfg := tgbotapi.UpdateConfig{
		Offset:  0,
		Limit:   10,
		Timeout: timeout,
	}

	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	for time.Now().Before(deadline) {
		updates, err := c.bot.GetUpdates(cfg)
		if err != nil {
			return nil, fmt.Errorf("get updates: %w", err)
		}

		for _, update := range updates {
			cfg.Offset = update.UpdateID + 1
			if update.Message != nil && update.Message.Chat.ID == chatID {
				return &Message{
					ID:       int64(update.Message.MessageID),
					ChatID:   update.Message.Chat.ID,
					SenderID: int64(update.Message.From.ID),
					Text:     update.Message.Text,
					Date:     int64(update.Message.Date),
				}, nil
			}
		}

		time.Sleep(500 * time.Millisecond)
	}

	return nil, fmt.Errorf("timeout")
}
