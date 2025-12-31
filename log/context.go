package log

import (
	"context"

	"github.com/opentracing/opentracing-go"
	"github.com/uber/jaeger-client-go"
)

// TraceIDFromContext get trace id from context
func TraceIDFromContext(ctx context.Context) string {
	span := opentracing.SpanFromContext(ctx)
	if span == nil {
		return ""
	}
	if sc, ok := span.Context().(jaeger.SpanContext); ok {
		return sc.TraceID().String()
	}
	return ""
}

// ContextWithTraceID set trace id to context
// This is useful when you want to pass trace id to a new goroutine
// Note: This function will try to restore a SpanContext from the traceID
// It assumes the use of Jaeger as the tracer implementation
func ContextWithTraceID(ctx context.Context, traceID string) context.Context {
	if traceID == "" {
		return ctx
	}

	id, err := jaeger.TraceIDFromString(traceID)
	if err != nil {
		return ctx
	}

	// Construct a SpanContext with the given TraceID
	// SpanID is set to 0, ParentID to 0, and Sampled to true
	spanContext := jaeger.NewSpanContext(id, jaeger.SpanID(0), jaeger.SpanID(0), true, nil)

	// Create a new Span with this context
	tracer := opentracing.GlobalTracer()
	span := tracer.StartSpan("async_task", opentracing.ChildOf(spanContext))

	// Return the context with the new span
	return opentracing.ContextWithSpan(ctx, span)
}

// CopySpan extracts the span from the source context and attaches it to the target context.
// This is useful when you want to propagate the tracing info to a new context (e.g. context.Background())
// to avoid propagating cancellation or deadlines.
func CopySpan(target context.Context, source context.Context) context.Context {
	span := opentracing.SpanFromContext(source)
	if span == nil {
		return target
	}
	return opentracing.ContextWithSpan(target, span)
}
