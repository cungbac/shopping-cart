package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewLoggerLevelsAreIndependent(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "logger-output.log")
	outputFile, err := os.Create(outputPath)
	if err != nil {
		t.Fatalf("create logger output: %v", err)
	}
	originalStdout := os.Stdout
	os.Stdout = outputFile
	defer func() {
		os.Stdout = originalStdout
		_ = outputFile.Close()
	}()

	httpLogger := NewLogger(LoggerConfig{
		Level: "info",
		IsDev: "development",
	})
	_ = NewLogger(LoggerConfig{
		Level: "warning",
		IsDev: "development",
	})

	httpLogger.Info().Msg("HTTP request log")

	os.Stdout = originalStdout
	if err := outputFile.Close(); err != nil {
		t.Fatalf("close logger output: %v", err)
	}

	logContent, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read HTTP log: %v", err)
	}
	if !strings.Contains(string(logContent), "HTTP request log") {
		t.Fatalf("expected info log to be written; got %q", logContent)
	}
}
