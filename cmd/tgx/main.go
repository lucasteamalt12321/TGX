package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/lucasteamalt12321/TGX/internal/automation"
	"github.com/lucasteamalt12321/TGX/internal/cache"
	"github.com/lucasteamalt12321/TGX/internal/chats"
	"github.com/lucasteamalt12321/TGX/internal/config"
	"github.com/lucasteamalt12321/TGX/internal/media"
	"github.com/lucasteamalt12321/TGX/internal/messages"
	"github.com/lucasteamalt12321/TGX/internal/search"
	"github.com/lucasteamalt12321/TGX/internal/telegram"
	"github.com/lucasteamalt12321/TGX/mcp"
	"github.com/lucasteamalt12321/TGX/tui"
)

const version = "0.4.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg, err := config.Load(getConfigPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "version":
		fmt.Printf("tgx %s\n", version)

	case "login":
		cmdLogin(cfg, args)

	case "logout":
		fmt.Println("Logged out")

	case "me":
		cmdMe(cfg, args)

	case "chats":
		cmdChats(cfg, args)

	case "messages":
		cmdMessages(cfg, args)

	case "send":
		cmdSend(cfg, args)

	case "wait":
		cmdWait(cfg, args)

	case "ask":
		cmdAsk(cfg, args)

	case "assert":
		cmdAssert(cfg, args)

	case "last":
		cmdLast(cfg, args)

	case "serve":
		cmdServe(cfg, args)

	case "ui":
		cmdUI(cfg, args)

	case "search":
		cmdSearch(cfg, args)

	case "download":
		cmdDownload(cfg, args)

	case "connect":
		cmdConnect(cfg, args)

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func getConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".tgx/config.yaml"
	}
	return home + "/.tgx/config.yaml"
}

func printUsage() {
	fmt.Println(`TGX — Telegram Gateway eXtended

Usage:
  tgx <command> [arguments]

Core Commands:
  version                    Show version
  login <PHONE>              Login to Telegram
  logout                     Logout
  me                         Show current user
  chats                      List chats
  messages <CHAT_ID>         Show messages
  send <CHAT_ID> <TEXT>      Send message

Automation Commands:
  wait <CHAT_ID> [--timeout N]   Wait for new message
  ask <CHAT_ID> <TEXT> [--timeout N]  Send and wait for response
  assert <CHAT_ID> --contains TEXT     Assert response contains text
  last <CHAT_ID> [--limit N]     Get last messages

Server Commands:
  serve [--addr :8080]           Start MCP JSON API server

TUI Commands:
  ui                             Launch terminal UI

Search Commands:
  search <QUERY> [--chat CHAT_ID] [--limit N]  Search messages

Media Commands:
  download <URL> [--output PATH]  Download file

Connection Commands:
  connect [--json]             Test connection (bot or mock)

Flags:
  --json                     Output as JSON
  --timeout N                Timeout in seconds (default: 30)
  --limit N                  Number of messages (default: 5)
  --contains TEXT            Text to search for`)
}

func cmdLogin(cfg *config.Config, args []string) {
	phone := ""
	for _, arg := range args {
		if arg != "--json" {
			phone = arg
		}
	}

	if phone == "" {
		fmt.Fprintf(os.Stderr, "Usage: tgx login <PHONE>\n")
		os.Exit(1)
	}

	client := newClient(cfg)
	ctx := context.Background()

	fmt.Fprintf(os.Stderr, "DEBUG: client type = %T\n", client)

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	if realClient, ok := client.(*telegram.RealClient); ok {
		fmt.Fprintln(os.Stderr, "DEBUG: using RealClient")

		err := realClient.Run(ctx, func(ctx context.Context) error {
			return realClient.Login(ctx, phone)
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error logging in: %v\n", err)
			os.Exit(1)
		}

		user, err := realClient.GetMe(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting user: %v\n", err)
			os.Exit(1)
		}

		outputJSON := hasFlag(args, "--json")
		if outputJSON {
			fmt.Printf(`{"id":%d,"name":"%s %s","phone":"%s"}`, user.ID, user.FirstName, user.LastName, user.Phone)
		} else {
			fmt.Printf("Logged in as: %s %s\n", user.FirstName, user.LastName)
			fmt.Printf("ID: %d\n", user.ID)
		}
		return
	}

	mock, ok := client.(*telegram.MockClient)
	if !ok {
		fmt.Println("Login not supported for this client type")
		return
	}

	user, err := mock.Login(ctx, phone)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error logging in: %v\n", err)
		os.Exit(1)
	}

	outputJSON := hasFlag(args, "--json")

	if outputJSON {
		fmt.Printf(`{"id":%d,"name":"%s %s","phone":"%s"}`, user.ID, user.FirstName, user.LastName, user.Phone)
	} else {
		fmt.Printf("Logged in as: %s %s\n", user.FirstName, user.LastName)
		fmt.Printf("ID: %d\n", user.ID)
	}
}

