package config

import (
	"testing"
)

func TestConfigLog(t *testing.T) {
	t.Run("Test Stdout", func(t *testing.T) {
		cfg := &ConfigLog{
			outputStdout: true,
			Output:       "stdout",
		}
		if !cfg.StdoutOutput() {
			t.Errorf("should have stdout output")
			return
		}
		cfg.outputStdout = false
		cfg.Output = "./log.log"
		if cfg.StdoutOutput() {
			t.Errorf("should not have stdout output")
		}
	})

	t.Run("Test parse", func(t *testing.T) {
		tests := map[string]struct {
			Config         ConfigLog
			ExpectedFormat string
			ExpectedOutput string
			// ExpectedLevel slog.Level
		}{
			"empty": {
				Config:         ConfigLog{},
				ExpectedFormat: "text",
				ExpectedOutput: "stdout",
			},
			"json stdout": {
				Config: ConfigLog{
					Format: "json",
					Output: "stdout",
				},
				ExpectedFormat: "json",
				ExpectedOutput: "stdout",
			},
			"text file": {
				Config: ConfigLog{
					Output: "./log.log",
					Format: "text",
				},
				ExpectedFormat: "text",
				ExpectedOutput: "./log.log",
			},
		}
		for name, test := range tests {
			t.Run(name, func(t *testing.T) {
				err := test.Config.parse()
				if err != nil {
					t.Errorf("unexpected error: %s", err)
					return
				}
				if test.Config.Format != test.ExpectedFormat {
					t.Errorf("format does not match, expected '%s', got '%s'", test.ExpectedFormat, test.Config.Format)
				}
				if test.Config.Output != test.ExpectedOutput {
					t.Errorf("format does not match, expected '%s', got '%s'", test.ExpectedOutput, test.Config.Output)
				}
			})
		}

	})
}
