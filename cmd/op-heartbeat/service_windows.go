//go:build windows

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"golang.org/x/sys/windows/svc"

	"logapp/internal/agent"
)

type heartbeatService struct {
	configPath string
	logger     *log.Logger
}

func tryRunAsWindowsService(serviceName, configPath string, logger *log.Logger) (bool, error) {
	isService, err := svc.IsWindowsService()
	if err != nil {
		return false, fmt.Errorf("detect windows service context: %w", err)
	}
	if !isService {
		return false, nil
	}

	serviceRunner := &heartbeatService{configPath: configPath, logger: logger}
	if err := svc.Run(serviceName, serviceRunner); err != nil {
		return true, fmt.Errorf("run windows service: %w", err)
	}
	return true, nil
}

func (s *heartbeatService) Execute(_ []string, requests <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	const accepted = svc.AcceptStop | svc.AcceptShutdown

	changes <- svc.Status{State: svc.StartPending}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		hbAgent := agent.New(s.configPath, s.logger, time.Now().UnixNano())
		done <- hbAgent.Run(ctx)
	}()

	changes <- svc.Status{State: svc.Running, Accepts: accepted}

	for {
		select {
		case req := <-requests:
			switch req.Cmd {
			case svc.Interrogate:
				changes <- req.CurrentStatus
			case svc.Stop, svc.Shutdown:
				changes <- svc.Status{State: svc.StopPending}
				cancel()
				if err := waitAgentStop(done, s.logger); err != nil {
					return false, 1
				}
				return false, 0
			default:
			}
		case err := <-done:
			if err != nil {
				s.logger.Printf("service exited with error: %v", err)
				return false, 1
			}
			changes <- svc.Status{State: svc.StopPending}
			return false, 0
		}
	}
}

func waitAgentStop(done <-chan error, logger *log.Logger) error {
	select {
	case err := <-done:
		if err != nil {
			logger.Printf("stop failed: %v", err)
			return err
		}
		return nil
	case <-time.After(20 * time.Second):
		return fmt.Errorf("timeout waiting agent stop")
	}
}
