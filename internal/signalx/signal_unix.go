//go:build !windows

package signalx

import (
	"os"
	"syscall"
)

func TermSignals() []os.Signal {
	return []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP}
}
