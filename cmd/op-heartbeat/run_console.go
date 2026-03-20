package main

import (
	"context"
	"log"
	"os/signal"
	"time"

	"logapp/internal/agent"
	"logapp/internal/signalx"
)

func runConsoleAgent(configPath string, logger *log.Logger) error {
	ctx, cancel := signal.NotifyContext(context.Background(), signalx.TermSignals()...)
	defer cancel()

	hbAgent := agent.New(configPath, logger, time.Now().UnixNano())
	return hbAgent.Run(ctx)
}
