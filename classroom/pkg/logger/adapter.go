package logger

import (
	"log/slog"
)

type SlogAdapter struct {
	logger *slog.Logger
}

func NewSlogAdapter(logger *slog.Logger) *SlogAdapter {
	return &SlogAdapter{logger: logger}
}

func (l *SlogAdapter) Info(msg string, fields ...any) {
	l.logger.Info(msg, fields...)
}

func (l *SlogAdapter) Error(msg string, fields ...any) {
	l.logger.Error(msg, fields...)
}

func (l *SlogAdapter) Debug(msg string, fields ...any) {
	l.logger.Debug(msg, fields...)
}

func (l *SlogAdapter) Warn(msg string, fields ...any) {
	l.logger.Warn(msg, fields...)
}
