package automation

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

type Service struct {
	client telegram.Client
}

func New(client telegram.Client) *Service {
	return &Service{client: client}
}

type WaitResult struct {
	Found   bool            `json:"found"`
	Message *telegram.Message `json:"message,omitempty"`
	Timeout bool            `json:"timeout"`
}

func (s *Service) Wait(ctx context.Context, chatID int64, timeoutSec int, outputJSON bool) error {
	if timeoutSec <= 0 {
		timeoutSec = 30
	}

	result := &WaitResult{}

	msg, err := s.client.WaitMessage(ctx, chatID, timeoutSec)
	if err != nil {
		if strings.Contains(err.Error(), "timeout") {
			result.Timeout = true
		} else {
			return fmt.Errorf("wait: %w", err)
		}
	} else {
		result.Found = true
		result.Message = msg
	}

	if outputJSON {
		return s.printJSON(result)
	}

	if result.Found {
		fmt.Printf("[%s] %s\n",
			time.Unix(result.Message.Date, 0).Format("15:04:05"),
			result.Message.Text)
	} else {
		fmt.Println("Timeout: no new messages")
	}

	return nil
}

type AskResult struct {
	Sent     bool              `json:"sent"`
	Response *telegram.Message `json:"response,omitempty"`
	Timeout  bool              `json:"timeout"`
}

func (s *Service) Ask(ctx context.Context, chatID int64, text string, timeoutSec int, outputJSON bool) error {
	if timeoutSec <= 0 {
		timeoutSec = 30
	}

	if err := s.client.SendMessage(ctx, chatID, text); err != nil {
		return fmt.Errorf("send: %w", err)
	}

	result := &AskResult{Sent: true}

	msg, err := s.client.WaitMessage(ctx, chatID, timeoutSec)
	if err != nil {
		if strings.Contains(err.Error(), "timeout") {
			result.Timeout = true
		} else {
			return fmt.Errorf("wait: %w", err)
		}
	} else {
		result.Response = msg
	}

	if outputJSON {
		return s.printJSON(result)
	}

	if result.Response != nil {
		fmt.Printf("[%s] %s\n",
			time.Unix(result.Response.Date, 0).Format("15:04:05"),
			result.Response.Text)
	} else {
		fmt.Println("Timeout: no response")
	}

	return nil
}

type AssertResult struct {
	Passed   bool   `json:"passed"`
	Message  string `json:"message,omitempty"`
	Contains string `json:"contains"`
}

func (s *Service) Assert(ctx context.Context, chatID int64, contains string, outputJSON bool) error {
	msgs, err := s.client.GetMessages(ctx, chatID, 10)
	if err != nil {
		return fmt.Errorf("get messages: %w", err)
	}

	result := &AssertResult{Contains: contains}

	for _, msg := range msgs {
		if strings.Contains(msg.Text, contains) {
			result.Passed = true
			result.Message = msg.Text
			break
		}
	}

	if outputJSON {
		return s.printJSON(result)
	}

	if result.Passed {
		fmt.Printf("PASS: found %q\n", contains)
	} else {
		fmt.Printf("FAIL: %q not found in last messages\n", contains)
		os.Exit(1)
	}

	return nil
}

type LastResult struct {
	Messages []*telegram.Message `json:"messages"`
}

func (s *Service) Last(ctx context.Context, chatID int64, limit int, outputJSON bool) error {
	if limit <= 0 {
		limit = 5
	}

	msgs, err := s.client.GetMessages(ctx, chatID, limit)
	if err != nil {
		return fmt.Errorf("get messages: %w", err)
	}

	result := &LastResult{Messages: msgs}

	if outputJSON {
		return s.printJSON(result)
	}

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
		fmt.Fprintf(w, "%d\t%s\t%s\n", msg.ID,
			time.Unix(msg.Date, 0).Format("15:04:05"), text)
	}

	return w.Flush()
}

func (s *Service) printJSON(v interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
