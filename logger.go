package nalarcrawl

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type colorHandler struct {
	out    io.Writer
	level  slog.Leveler
	groups []string
	attrs  []boundAttr
	mu     *sync.Mutex
}

type boundAttr struct {
	groups []string
	attr   slog.Attr
}

const (
	colorReset  = "\033[0m"
	colorGray   = "\033[90m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorCyan   = "\033[36m"
)

func newLogger() *slog.Logger {
	return slog.New(&colorHandler{
		out:   os.Stderr,
		level: slog.LevelDebug,
		mu:    &sync.Mutex{},
	})
}

func (h *colorHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *colorHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder

	color := colorForLevel(r.Level)

	b.WriteString(colorGray)
	b.WriteString(r.Time.Format(time.TimeOnly))
	b.WriteString(colorReset)
	b.WriteByte(' ')

	b.WriteString(color)
	b.WriteString(fmt.Sprintf("%-5s", r.Level.String()))
	b.WriteString(colorReset)
	b.WriteByte(' ')

	b.WriteString(r.Message)

	for _, a := range h.attrs {
		appendAttr(&b, a.groups, a.attr)
	}

	r.Attrs(func(a slog.Attr) bool {
		appendAttr(&b, h.groups, a)
		return true
	})

	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()

	_, err := io.WriteString(h.out, b.String())
	return err
}

func (h *colorHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := h.clone()

	for _, attr := range attrs {
		clone.attrs = append(clone.attrs, boundAttr{
			groups: append([]string(nil), h.groups...),
			attr:   attr,
		})
	}

	return clone
}

func (h *colorHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	clone := h.clone()
	clone.groups = append(clone.groups, name)

	return clone
}

func (h *colorHandler) clone() *colorHandler {
	return &colorHandler{
		out:    h.out,
		level:  h.level,
		groups: append([]string(nil), h.groups...),
		attrs:  append([]boundAttr(nil), h.attrs...),
		mu:     h.mu,
	}
}

func colorForLevel(level slog.Level) string {
	switch {
	case level < slog.LevelInfo:
		return colorGray
	case level < slog.LevelWarn:
		return colorGreen
	case level < slog.LevelError:
		return colorYellow
	default:
		return colorRed
	}
}

func appendAttr(b *strings.Builder, groups []string, attr slog.Attr) {
	attr.Value = attr.Value.Resolve()

	if attr.Equal(slog.Attr{}) {
		return
	}

	if attr.Value.Kind() == slog.KindGroup {
		for _, nested := range attr.Value.Group() {
			appendAttr(b, appendGroup(groups, attr.Key), nested)
		}
		return
	}

	b.WriteByte(' ')
	b.WriteString(colorCyan)
	b.WriteString(strings.Join(appendGroup(groups, attr.Key), "."))
	b.WriteString(colorReset)
	b.WriteByte('=')

	value := attr.Value.Any()

	if str, ok := value.(string); ok {
		b.WriteString(strconv.Quote(str))
	} else {
		b.WriteString(fmt.Sprint(value))
	}
}

func appendGroup(groups []string, name string) []string {
	if name == "" {
		return groups
	}

	result := make([]string, 0, len(groups)+1)
	result = append(result, groups...)
	result = append(result, name)

	return result
}
