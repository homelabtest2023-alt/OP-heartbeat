//go:build windows

package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"

	"golang.org/x/sys/windows/svc/eventlog"
)

const (
	// EventCreate.exe-backed sources support event IDs in range 1..1000.
	// Use one 4-digit ID to keep Event Viewer text rendering intact.
	eventIDCommon uint32 = 1000
)

func newAppLogger(serviceName string) (*log.Logger, func()) {
	writers := []io.Writer{os.Stdout}
	cleanup := func() {}

	source := strings.TrimSpace(serviceName)
	if source == "" {
		source = "OPHeartbeatAgent"
	}

	eventWriter, closeEventWriter, err := newEventLogWriter(source)
	if err != nil {
		fmt.Fprintf(os.Stderr, "op-heartbeat eventlog disabled (%s): %v\n", source, err)
	} else {
		writers = append(writers, eventWriter)
		cleanup = closeEventWriter
	}

	logger := log.New(io.MultiWriter(writers...), "op-heartbeat ", log.LstdFlags|log.Lmsgprefix)
	return logger, cleanup
}

type eventLogWriter struct {
	mu   sync.Mutex
	elog *eventlog.Log
}

func newEventLogWriter(source string) (io.Writer, func(), error) {
	elog, err := eventlog.Open(source)
	if err != nil {
		return nil, nil, err
	}

	writer := &eventLogWriter{elog: elog}
	return writer, func() {
		_ = elog.Close()
	}, nil
}

func (w *eventLogWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	msg := strings.TrimSpace(string(p))
	if msg == "" {
		return len(p), nil
	}

	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "fatal") || strings.Contains(lower, "error") || strings.Contains(lower, "failed"):
		if err := w.elog.Error(eventIDCommon, msg); err != nil {
			return 0, err
		}
	case strings.Contains(lower, "warn"):
		if err := w.elog.Warning(eventIDCommon, msg); err != nil {
			return 0, err
		}
	default:
		if err := w.elog.Info(eventIDCommon, msg); err != nil {
			return 0, err
		}
	}

	return len(p), nil
}
