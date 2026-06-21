package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/lucasteamalt12321/TGX/internal/automation"
	"github.com/lucasteamalt12321/TGX/internal/chats"
	"github.com/lucasteamalt12321/TGX/internal/messages"
	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

type Server struct {
	client telegram.Client
	mux    *http.ServeMux
}

func NewServer(client telegram.Client) *Server {
	s := &Server{
		client: client,
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/chats", s.handleChats)
	s.mux.HandleFunc("/api/messages", s.handleMessages)
	s.mux.HandleFunc("/api/send", s.handleSend)
	s.mux.HandleFunc("/api/wait", s.handleWait)
	s.mux.HandleFunc("/api/ask", s.handleAsk)
	s.mux.HandleFunc("/api/assert", s.handleAssert)
	s.mux.HandleFunc("/api/last", s.handleLast)
	s.mux.HandleFunc("/api/health", s.handleHealth)
}

func (s *Server) Listen(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, map[string]interface{}{
		"status":  "ok",
		"version": "0.2.0",
	})
}

func (s *Server) handleChats(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	svc := chats.New(s.client, nil)
	chatsList, err := s.client.GetChats(ctx)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	result := make([]map[string]interface{}, 0)
	for _, c := range chatsList {
		result = append(result, map[string]interface{}{
			"id":    c.ID,
			"title": c.Title,
			"type":  c.Type,
		})
	}

	_ = svc
	s.writeJSON(w, result)
}

func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
	chatIDStr := r.URL.Query().Get("chat_id")
	if chatIDStr == "" {
		s.writeError(w, http.StatusBadRequest, "chat_id required")
		return
	}

	chatID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid chat_id")
		return
	}

	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}

	ctx := context.Background()
	msgs, err := s.client.GetMessages(ctx, chatID, limit)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	result := make([]map[string]interface{}, 0)
	for _, m := range msgs {
		result = append(result, map[string]interface{}{
			"id":       m.ID,
			"chat_id":  m.ChatID,
			"text":     m.Text,
			"date":     m.Date,
			"sender_id": m.SenderID,
		})
	}

	s.writeJSON(w, result)
}

func (s *Server) handleSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "read body failed")
		return
	}

	var req struct {
		ChatID int64  `json:"chat_id"`
		Text   string `json:"text"`
	}

	if err := json.Unmarshal(body, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	ctx := context.Background()
	svc := messages.New(s.client)
	if err := svc.Send(ctx, req.ChatID, req.Text); err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"success": true,
	})
}

func (s *Server) handleWait(w http.ResponseWriter, r *http.Request) {
	chatIDStr := r.URL.Query().Get("chat_id")
	if chatIDStr == "" {
		s.writeError(w, http.StatusBadRequest, "chat_id required")
		return
	}

	chatID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid chat_id")
		return
	}

	timeout := 30
	if t := r.URL.Query().Get("timeout"); t != "" {
		if v, err := strconv.Atoi(t); err == nil {
			timeout = v
		}
	}

	ctx := context.Background()
	svc := automation.New(s.client)
	msg, err := s.client.WaitMessage(ctx, chatID, timeout)
	if err != nil {
		if strings.Contains(err.Error(), "timeout") {
			s.writeJSON(w, map[string]interface{}{
				"found":   false,
				"timeout": true,
			})
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"found": true,
		"message": map[string]interface{}{
			"id":       msg.ID,
			"chat_id":  msg.ChatID,
			"text":     msg.Text,
			"date":     msg.Date,
		},
	})
	_ = svc
}

func (s *Server) handleAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "read body failed")
		return
	}

	var req struct {
		ChatID  int64  `json:"chat_id"`
		Text    string `json:"text"`
		Timeout int    `json:"timeout"`
	}

	if err := json.Unmarshal(body, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if req.Timeout <= 0 {
		req.Timeout = 30
	}

	ctx := context.Background()
	svc := automation.New(s.client)

	if err := svc.Ask(ctx, req.ChatID, req.Text, req.Timeout, false); err != nil {
		if strings.Contains(err.Error(), "timeout") {
			s.writeJSON(w, map[string]interface{}{
				"sent":    true,
				"timeout": true,
			})
			return
		}
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"sent": true,
	})
}

func (s *Server) handleAssert(w http.ResponseWriter, r *http.Request) {
	chatIDStr := r.URL.Query().Get("chat_id")
	contains := r.URL.Query().Get("contains")

	if chatIDStr == "" || contains == "" {
		s.writeError(w, http.StatusBadRequest, "chat_id and contains required")
		return
	}

	chatID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid chat_id")
		return
	}

	ctx := context.Background()
	svc := automation.New(s.client)

	if err := svc.Assert(ctx, chatID, contains, false); err != nil {
		s.writeJSON(w, map[string]interface{}{
			"passed": false,
		})
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"passed": true,
	})
}

func (s *Server) handleLast(w http.ResponseWriter, r *http.Request) {
	chatIDStr := r.URL.Query().Get("chat_id")
	if chatIDStr == "" {
		s.writeError(w, http.StatusBadRequest, "chat_id required")
		return
	}

	chatID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid chat_id")
		return
	}

	limit := 5
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}

	ctx := context.Background()
	msgs, err := s.client.GetMessages(ctx, chatID, limit)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	result := make([]map[string]interface{}, 0)
	for _, m := range msgs {
		result = append(result, map[string]interface{}{
			"id":       m.ID,
			"chat_id":  m.ChatID,
			"text":     m.Text,
			"date":     m.Date,
		})
	}

	s.writeJSON(w, result)
}

func (s *Server) writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (s *Server) writeError(w http.ResponseWriter, code int, msg string) {
	s.writeJSON(w, map[string]interface{}{
		"error":   true,
		"message": msg,
	})
	w.WriteHeader(code)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
