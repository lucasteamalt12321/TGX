package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

type Model struct {
	client       telegram.Client
	chats        []*telegram.Chat
	messages     []*telegram.Message
	selectedChat int
	width        int
	height       int
	quitting     bool
	err          error
}

func NewModel(client telegram.Client) *Model {
	return &Model{
		client: client,
	}
}

type chatsLoadedMsg struct {
	chats []*telegram.Chat
	err   error
}

type messagesLoadedMsg struct {
	messages []*telegram.Message
	err      error
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadChats(),
		tea.EnterAltScreen,
	)
}

func (m *Model) loadChats() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		chats, err := m.client.GetChats(ctx)
		return chatsLoadedMsg{chats: chats, err: err}
	}
}

func (m *Model) loadMessages() tea.Cmd {
	return func() tea.Msg {
		if len(m.chats) == 0 {
			return messagesLoadedMsg{err: fmt.Errorf("no chats")}
		}
		chat := m.chats[m.selectedChat]
		ctx := context.Background()
		msgs, err := m.client.GetMessages(ctx, chat.ID, 50)
		return messagesLoadedMsg{messages: msgs, err: err}
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.selectedChat > 0 {
				m.selectedChat--
				return m, m.loadMessages()
			}
		case "down", "j":
			if m.selectedChat < len(m.chats)-1 {
				m.selectedChat++
				return m, m.loadMessages()
			}
		case "enter", "r":
			return m, tea.Batch(m.loadChats(), m.loadMessages())
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case chatsLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.chats = msg.chats
			if len(m.chats) > 0 {
				return m, m.loadMessages()
			}
		}

	case messagesLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.messages = msg.messages
		}
	}

	return m, nil
}

func (m *Model) View() string {
	if m.quitting {
		return ""
	}

	if m.err != nil {
		return fmt.Sprintf("\n  Error: %v\n\n  Press q to quit.\n", m.err)
	}

	if m.width == 0 {
		return " Loading..."
	}

	chatWidth := m.width / 3
	if chatWidth < 20 {
		chatWidth = 20
	}
	msgWidth := m.width - chatWidth - 3
	if msgWidth < 30 {
		msgWidth = 30
	}

	chatPanel := m.renderChats(chatWidth)
	msgPanel := m.renderMessages(msgWidth)

	return m.joinPanels(chatPanel, msgPanel, chatWidth) + m.footer()
}

func (m *Model) renderChats(width int) string {
	var sb strings.Builder

	header := " CHATS"
	sb.WriteString(header + "\n")
	sb.WriteString(strings.Repeat("─", width) + "\n")

	for i, chat := range m.chats {
		title := chat.Title
		if len(title) > width-4 {
			title = title[:width-7] + "..."
		}

		if i == m.selectedChat {
			sb.WriteString(fmt.Sprintf(" ▸ %s\n", title))
		} else {
			sb.WriteString(fmt.Sprintf("   %s\n", title))
		}
	}

	return sb.String()
}

func (m *Model) renderMessages(width int) string {
	var sb strings.Builder

	header := " MESSAGES"
	sb.WriteString(header + "\n")
	sb.WriteString(strings.Repeat("─", width) + "\n")

	if len(m.messages) == 0 {
		sb.WriteString(" No messages\n")
		return sb.String()
	}

	maxMsgs := m.height - 4
	if maxMsgs <= 0 {
		maxMsgs = len(m.messages)
	}
	start := len(m.messages) - maxMsgs
	if start < 0 {
		start = 0
	}

	for _, msg := range m.messages[start:] {
		text := msg.Text
		if len(text) > width-4 {
			text = text[:width-7] + "..."
		}
		sb.WriteString(fmt.Sprintf(" %s\n", text))
	}

	return sb.String()
}

func (m *Model) joinPanels(left, right string, splitWidth int) string {
	leftLines := strings.Split(left, "\n")
	rightLines := strings.Split(right, "\n")

	maxLines := len(leftLines)
	if len(rightLines) > maxLines {
		maxLines = len(rightLines)
	}

	var sb strings.Builder
	for i := 0; i < maxLines; i++ {
		l := ""
		r := ""
		if i < len(leftLines) {
			l = leftLines[i]
		}
		if i < len(rightLines) {
			r = rightLines[i]
		}
		if len(l) > splitWidth {
			l = l[:splitWidth]
		}
		sb.WriteString(fmt.Sprintf("%-*s %s\n", splitWidth, l, r))
	}

	return sb.String()
}

func (m *Model) footer() string {
	return "\n j/k: navigate  r: refresh  q: quit\n"
}

func Run(client telegram.Client) error {
	m := NewModel(client)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
