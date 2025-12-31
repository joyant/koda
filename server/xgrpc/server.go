package xgrpc

import (
	"net"

	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	"github.com/joyant/koda/constant"
	"github.com/joyant/koda/log"
	"google.golang.org/grpc"
)

const (
	ModeName = "xgrpc"
)

type Server struct {
	*grpc.Server
	listener net.Listener
	config   *Config
	exit     chan chan error

	unaryInts  []grpc.UnaryServerInterceptor
	streamInts []grpc.StreamServerInterceptor
}

type ServerOption func(o *Server)

func UnaryInterceptor(in ...grpc.UnaryServerInterceptor) ServerOption {
	return func(s *Server) {
		s.unaryInts = in
	}
}

func StreamInterceptor(in ...grpc.StreamServerInterceptor) ServerOption {
	return func(s *Server) {
		s.streamInts = in
	}
}

func newServer(config *Config, serverOptions ...ServerOption) *Server {
	srv := Server{
		config: config,
	}

	for _, opt := range serverOptions {
		opt(&srv)
	}

	var streamInterceptors = []grpc.StreamServerInterceptor{defaultStreamServerInterceptor(config.SlowQueryThresholdInMilli, config.DisableAccessLog)}
	var unaryInterceptors = []grpc.UnaryServerInterceptor{
		defaultUnaryServerInterceptor(config.SlowQueryThresholdInMilli, config.DisableAccessLog),
		grpc_recovery.UnaryServerInterceptor(),
		rateLimitingUnaryServerInterceptor(),
	}
	if !config.DisableTracing {
		streamInterceptors = append(streamInterceptors, traceStreamServerInterceptor)
		unaryInterceptors = append(unaryInterceptors, traceUnaryServerInterceptor)
	}

	if len(srv.streamInts) > 0 {
		streamInterceptors = append(streamInterceptors, srv.streamInts...)
	}
	if len(srv.unaryInts) > 0 {
		unaryInterceptors = append(unaryInterceptors, srv.unaryInts...)
	}

	opts := make([]grpc.ServerOption, 0)
	opts = append(opts,
		grpc.StreamInterceptor(StreamInterceptorChain(streamInterceptors...)),
		grpc.UnaryInterceptor(UnaryInterceptorChain(unaryInterceptors...)),
	)

	if config.MaxSendMsgSize > 0 {
		opts = append(opts, grpc.MaxSendMsgSize(config.MaxSendMsgSize))
	}
	if config.MaxRecvMsgSize > 0 {
		opts = append(opts, grpc.MaxRecvMsgSize(config.MaxRecvMsgSize))
	}
	if config.InitialWindowSize > 0 {
		opts = append(opts, grpc.InitialWindowSize(config.InitialWindowSize))
	}
	if config.InitialConnWindowSize > 0 {
		opts = append(opts, grpc.InitialConnWindowSize(config.InitialConnWindowSize))
	}

	rpcServer := grpc.NewServer(opts...)
	listener, err := net.Listen(config.Network, config.Address())
	if err != nil {
		log.Panic(
			"new grpc server err",
			log.FieldErrKind(constant.ErrKindListenErr),
			log.FieldErr(err),
		)
	}
	srv.Server = rpcServer
	srv.listener = listener
	srv.exit = make(chan chan error)

	return &srv
}

// Serve implements server.Server interface.
func (s *Server) Start() error {
	go s.Server.Serve(s.listener)
	log.Info("xgrpc server started ...", log.FieldMod(ModeName))

	go func() {
		ch := <-s.exit
		s.Server.GracefulStop()
		ch <- nil
	}()

	return nil
}

// Stop implements server.Server interface
// it will terminate gin server immediately
func (s *Server) Stop() error {
	ch := make(chan error)
	s.exit <- ch
	err := <-ch
	log.Info("xgrpc stopped", log.FieldMod(ModeName))
	return err
}

// Info returns server info, used by governor and consumer balancer
func (s *Server) String() string {
	return ModeName
}
