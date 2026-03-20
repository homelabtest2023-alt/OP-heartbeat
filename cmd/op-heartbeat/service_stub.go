//go:build !windows

package main

import "log"

func tryRunAsWindowsService(_ string, _ string, _ *log.Logger) (bool, error) {
	return false, nil
}
