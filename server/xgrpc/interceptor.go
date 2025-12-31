package xgrpc

import (
	"context"
	"fmt"
	"net"
	"runtime"
	"strings"
	"time"

	"github.com/joyant/koda/constant"
	"github.com/joyant/koda/log"
	"github.com/joyant/koda/metrics"
	"github.com/joyant/koda/ratelimiter"
	"github.com/joyant/koda/tracing"
	"github.com/opentracing/opentracing-go/ext"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

func prometheusUnaryServerInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	startTime := time.Now()
	resp, err := handler(ctx, req)
	code := ExtractCodes(err)
	metrics.ServerHandleSummary.Observe(time.Since(startTime).Seconds(), metrics.TypeGRPCUnary, info.FullMethod, extractAID(ctx))
	metrics.ServerHandleCounter.Inc(metrics.TypeGRPCUnary, info.FullMethod, extractAID(ctx), code.GetMessage())
	return resp, err
}

func prometheusStreamServerInterceptor(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	startTime := time.Now()
	err := handler(srv, ss)
	code := ExtractCodes(err)
	metrics.ServerHandleSummary.Observe(time.Since(startTime).Seconds(), metrics.TypeGRPCStream, info.FullMethod, extractAID(ss.Context()))
	metrics.ServerHandleCounter.Inc(metrics.TypeGRPCStream, info.FullMethod, extractAID(ss.Context()), code.GetMessage())
	return err
}

func traceUnaryServerInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	span, ctx := tracing.StartSpanFromContext(
		ctx,
		info.FullMethod,
		tracing.FromIncomingContext(ctx),
		tracing.TagComponent("gRPC"),
		tracing.TagSpanKind("server.unary"),
	)

	defer span.Finish()

	resp, err := handler(ctx, req)

	if err != nil {
		code := codes.Unknown
		if s, ok := status.FromError(err); ok {
			code = s.Code()
		}
		span.SetTag("code", code)
		ext.Error.Set(span, true)
		span.LogFields(tracing.String("event", "error"), tracing.String("message", err.Error()))
	}
	return resp, err
}

type contextedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context ...
func (css contextedServerStream) Context() context.Context {
	return css.ctx
}

func traceStreamServerInterceptor(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	span, ctx := tracing.StartSpanFromContext(
		ss.Context(),
		info.FullMethod,
		tracing.FromIncomingContext(ss.Context()),
		tracing.TagComponent("gRPC"),
		tracing.TagSpanKind("server.stream"),
		tracing.CustomTag("isServerStream", info.IsServerStream),
	)
	defer span.Finish()

	return handler(srv, contextedServerStream{
		ServerStream: ss,
		ctx:          ctx,
	})
}

func extractAID(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		return strings.Join(md.Get("aid"), ",")
	}
	return "unknown"
}

func defaultStreamServerInterceptor(slowQueryThresholdInMilli int64, disableAccessLog bool) grpc.StreamServerInterceptor {
	return func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		var beg = time.Now()
		var fields = make([]log.Field, 0, 8)
		var event = "normal"
		defer func() {
			if slowQueryThresholdInMilli > 0 {
				if int64(time.Since(beg))/1e6 > slowQueryThresholdInMilli {
					event = "slow"
				}
			}

			if rec := recover(); rec != nil {
				switch rec := rec.(type) {
				case error:
					err = rec
				default:
					err = fmt.Errorf("%v", rec)
				}
				stack := make([]byte, 4096)
				stack = stack[:runtime.Stack(stack, true)]
				fields = append(fields, log.FieldStack(stack))
				event = "recover"
			}

			fields = append(fields,
				log.Any("grpc interceptor type", "unary"),
				log.FieldMethod(info.FullMethod),
				log.FieldCost(time.Since(beg)),
				log.FieldEvent(event),
			)

			for key, val := range getPeer(stream.Context()) {
				fields = append(fields, log.Any(key, val))
			}

			if err != nil {
				fields = append(fields, zap.String("err", err.Error()))
				log.Error("access", fields...)
				return
			}
			if !disableAccessLog {
				log.Info("access", fields...)
			}
		}()
		return handler(srv, stream)
	}
}

func defaultUnaryServerInterceptor(slowQueryThresholdInMilli int64, disableAccessLog bool) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		var beg = time.Now()
		var fields = make([]log.Field, 0, 8)
		var event = "normal"
		defer func() {
			if slowQueryThresholdInMilli > 0 {
				if int64(time.Since(beg))/1e6 > slowQueryThresholdInMilli {
					event = "slow"
				}
			}
			if rec := recover(); rec != nil {
				switch rec := rec.(type) {
				case error:
					err = rec
				default:
					err = fmt.Errorf("%v", rec)
				}

				stack := make([]byte, 4096)
				stack = stack[:runtime.Stack(stack, true)]
				fields = append(fields, log.FieldStack(stack))
				event = "recover"
			}

			fields = append(fields,
				log.Any("grpc interceptor type", "unary"),
				log.FieldMethod(info.FullMethod),
				log.FieldCost(time.Since(beg)),
				log.FieldEvent(event),
			)

			for key, val := range getPeer(ctx) {
				fields = append(fields, log.Any(key, val))
			}

			if err != nil {
				fields = append(fields, zap.String("err", err.Error()))
				log.Error("access", fields...)
				return
			}
			if !disableAccessLog {
				log.Info("access", fields...)
			}
		}()
		return handler(ctx, req)
	}
}

func rateLimitingUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	limiter := ratelimiter.GetMiddlewareLimiter()
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if !ratelimiter.EnableMiddleware() {
			return handler(ctx, req)
		}

		done, allow := limiter.AllowWithDone()
		if !allow {
			log.Error("global limiter", log.FieldMod("grpc"), log.Any("limiter_stat", limiter.Stat()))
			return nil, constant.ErrServiceOverloaded
		}
		h, err := handler(ctx, req)
		done()
		return h, err
	}
}

func getClientIP(ctx context.Context) (string, error) {
	pr, ok := peer.FromContext(ctx)
	if !ok {
		return "", fmt.Errorf("[getClinetIP] invoke FromContext() failed")
	}
	if pr.Addr == net.Addr(nil) {
		return "", fmt.Errorf("[getClientIP] peer.Addr is nil")
	}
	addSlice := strings.Split(pr.Addr.String(), ":")
	return addSlice[0], nil
}

func getPeer(ctx context.Context) map[string]string {
	var peerMeta = make(map[string]string)
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if val, ok := md["aid"]; ok {
			peerMeta["aid"] = strings.Join(val, ";")
		}
		var clientIP string
		if val, ok := md["client-ip"]; ok {
			clientIP = strings.Join(val, ";")
		} else {
			ip, err := getClientIP(ctx)
			if err == nil {
				clientIP = ip
			}
		}
		peerMeta["clientIP"] = clientIP
		if val, ok := md["client-host"]; ok {
			peerMeta["host"] = strings.Join(val, ";")
		}
	}
	return peerMeta

}
