package xgin

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/joyant/koda/log"
)

const (
	ModeName = "xgin"
)

type Server struct {
	*gin.Engine
	Server   *http.Server
	config   *Config
	listener net.Listener
	exit     chan chan error
}

func newServer(config *Config) *Server {
	listener, err := net.Listen("tcp", config.Address())
	if err != nil {
		log.Panic("new xgin server err", log.FieldErrKind("listen err"), log.FieldErr(err))
	}
	gin.SetMode(config.Mode)

	// register middlewares
	ginServer := gin.New()
	ginServer.Use(
		recoverMiddleware(config.SlowQueryThresholdInMilli, config.DisableAccessLog),
		rateLimitingMiddleware(),
	)

	if config.RequestTimeout > 0 {
		ginServer.Use(timeoutMiddleware(time.Duration(config.RequestTimeout) * time.Second))
	}

	if !config.DisableMetrics {
		ginServer.Use(metricServerInterceptor())
	}

	if !config.DisableTracing {
		ginServer.Use(tracingServerInterceptor())
	}

	return &Server{
		Engine:   ginServer,
		config:   config,
		listener: listener,
		exit:     make(chan chan error),
	}
}

// Serve implements server.Server interface.
func (s *Server) Start() error {
	for _, route := range s.Engine.Routes() {
		log.Info("add route "+route.Path, log.FieldMethod(route.Method), log.String("path", route.Path))
	}
	s.Server = &http.Server{
		Addr:    s.config.Address(),
		Handler: s,
	}

	if s.config.ReadTimeout > 0 {
		s.Server.ReadTimeout = time.Duration(s.config.ReadTimeout) * time.Second
	}

	if s.config.WriteTimeout > 0 {
		s.Server.WriteTimeout = time.Duration(s.config.WriteTimeout) * time.Second
	}

	go s.Server.Serve(s.listener)
	log.Info("xgin server started ...", log.FieldMod(ModeName))

	go func() {
		ch := <-s.exit
		ch <- s.Server.Shutdown(context.Background())
	}()

	return nil
}

// Stop implements server.Server interface
// it will terminate gin server immediately
func (s *Server) Stop() error {
	ch := make(chan error)
	s.exit <- ch
	err := <-ch
	log.Info("xgin stopped", log.FieldMod(ModeName))
	return err
}

// Info returns server info, used by governor and consumer balancer
func (s *Server) String() string {
	return ModeName
}
