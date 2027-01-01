package main

import (
	"flag"
	"log/slog"
	"os"
	"strconv"

	"github.com/ripta/recurse-world/pkg/server"
)

var (
	port         = flag.Int("port", 8080, "the port number to listen on")
	serverName   = flag.String("server-name", "", "the name of the server (default: hostname)")
	upstreamHost = flag.String("upstream", "localhost:8080", "the upstream to use")
	withName     = flag.Bool("with-name", false, "include server name in response")
	withTime     = flag.Bool("with-time", false, "include time in response")
)

func main() {
	flag.Parse()
	run() // so defer works
}

func run() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if *serverName == "" {
		*serverName, _ = os.Hostname()
	}

	s := &server.Server{
		Logger:       logger,
		Name:         *serverName,
		UpstreamHost: *upstreamHost,
		WithName:     *withName,
		WithTime:     *withTime,
	}
	if err := s.Serve(":" + strconv.Itoa(*port)); err != nil {
		logger.Error("server ended", "error", err)
	}
}