func cmdMe(cfg *config.Config, args []string) {
	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	user, err := client.GetMe(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting user: %v\n", err)
		os.Exit(1)
	}

	outputJSON := hasFlag(args, "--json")

	if outputJSON {
		fmt.Printf(`{"id":%d,"name":"%s %s","phone":"%s"}`, user.ID, user.FirstName, user.LastName, user.Phone)
	} else {
		fmt.Printf("Name: %s %s\n", user.FirstName, user.LastName)
		fmt.Printf("ID: %d\n", user.ID)
	}
}

func cmdChats(cfg *config.Config, args []string) {
	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	c, err := cache.New(cfg.Cache.Path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating cache: %v\n", err)
		os.Exit(1)
	}
	defer c.Close()

	outputJSON := hasFlag(args, "--json")

	svc := chats.New(client, c)
	if err := svc.List(ctx, outputJSON); err != nil {
		fmt.Fprintf(os.Stderr, "Error listing chats: %v\n", err)
		os.Exit(1)
	}
}

func cmdMessages(cfg *config.Config, args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: tgx messages <CHAT_ID>\n")
		os.Exit(1)
	}

	chatID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid chat ID: %s\n", args[0])
		os.Exit(1)
	}

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	outputJSON := hasFlag(args, "--json")

	svc := messages.New(client)
	if err := svc.List(ctx, chatID, outputJSON); err != nil {
		fmt.Fprintf(os.Stderr, "Error listing messages: %v\n", err)
		os.Exit(1)
	}
}

func cmdSend(cfg *config.Config, args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: tgx send <CHAT_ID> <TEXT>\n")
		os.Exit(1)
	}

	chatID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid chat ID: %s\n", args[0])
		os.Exit(1)
	}

	text := args[1]

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	svc := messages.New(client)
	if err := svc.Send(ctx, chatID, text); err != nil {
		fmt.Fprintf(os.Stderr, "Error sending message: %v\n", err)
		os.Exit(1)
	}
}

func cmdWait(cfg *config.Config, args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: tgx wait <CHAT_ID> [--timeout N]\n")
		os.Exit(1)
	}

	chatID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid chat ID: %s\n", args[0])
		os.Exit(1)
	}

	timeout := getFlagInt(args, "--timeout", 30)
	outputJSON := hasFlag(args, "--json")

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	svc := automation.New(client)
	if err := svc.Wait(ctx, chatID, timeout, outputJSON); err != nil {
		fmt.Fprintf(os.Stderr, "Error waiting: %v\n", err)
		os.Exit(1)
	}
}

