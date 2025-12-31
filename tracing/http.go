package tracing

import (
	"context"
	"fmt"
	"net/http"

	httpClient "github.com/joyant/koda/client/http"
	"github.com/joyant/koda/log"
	"github.com/opentracing/opentracing-go"
)

func StartHttpSpan() httpClient.RequestFunc {
	return func(ctx context.Context, req *http.Request) context.Context {
		opts := []opentracing.Tag{
			TagComponent("http"),
			TagSpanKind("client"),
			CustomTag("http.url", req.URL.Path),
			CustomTag("http.method", req.Method),
		}

		span, ctx, err := CreateHttpSpan(ctx, req.Method+" "+req.URL.Path, req.Header)
		if err != nil {
			log.Error("inject tracing error", log.FieldMod("tracing"))
		}

		if span != nil {
			for _, v := range opts {
				span.SetTag(v.Key, v.Value)
			}
		}
		return ctx
	}
}

func EndHttpSpan() httpClient.ClientFinalizerFunc {
	return func(ctx context.Context, err error) {
		span := SpanFromContext(ctx)
		if span != nil {
			span.Finish()
		}
	}
}

func CreateHttpSpan(ctx context.Context, operationName string, headers http.Header) (opentracing.Span, context.Context, error) {
	span, ctx := StartSpanFromContext(ctx, operationName)
	err := GetGlobalTracer().Inject(span.Context(), opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(headers))
	if err != nil {
		return span, ctx, fmt.Errorf("create http span: %w", err)
	}
	return span, ctx, nil
}
