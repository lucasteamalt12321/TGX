package main

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/lucasteamalt12321/TGX/internal/cache"
	"github.com/lucasteamalt12321/TGX/internal/chats"
	"github.com/lucasteamalt12321/TGX/internal/config"
	"github.com/lucasteamalt12321/TGX/internal/messages"
	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

const version = "0.1.0"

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

Commands:
  version              Show version
  login                Login to Telegram
  logout               Logout
  me                   Show current user
  chats                List chats
  messages <CHAT_ID>   Show messages
  send <CHAT_ID> <TEXT> Send message

Flags:
  --json               Output as JSON`)
}

func newClient(cfg *config.Config) telegram.Client {
	return telegram.NewMockClient(telegram.GetSessionDir())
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

	if err := client.Connect(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	mock, ok := client.(*telegram.MockClient)
	if !ok {
		fmt.Println("Login requires mock client for now")
		return
	}

	user, err := mock.Login(ctx, phone)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error logging in: %v\n", err)
		os.Exit(1)
	}

	outputJSON := false
	for _, arg := range args {
		if arg == "--json" {
			outputJSON = true
		}
	}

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

	outputJSON := false
	for _, arg := range args {
		if arg == "--json" {
			outputJSON = true
		}
	}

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

	outputJSON := false
	for _, arg := range args {
		if arg == "--json" {
			outputJSON = true
		}
	}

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

	outputJSON := false
	for _, arg := range args[1:] {
		if arg == "--json" {
			outputJSON = true
		}
	}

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
