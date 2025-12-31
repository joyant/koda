package tracing

import (
	"context"

	"github.com/opentracing/opentracing-go"
	tlog "github.com/opentracing/opentracing-go/log"
)

const (
	ModName = "tracing"
)

var (
	// String ...
	String = tlog.String
)

// GetGlobalTracer ...
func GetGlobalTracer() opentracing.Tracer {
	return opentracing.GlobalTracer()
}

// SetGlobalTracer ...
func SetGlobalTracer(tracer opentracing.Tracer) {
	opentracing.SetGlobalTracer(tracer)
}

// Start ...
func StartSpanFromContext(ctx context.Context, op string, opts ...opentracing.StartSpanOption) (opentracing.Span, context.Context) {
	return opentracing.StartSpanFromContext(ctx, op, opts...)
}

// SpanFromContext ...
func SpanFromContext(ctx context.Context) opentracing.Span {
	return opentracing.SpanFromContext(ctx)
}
