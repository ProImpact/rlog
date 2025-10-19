package rlog

import (
	"log/slog"
	"os"
)

func newErrLogger(f *FileLogRotation) *slog.Logger {
	errHandlerhandler := slog.NewJSONHandler(f, &slog.HandlerOptions{
		Level: slog.LevelError,
	})
	logger := slog.New(errHandlerhandler)
	return logger
}

func newInfoLogger() *slog.Logger {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo | slog.LevelDebug,
	}))
	return logger
}

type Logger struct {
	errHandler  *slog.Logger
	infoHanlder *slog.Logger
}

func NewLogger(f *FileLogRotation) *Logger {
	return &Logger{
		errHandler:  newErrLogger(f),
		infoHanlder: newInfoLogger(),
	}
}

func (l *Logger) Info(msg string, args ...any) {
	l.infoHanlder.Info(msg, args...)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.infoHanlder.Debug(msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.errHandler.Error(msg, args...)
}
