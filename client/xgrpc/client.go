package xgrpc

import (
	"context"
	"fmt"

	"github.com/joyant/koda/log"
	"github.com/joyant/koda/tracing"
	"github.com/opentracing/opentracing-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func DefaultDial(address string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	options := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
		grpc.WithChainUnaryInterceptor(ClientTracingInterceptor),
	}

	if len(opts) > 0 {
		options = append(options, opts...)
	}
	return grpc.Dial(address, options...)
}

func ClientTracingInterceptor(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, method)
	defer span.Finish()
	ctx = injectSpanContext(ctx)
	return invoker(ctx, method, req, reply, cc, opts...)
}

func injectSpanContext(ctx context.Context) context.Context {
	span := opentracing.SpanFromContext(ctx)
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		md = metadata.New(nil)
	} else {
		md = md.Copy()
	}
	mdWriter := tracing.MetadataReaderWriter{MD: md}
	err := opentracing.GlobalTracer().Inject(span.Context(), opentracing.HTTPHeaders, mdWriter)
	if err != nil {
		log.Error(fmt.Sprintf("inject tracer error %s ", err))
	}
	return metadata.NewOutgoingContext(ctx, md)
}
