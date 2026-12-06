package logger

import (
	"os"
	"strings"

	"github.com/gookit/slog"
	"github.com/gookit/slog/handler"
)

// New builds the application logger.
//
// level accepts panic, fatal, error, warn, notice, info, debug, trace.
// In development the output is a colored text line; otherwise it stays plain.
func New(level string, env string) *slog.Logger {
	h := handler.ConsoleWithMaxLevel(parseLevel(level))

	if strings.EqualFold(env, "development") {
		f := slog.NewTextFormatter()
		f.EnableColor = true
		h.SetFormatter(f)
	} else {
		h.SetFormatter(slog.NewJSONFormatter())
	}

	l := slog.NewWithHandlers(h)
	l.ChannelName = "app"
	l.LowerLevelName = true
	l.ReportCaller = true
	l.CallerSkip = 6
	// gookit/slog leaves ExitFunc nil, so Fatal would only log and continue.
	l.ExitFunc = os.Exit

	return l
}

// parseLevel maps a level name to a slog level, defaulting to info.
func parseLevel(level string) slog.Level {
	name := strings.ToLower(strings.TrimSpace(level))
	if name == "" {
		return slog.InfoLevel
	}
	return slog.LevelByName(name)
}
