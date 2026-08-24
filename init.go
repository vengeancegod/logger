package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
)

type Config struct {
	Dir   string
	Level string
	App   string
}

type SlogLogger struct {
	logger slog.Logger
	cfg    Config
}

type Level string

const (
	LevelDebug Level = "D" //уровень подробной работы программы. Пишется только при установленной настройке в конфигурационном файле для конкретного модуля, либо для всех модулей. Пишутся ВСЕ действия программы.
	LevelInfo  Level = "I" // уровень, отображающий основную работу программы (основные действия). Данный уровень всегда активен.
	LevelWarn  Level = "W" //
	LevelError Level = "E" // уровень отображающий критические ошибки программы. Например: неудачное подключение к БД, не выполнение запросов к БД, ошибки приводящие к закрытию программы и т.д
	LevelFull  Level = "F" // уровень включает в себя все предыдущие настройки, а так же в лог должны писаться: полные запросы к БД, полученные данные от устройств и т.д
)

const maxFileSize = 100 * 1024 * 1024

type Handler struct {
	mu       *sync.Mutex
	system   string
	level    slog.Level
	out      io.Writer
	file     *os.File
	fileSize int64
	fileIdx  int
	date     string
	logDir   string
}

func New(cfg Config) (*SlogLogger, error) {
	if cfg.App == "" {
		cfg.App = "app"
	}

	if cfg.Level == "" {
		cfg.Level = "I"
	}
	h := &Handler{
		mu:     &sync.Mutex{},
		system: cfg.App,
		level:  parseLevel(cfg.Level),
		out:    os.Stdout,
		logDir: cfg.Dir,
	}

	if cfg.Dir != "" {
		if err := os.MkdirAll(cfg.Dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create log dir: %w", err)
		}
		if err := h.openNewFile(); err != nil {
			return nil, err
		}
	}

	return &SlogLogger{
		logger: *slog.New(h),
		cfg:    cfg,
	}, nil
}

func (l *SlogLogger) Info(msg string, args ...any) {
	l.logger.Info(msg, args...)
}

func (l *SlogLogger) Error(msg string, args ...any) {
	l.logger.Error(msg, args...)
}

func (l *SlogLogger) Warn(msg string, args ...any) {
	l.logger.Warn(msg, args...)
}

func (l *SlogLogger) Debug(msg string, args ...any) {
	l.logger.Debug(msg, args...)
}

func parseLevel(l string) slog.Level {
	switch Level(l) {
	case LevelDebug, LevelFull:
		return slog.LevelDebug
	case LevelError:
		return slog.LevelError
	case LevelWarn:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
