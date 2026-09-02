// Package diagnostic carries opt-in, secret-safe operational diagnostics.
package diagnostic

import (
	"context"
	"fmt"
	"io"
)

// Level controls which diagnostic entries are emitted.
type Level uint8

const (
	Off Level = iota
	Verbose
	Debug
)

type contextKey struct{}

type configuration struct {
	writer io.Writer
	level  Level
}

// WithLogger returns a context that writes diagnostics at the requested level.
func WithLogger(ctx context.Context, writer io.Writer, level Level) context.Context {
	if writer == nil || level == Off {
		return ctx
	}
	return context.WithValue(ctx, contextKey{}, configuration{writer: writer, level: level})
}

// Verbosef writes an operational message when verbose diagnostics are enabled.
func Verbosef(ctx context.Context, format string, args ...any) {
	write(ctx, Verbose, format, args...)
}

// Debugf writes a detailed operational message when debug diagnostics are enabled.
func Debugf(ctx context.Context, format string, args ...any) {
	write(ctx, Debug, format, args...)
}

func write(ctx context.Context, minimum Level, format string, args ...any) {
	configured, ok := ctx.Value(contextKey{}).(configuration)
	if !ok || configured.level < minimum {
		return
	}
	_, _ = fmt.Fprintf(configured.writer, format+"\n", args...)
}
