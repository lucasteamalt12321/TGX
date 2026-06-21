package search

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

type Service struct {
	client telegram.Client
}

func New(client telegram.Client) *Service {
	return &Service{client: client}
}

type SearchResult struct {
	Messages []*telegram.Message `json:"messages"`
	Query    string              `json:"query"`
	Count    int                 `json:"count"`
}

func (s *Service) Search(ctx context.Context, query string, chatID int64, limit int, outputJSON bool) error {
	if limit <= 0 {
		limit = 20
	}

	msgs, err := s.client.GetMessages(ctx, chatID, 100)
	if err != nil {
		return fmt.Errorf("get messages: %w", err)
	}

	var results []*telegram.Message
	queryLower := strings.ToLower(query)

	for _, msg := range msgs {
		if strings.Contains(strings.ToLower(msg.Text), queryLower) {
			results = append(results, msg)
			if len(results) >= limit {
				break
			}
		}
	}

	result := &SearchResult{
		Messages: results,
		Query:    query,
		Count:    len(results),
	}

	if outputJSON {
		return s.printJSON(result)
	}

	return s.printTable(result)
}

func (s *Service) SearchAll(ctx context.Context, query string, limit int, outputJSON bool) error {
	chats, err := s.client.GetChats(ctx)
	if err != nil {
		return fmt.Errorf("get chats: %w", err)
	}

	var allResults []*telegram.Message
	queryLower := strings.ToLower(query)

	for _, chat := range chats {
		msgs, err := s.client.GetMessages(ctx, chat.ID, 50)
		if err != nil {
			continue
		}

		for _, msg := range msgs {
			if strings.Contains(strings.ToLower(msg.Text), queryLower) {
				allResults = append(allResults, msg)
				if len(allResults) >= limit {
					break
				}
		}
		}

		if len(allResults) >= limit {
			break
		}
	}

	result := &SearchResult{
		Messages: allResults,
		Query:    query,
		Count:    len(allResults),
	}

	if outputJSON {
		return s.printJSON(result)
	}

	return s.printTable(result)
}

func (s *Service) printJSON(result *SearchResult) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}

func (s *Service) printTable(result *SearchResult) error {
	if len(result.Messages) == 0 {
		fmt.Printf("No results for %q\n", result.Query)
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "Found %d results for %q\n\n", result.Count, result.Query)
	fmt.Fprintln(w, "CHAT\tID\tTEXT")
	fmt.Fprintln(w, "────\t──\t────")

	for _, msg := range result.Messages {
		text := msg.Text
		if len(text) > 40 {
			text = text[:37] + "..."
		}
		fmt.Fprintf(w, "%d\t%d\t%s\n", msg.ChatID, msg.ID, text)
	}

	return w.Flush()
}
