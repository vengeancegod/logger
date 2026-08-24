package logger

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	date := r.Time.Format("02.01.2006")
	timeStr := r.Time.Format("15:04:05.000")
	level := levelToString(r.Level)

	attrs := ""
	r.Attrs(func(a slog.Attr) bool {
		attrs += fmt.Sprintf(" %s %v", a.Key, a.Value)
		return true
	})

	line := fmt.Sprintf("[%s][%s][%s][%s][%s%s]\n", date, timeStr, h.system, level, r.Message, attrs)

	h.mu.Lock()
	defer h.mu.Unlock()

	fmt.Fprint(h.out, line)

	if h.file != nil {
		today := r.Time.Format("02_01_2006")

		if today != h.date {
			h.archiveLogs()
			h.fileIdx = 0
			h.openNewFile()
		}

		if h.fileSize >= maxFileSize {
			h.fileIdx++
			h.openNewFile()
		}

		n, _ := h.file.WriteString(line)
		h.fileSize += int64(n)
	}

	return nil
}

func (h *Handler) WithAttrs(_ []slog.Attr) slog.Handler {
	h2 := *h
	return &h2
}

func (h *Handler) WithGroup(_ string) slog.Handler {
	h2 := *h
	return &h2
}

func (h *Handler) openNewFile() error {
	now := time.Now()
	h.date = now.Format("02_01_2006")

	var filename string
	if h.fileIdx == 0 {
		filename = filepath.Join(h.logDir, fmt.Sprintf("%s_%s.log", h.system, h.date))
	} else {
		filename = filepath.Join(h.logDir, fmt.Sprintf("%s_%s_%d.log", h.system, h.date, h.fileIdx))
	}

	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	header := fmt.Sprintf("{\n\"AppName\" = \"%s\"\n\"LogDate\" = \"%s\"\n\"Format\" = [\"Date\",\"Time\",\"M\",\"Level\",\"Message\"]\n}\n",
		h.system, now.Format("02.01.2006"))

	n, _ := f.WriteString(header)

	if h.file != nil {
		h.file.Close()
	}

	h.file = f
	h.fileSize = int64(n)
	return nil
}

func (h *Handler) archiveLogs() error {
	pattern := filepath.Join(h.logDir, fmt.Sprintf("%s_%s*.log", h.system, h.date))
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		return err
	}

	archiveName := filepath.Join(h.logDir, fmt.Sprintf("logs_%s.zip", h.date))
	archive, err := os.Create(archiveName)
	if err != nil {
		return err
	}
	defer archive.Close()

	w := zip.NewWriter(archive)
	defer w.Close()

	for _, f := range files {
		src, err := os.Open(f)
		if err != nil {
			return err
		}

		dst, err := w.Create(filepath.Base(f))
		if err != nil {
			src.Close()
			return err
		}

		_, err = io.Copy(dst, src)
		src.Close()
		if err != nil {
			return err
		}
		os.Remove(f)
	}

	return nil
}

func levelToString(l slog.Level) string {
	switch {
	case l >= slog.LevelError:
		return string(LevelError)
	case l >= slog.LevelWarn:
		return string(LevelWarn)
	case l >= slog.LevelInfo:
		return string(LevelInfo)
	case l >= slog.LevelDebug:
		return string(LevelDebug)
	default:
		return string(LevelFull)
	}
}
