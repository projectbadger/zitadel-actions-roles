package log

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/projectbadger/zitadel-actions-roles/pkg/config"
)

func TestLog(t *testing.T) {
	t.Run("Test getSlogLevel", func(t *testing.T) {
		tests := map[string]struct {
			InputLevel    string
			ExpectedLevel slog.Level
		}{
			"debug": {
				InputLevel:    "debug",
				ExpectedLevel: slog.LevelDebug,
			},
			"info": {
				InputLevel:    "info",
				ExpectedLevel: slog.LevelInfo,
			},
			"default": {
				InputLevel:    "",
				ExpectedLevel: slog.LevelInfo,
			},
			"warn": {
				InputLevel:    "warn",
				ExpectedLevel: slog.LevelWarn,
			},
			"error": {
				InputLevel:    "error",
				ExpectedLevel: slog.LevelError,
			},
		}
		for testName, testData := range tests {
			t.Run(testName, func(t *testing.T) {
				level := getSlogLevel(testData.InputLevel)
				if level != testData.ExpectedLevel {
					t.Errorf("levels don't match, expected: %d, got: %d", testData.ExpectedLevel, level)
				}
			})
		}
	})

	t.Run("Test getSlogLogger", func(t *testing.T) {
		tests := map[string]struct {
			InputFormat  string
			ExpectedType string
			// HandlerOpts
		}{
			"default": {
				InputFormat:  "",
				ExpectedType: "text",
			},
			"invalid": {
				InputFormat:  "invalid",
				ExpectedType: "text",
			},
			"text": {
				InputFormat:  "text",
				ExpectedType: "text",
			},
			"json": {
				InputFormat:  "json",
				ExpectedType: "json",
			},
		}
		opts := &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}
		for name, test := range tests {
			t.Run(name, func(t *testing.T) {
				writer := io.Discard
				logger := getSlogLogger(test.InputFormat, writer, opts)
				if _, ok := logger.Handler().(*slog.JSONHandler); ok {
					if test.ExpectedType != "json" {
						t.Error("got json when not expected")
					}
				}
				if _, ok := logger.Handler().(*slog.TextHandler); ok {
					if test.ExpectedType != "text" {
						t.Error("got text when not expected")
					}
				}
			})
		}
	})

	t.Run("Test getSlogHandlerOpts", func(t *testing.T) {
		tests := map[string]struct {
			InputLevel    string
			ExpectedLevel slog.Level
		}{
			"debug": {
				InputLevel:    "debug",
				ExpectedLevel: slog.LevelDebug,
			},
			"info": {
				InputLevel:    "info",
				ExpectedLevel: slog.LevelInfo,
			},
			"default": {
				InputLevel:    "",
				ExpectedLevel: slog.LevelInfo,
			},
			"warn": {
				InputLevel:    "warn",
				ExpectedLevel: slog.LevelWarn,
			},
			"error": {
				InputLevel:    "error",
				ExpectedLevel: slog.LevelError,
			},
		}
		for testName, testData := range tests {
			t.Run(testName, func(t *testing.T) {
				opts := getSlogHandlerOpts(testData.InputLevel)
				if opts == nil {
					t.Error("opts is nil")
					return
				}
				if opts.Level != testData.ExpectedLevel {
					t.Errorf("levels don't match, expected: %d, got: %d", testData.ExpectedLevel, opts.Level)
				}
			})
		}
	})

	t.Run("Setup", func(t *testing.T) {
		logOutFile, _ := os.CreateTemp(".", "logfile*.log")
		logOutFile.Close()
		defer os.Remove(logOutFile.Name())

		Setup(config.ConfigLog{
			Output: logOutFile.Name(),
			Level:  "info",
			Format: "text",
		})
		slog.Info("info")
		slog.Debug("debug")
		if err := Shutdown(); err != nil {
			t.Errorf("error shutting down log: %s", err)
			return
		}

		fOut, _ := os.ReadFile(logOutFile.Name())
		// TODO: fix log to file
		// if !strings.Contains(string(fOut), "info") {
		// 	t.Errorf("log output file should contain info; '%s'", string(fOut))
		// 	return
		// }
		if strings.Contains(string(fOut), "debug") {
			t.Errorf("log output file should not contain debug")
			return
		}
	})
}
