package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	serviceName := flag.String("service-name", "OPHeartbeatAgent", "windows service name")
	guiMode := flag.Bool("gui", false, "open local configuration UI")
	guiAddr := flag.String("gui-addr", "127.0.0.1:17891", "local address for configuration UI")
	runMode := flag.Bool("run", false, "run heartbeat agent in console mode")
	flag.Parse()

	resolvedConfigPath := resolveConfigPath(*configPath)
	configLogLabel := formatConfigLabel(*configPath, resolvedConfigPath)

	logger, closeLogger := newAppLogger(*serviceName)
	defer closeLogger()

	handled, err := tryRunAsWindowsService(*serviceName, resolvedConfigPath, logger)
	if err != nil {
		logger.Printf("fatal: %v", err)
		os.Exit(1)
	}
	if handled {
		return
	}

	if *guiMode || shouldAutoOpenGUI(*runMode) {
		logger.Printf("starting gui, config=%s", configLogLabel)
		if err := runConfigUI(*guiAddr, resolvedConfigPath, logger); err != nil {
			logger.Printf("fatal: %v", err)
			os.Exit(1)
		}
		return
	}

	logger.Printf("starting agent, config=%s", configLogLabel)
	if err := runConsoleAgent(resolvedConfigPath, logger); err != nil {
		logger.Printf("fatal: %v", err)
		os.Exit(1)
	}
}

func formatConfigLabel(originalPath, resolvedPath string) string {
	if resolvedPath == originalPath {
		return resolvedPath
	}
	return fmt.Sprintf("%s (fallback from %s)", resolvedPath, originalPath)
}

func shouldAutoOpenGUI(runMode bool) bool {
	if runMode {
		return false
	}
	if runtime.GOOS != "windows" {
		return false
	}

	return len(os.Args) == 1
}

func resolveConfigPath(configPath string) string {
	if filepath.IsAbs(configPath) {
		return configPath
	}

	exePath, err := os.Executable()
	if err != nil {
		return configPath
	}

	exeDir := filepath.Dir(exePath)
	candidates := []string{
		configPath,
		filepath.Join(exeDir, configPath),
		filepath.Join(filepath.Dir(exeDir), configPath),
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	return configPath
}
