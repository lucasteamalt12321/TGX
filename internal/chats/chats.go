package chats

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/lucasteamalt12321/TGX/internal/cache"
	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

type Service struct {
	client telegram.Client
	cache  *cache.Cache
}

func New(client telegram.Client, cache *cache.Cache) *Service {
	return &Service{client: client, cache: cache}
}

type ChatJSON struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
}

func (s *Service) List(ctx context.Context, outputJSON bool) error {
	chatList, err := s.client.GetChats(ctx)
	if err != nil {
		return fmt.Errorf("get chats: %w", err)
	}

	var result []ChatJSON
	for _, c := range chatList {
		result = append(result, ChatJSON{
			ID:    c.ID,
			Title: c.Title,
			Type:  c.Type,
		})

		if s.cache != nil {
			s.cache.SaveChat(&cache.Chat{
				ID:    c.ID,
				Title: c.Title,
				Type:  c.Type,
			})
		}
	}

	if outputJSON {
		return s.printJSON(result)
	}

	return s.printTable(result)
}

func (s *Service) printJSON(chats []ChatJSON) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(chats)
}

func (s *Service) printTable(chats []ChatJSON) error {
	if len(chats) == 0 {
		fmt.Println("No chats found")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tTITLE\tTYPE")
	fmt.Fprintln(w, "──\t─────\t────")

	for _, c := range chats {
		fmt.Fprintf(w, "%d\t%s\t%s\n", c.ID, c.Title, c.Type)
	}

	return w.Flush()
}
