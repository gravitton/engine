package enginetest

import (
	"log/slog"
	"strings"
)

// failure is an error a test fails on, printed on one line as slog's text handler logs it, so the
// fields of an errors.Error and its cause are printed beside its message.
type failure struct {
	err error
}

// String returns the error as the text handler writes it under the key err, without the time, the
// level and the message of the record.
func (f failure) String() string {
	var b strings.Builder
	slog.New(slog.NewTextHandler(&b, &slog.HandlerOptions{ReplaceAttr: f.attribute})).Error("", "err", f.err)

	return strings.TrimSuffix(b.String(), "\n")
}

// attribute drops the time, the level and the message of the record, keeping the error.
func (f failure) attribute(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 && (attr.Key == slog.TimeKey || attr.Key == slog.LevelKey || attr.Key == slog.MessageKey) {
		return slog.Attr{}
	}

	return attr
}
