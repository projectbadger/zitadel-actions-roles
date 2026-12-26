package config

import "flag"

const (
	defaultFlagLogOutput = "stdout"
	defaultFlagLogFormat = "text"
	defaultFlagLogLevel  = "error"
)

type ConfigLog struct {
	Output       string `yaml:"output"`
	outputStdout bool   `yaml:"-"`
	Format       string `yaml:"format"`
	Level        string `yaml:"level"`
}

func (c *ConfigLog) setupFlags() {
	flag.StringVar(&c.Output, "log-output", "", "Log output. Default: "+defaultFlagLogOutput)
	flag.StringVar(&c.Format, "log-format", "", "Log format. Default: "+defaultFlagLogFormat)
	flag.StringVar(&c.Level, "log-level", "error", "Log level. Default: "+defaultFlagLogLevel)
}

func (c *ConfigLog) parse() error {
	switch c.Format {
	case "json", defaultFlagLogFormat:
	default:
		c.Format = defaultFlagLogFormat
	}
	switch c.Output {
	case "stdout", "-", "":
		c.outputStdout = true
		c.Output = defaultFlagLogOutput
	default:
		// c.Output = defaultFlagLogOutput
		c.outputStdout = false
	}
	switch c.Level {
	case "error", "warn", "info", "debug":
	default:
		c.Level = defaultFlagLogLevel
	}
	return nil
}

func (c *ConfigLog) applyIfEmpty(cfg *ConfigLog) {
	if (c.Format == "" || c.Format == defaultFlagLogFormat) && cfg.Format != "" {
		c.Format = cfg.Format
	}
	if (c.Output == "" || c.Output == defaultFlagLogOutput) && cfg.Output != "" {
		c.Output = cfg.Output
	}
	if (c.Level == "" || c.Level == defaultFlagLogLevel) && cfg.Level != "" {
		c.Level = cfg.Level
	}
	c.parse()
}

func (c *ConfigLog) StdoutOutput() bool {
	return c.outputStdout
}
