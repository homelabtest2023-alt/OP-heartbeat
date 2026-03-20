//go:build windows

package signalx

import "os"

func TermSignals() []os.Signal {
	return []os.Signal{os.Interrupt}
}
