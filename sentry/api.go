package sentry

import (
	"time"

	"github.com/getsentry/sentry-go"
)

func SendSentryMsg(level sentry.Level, msg string, meta map[string]any) {
	sentry.WithScope(func(scope *sentry.Scope) {
		if meta != nil {
			scope.SetExtras(meta)
		}
		scope.SetLevel(level)
		sentry.CaptureMessage(msg)
	})
}

func SendSentryError(level sentry.Level, err error, meta map[string]any) {
	sentry.WithScope(func(scope *sentry.Scope) {
		if meta != nil {
			scope.SetExtras(meta)
		}
		scope.SetLevel(level)
		sentry.CaptureException(err)
	})
}

func Flush() error {
	sentry.Flush(5 * time.Second)
	return nil
}
