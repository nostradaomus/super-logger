package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type LogMessage struct {
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
	Source    string `json:"source"`
	Level    string `json:"level"`
}

type Server struct {
	port    string
	counter atomic.Int64
}

func NewServer(port string) *Server {
	return &Server{port: port}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleLog)
	mux.HandleFunc("/health", s.handleHealth)

	addr := ":" + s.port
	printListening(s.port)
	return http.ListenAndServe(addr, mux)
}

func (s *Server) handleLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, `{"error":"POST only, friend"}`)
		return
	}

	var msg LogMessage
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"that's not json, chief"}`)
		return
	}

	if msg.Message == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"'message' field is required. we need SOMETHING to log"}`)
		return
	}

	if msg.Timestamp == "" {
		msg.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}

	id := s.counter.Add(1)
	printLogEntry(id, msg)

	quip := pickQuip()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"%s","id":%d}`, quip, id)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	count := s.counter.Load()
	var vibe string
	switch {
	case count == 0:
		vibe = "lonely, no logs yet"
	case count < 10:
		vibe = "warming up"
	case count < 100:
		vibe = "vibing"
	case count < 500:
		vibe = "cooking with gas"
	default:
		vibe = "absolutely unhinged"
	}
	fmt.Fprintf(w, `{"status":"alive","vibe":"%s","logged":%d}`, vibe, count)
}
