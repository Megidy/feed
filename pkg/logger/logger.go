package logger

import (
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"
)

var once sync.Once
var log *slog.Logger

func NewLogger(logLevel string) *slog.Logger {
	once.Do(func() {
		level := parseLevel(logLevel)

		opts := &slog.HandlerOptions{
			Level: level,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					return slog.Attr{
						Key:   slog.TimeKey,
						Value: slog.StringValue(a.Value.Time().Format(time.RFC3339Nano)),
					}
				}
				return a
			},
		}

		handler := slog.NewJSONHandler(os.Stdout, opts)
		log = slog.New(handler)
	})

	return log
}

func parseLevel(lvl string) slog.Level {
	switch strings.ToLower(lvl) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
