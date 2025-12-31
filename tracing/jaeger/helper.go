package jaeger

import (
	"context"

	"github.com/joyant/koda/tracing"
	"github.com/uber/jaeger-client-go"
)

func GetTraceID(ctx context.Context) string {
	span := tracing.SpanFromContext(ctx)
	if span == nil {
		return ""
	}
	if sc, ok := span.Context().(jaeger.SpanContext); ok {
		return sc.TraceID().String()
	}
	return ""
}
