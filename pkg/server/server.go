package server

import (
	"log/slog"
	"net/http"
)

type Server struct {
	Logger       *slog.Logger
	Name         string
	UpstreamHost string
	WithName     bool
	WithTime     bool
}

func (s *Server) Serve(addr string) error {
	m := http.NewServeMux()
	m.HandleFunc("/time", s.timeHandler)
	m.HandleFunc("/echo", s.echoHandler)
	m.HandleFunc("/", s.recurseHandler)
	s.Logger.Info("listening",
		"address", addr,
		"name", s.Name,
		"upstream", s.UpstreamHost)
	return http.ListenAndServe(addr, m)
}
