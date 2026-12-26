package log

import (
	"io"
	"log/slog"
	"os"

	"github.com/projectbadger/zitadel-actions-roles/pkg/config"
)

const (
	CtxKeyLogFields    contextKeyLog = "log"
	CtxKeyLoggerFields contextKeyLog = "logger"
)

var (
	slogLevel  slog.Level
	writerFile *os.File
	writer     io.Writer
)

type contextKeyLog string

func Setup(cfg config.ConfigLog) error {
	var writer io.Writer
	if cfg.StdoutOutput() {
		writer = os.Stdout
	} else {
		var err error
		writerFile, err = os.OpenFile(cfg.Output, os.O_CREATE|os.O_APPEND, 0644)
		if err != nil {
			return err
		}
		writer = io.MultiWriter(os.Stdout, writerFile)
		writer.Write([]byte("log started\n"))
	}
	// var slogLevel slog.Level
	var logger *slog.Logger = getSlogLogger(cfg.Format, writer, getSlogHandlerOpts(cfg.Level))
	slog.SetDefault(logger)

	return nil
}

func Shutdown() error {
	if writerFile != nil {
		err := writerFile.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func getSlogHandlerOpts(level string) *slog.HandlerOptions {
	return &slog.HandlerOptions{
		Level: getSlogLevel(level),
	}
}

func getSlogLevel(level string) slog.Level {
	switch level {
	case "error":
		return slog.LevelError
	case "warn", "warning":
		return slog.LevelWarn
	case "info":
		return slog.LevelInfo
	case "debug":
		return slog.LevelDebug
	default:
		return slog.LevelInfo
	}
}

func getSlogLogger(format string, writer io.Writer, opts *slog.HandlerOptions) *slog.Logger {
	var logger *slog.Logger
	if format == "json" {
		logger = slog.New(slog.NewJSONHandler(writer, opts))
	} else {
		logger = slog.New(slog.NewTextHandler(writer, opts))
	}
	return logger
}

// func ContextWithRequestFields(ctx context.Context, handlerName string) context.Context {
// 	newCtx := context.WithValue(ctx, CtxKeyLogFields, handlerName)
// 	return newCtx
// }
