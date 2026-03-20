//go:build !windows

package main

import (
	"log"
	"os"
)

func newAppLogger(_ string) (*log.Logger, func()) {
	return log.New(os.Stdout, "op-heartbeat ", log.LstdFlags|log.Lmsgprefix), func() {}
}
