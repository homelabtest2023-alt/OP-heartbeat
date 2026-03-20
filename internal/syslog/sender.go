package syslog

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type Sender struct {
	network string
	target  string
	timeout time.Duration

	mu   sync.Mutex
	conn net.Conn
}

func NewSender(network, target string, timeout time.Duration) *Sender {
	return &Sender{
		network: network,
		target:  target,
		timeout: timeout,
	}
}

func (s *Sender) Send(payload string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Reusing a connected UDP socket on Windows can stall subsequent writes
	// after the first ICMP/port-unreachable feedback. Use a short-lived socket
	// per send for UDP so periodic heartbeats remain reliable.
	if strings.HasPrefix(s.network, "udp") {
		return s.sendDatagram(payload)
	}

	if err := s.ensureConn(); err != nil {
		return err
	}

	if err := s.conn.SetWriteDeadline(time.Now().Add(s.timeout)); err != nil {
		s.closeLocked()
		return fmt.Errorf("set write deadline: %w", err)
	}

	if _, err := s.conn.Write([]byte(payload)); err != nil {
		s.closeLocked()
		return fmt.Errorf("write payload: %w", err)
	}

	return nil
}

func (s *Sender) sendDatagram(payload string) error {
	dialer := &net.Dialer{Timeout: s.timeout}
	conn, err := dialer.Dial(s.network, s.target)
	if err != nil {
		return fmt.Errorf("dial %s %s: %w", s.network, s.target, err)
	}
	defer conn.Close()

	if err := conn.SetWriteDeadline(time.Now().Add(s.timeout)); err != nil {
		return fmt.Errorf("set write deadline: %w", err)
	}

	if _, err := conn.Write([]byte(payload)); err != nil {
		return fmt.Errorf("write payload: %w", err)
	}

	return nil
}

func (s *Sender) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closeLocked()
}

func (s *Sender) ensureConn() error {
	if s.conn != nil {
		return nil
	}

	dialer := &net.Dialer{Timeout: s.timeout}
	conn, err := dialer.Dial(s.network, s.target)
	if err != nil {
		return fmt.Errorf("dial %s %s: %w", s.network, s.target, err)
	}

	s.conn = conn
	return nil
}

func (s *Sender) closeLocked() error {
	if s.conn == nil {
		return nil
	}
	err := s.conn.Close()
	s.conn = nil
	return err
}