func cmdAsk(cfg *config.Config, args []string) {
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: tgx ask <CHAT_ID> <TEXT> [--timeout N]\n")
		os.Exit(1)
	}

	chatID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid chat ID: %s\n", args[0])
		os.Exit(1)
	}

	text := args[1]
	timeout := getFlagInt(args, "--timeout", 30)
	outputJSON := hasFlag(args, "--json")

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	svc := automation.New(client)
	if err := svc.Ask(ctx, chatID, text, timeout, outputJSON); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func cmdAssert(cfg *config.Config, args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: tgx assert <CHAT_ID> --contains TEXT\n")
		os.Exit(1)
	}

	chatID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid chat ID: %s\n", args[0])
		os.Exit(1)
	}

	contains := getFlagString(args, "--contains", "")
	if contains == "" {
		fmt.Fprintf(os.Stderr, "Usage: tgx assert <CHAT_ID> --contains TEXT\n")
		os.Exit(1)
	}

	outputJSON := hasFlag(args, "--json")

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	svc := automation.New(client)
	if err := svc.Assert(ctx, chatID, contains, outputJSON); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func cmdLast(cfg *config.Config, args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: tgx last <CHAT_ID> [--limit N]\n")
		os.Exit(1)
	}

	chatID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid chat ID: %s\n", args[0])
		os.Exit(1)
	}

	limit := getFlagInt(args, "--limit", 5)
	outputJSON := hasFlag(args, "--json")

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	svc := automation.New(client)
	if err := svc.Last(ctx, chatID, limit, outputJSON); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func cmdSearch(cfg *config.Config, args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: tgx search <QUERY> [--chat CHAT_ID] [--limit N]\n")
		os.Exit(1)
	}

	query := args[0]
	chatID := getFlagInt64(args, "--chat", 0)
	limit := getFlagInt(args, "--limit", 20)
	outputJSON := hasFlag(args, "--json")

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	svc := search.New(client)
	if chatID > 0 {
		if err := svc.Search(ctx, query, chatID, limit, outputJSON); err != nil {
			fmt.Fprintf(os.Stderr, "Error searching: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := svc.SearchAll(ctx, query, limit, outputJSON); err != nil {
			fmt.Fprintf(os.Stderr, "Error searching: %v\n", err)
			os.Exit(1)
		}
	}
}

func cmdDownload(cfg *config.Config, args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: tgx download <URL> [--output PATH]\n")
		os.Exit(1)
	}

	url := args[0]
	output := getFlagString(args, "--output", "")

	if output == "" {
		home, _ := os.UserHomeDir()
		output = filepath.Join(home, ".tgx", "downloads", "file")
	}

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	svc := media.New(filepath.Dir(output))
	if err := svc.DownloadFromURL(ctx, url, output); err != nil {
		fmt.Fprintf(os.Stderr, "Error downloading: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Downloaded to: %s\n", output)
}

func cmdConnect(cfg *config.Config, args []string) {
	outputJSON := hasFlag(args, "--json")

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	user, err := client.GetMe(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting user: %v\n", err)
		os.Exit(1)
	}

	if outputJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.Encode(map[string]interface{}{
			"connected": true,
			"user": map[string]interface{}{
				"id":       user.ID,
				"username": user.Username,
				"name":     user.FirstName + " " + user.LastName,
			},
		})
	} else {
		fmt.Println("Connected!")
		fmt.Printf("Bot: @%s\n", user.Username)
		fmt.Printf("Name: %s %s\n", user.FirstName, user.LastName)
		fmt.Printf("ID: %d\n", user.ID)
	}
}

func cmdUI(cfg *config.Config, args []string) {
	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	if err := tui.Run(client); err != nil {
		fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
		os.Exit(1)
	}
}

func cmdServe(cfg *config.Config, args []string) {
	addr := ":8080"
	for i, a := range args {
		if a == "--addr" && i+1 < len(args) {
			addr = args[i+1]
		}
	}

	client := newClient(cfg)
	ctx := context.Background()

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	server := mcp.NewServer(client)

	fmt.Printf("TGX MCP Server listening on %s\n", addr)
	if err := server.Listen(addr); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func newClient(cfg *config.Config) telegram.Client {
	if cfg.Connection.BotToken != "" {
		botClient, err := telegram.NewBotClient(cfg.Connection.BotToken)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: bot client failed: %v, using mock\n", err)
			return telegram.NewMockClient(telegram.GetSessionDir())
		}
		return botClient
	}

	if cfg.Connection.APIID != 0 && cfg.Connection.APIHash != "" {
		return telegram.NewRealClient(cfg.Connection.APIID, cfg.Connection.APIHash, telegram.GetSessionDir())
	}

	return telegram.NewMockClient(telegram.GetSessionDir())
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func getFlagInt(args []string, flag string, defaultVal int) int {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			v, err := strconv.Atoi(args[i+1])
			if err == nil {
				return v
			}
		}
	}
	return defaultVal
}

func getFlagInt64(args []string, flag string, defaultVal int64) int64 {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			v, err := strconv.ParseInt(args[i+1], 10, 64)
			if err == nil {
				return v
			}
		}
	}
	return defaultVal
}

func getFlagString(args []string, flag string, defaultVal string) string {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return defaultVal
}
