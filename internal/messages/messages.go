package messages

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

type Service struct {
	client telegram.Client
}

func New(client telegram.Client) *Service {
	return &Service{client: client}
}

type MessageJSON struct {
	ID     int64  `json:"id"`
	ChatID int64  `json:"chat_id"`
	Text   string `json:"text"`
	Date   string `json:"date"`
}

func (s *Service) List(ctx context.Context, chatID int64, outputJSON bool) error {
	msgs, err := s.client.GetMessages(ctx, chatID, 50)
	if err != nil {
		return fmt.Errorf("get messages: %w", err)
	}

	var result []MessageJSON
	for _, msg := range msgs {
		result = append(result, MessageJSON{
			ID:     msg.ID,
			ChatID: msg.ChatID,
			Text:   msg.Text,
			Date:   fmt.Sprintf("%d", msg.Date),
		})
	}

	if outputJSON {
		return s.printJSON(result)
	}

	return s.printTable(result)
}

func (s *Service) Send(ctx context.Context, chatID int64, text string) error {
	if err := s.client.SendMessage(ctx, chatID, text); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	fmt.Printf("Message sent to %d\n", chatID)
	return nil
}

func (s *Service) printJSON(msgs []MessageJSON) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(msgs)
}

func (s *Service) printTable(msgs []MessageJSON) error {
	if len(msgs) == 0 {
		fmt.Println("No messages")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tDATE\tTEXT")
	fmt.Fprintln(w, "──\t────\t────")

	for _, msg := range msgs {
		text := msg.Text
		if len(text) > 50 {
			text = text[:47] + "..."
		}
		fmt.Fprintf(w, "%d\t%s\t%s\n", msg.ID, msg.Date, text)
	}

	return w.Flush()
}
