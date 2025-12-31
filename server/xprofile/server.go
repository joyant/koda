package xprofile

import (
	"net"
	"net/http"

	"github.com/joyant/koda/log"
)

const ModeName = "xprofile"

type Server struct {
	*http.Server
	listener net.Listener
	config   *Config
	exit     chan chan error
}

func newServer(config *Config) *Server {
	var listener, err = net.Listen(config.Network, config.Address())
	if err != nil {
		log.Panic("profile start error", log.FieldMod(ModeName), log.FieldErr(err))
	}

	return &Server{
		Server: &http.Server{
			Addr:    config.Address(),
			Handler: DefaultServeMux,
		},
		listener: listener,
		config:   config,
		exit:     make(chan chan error),
	}
}

func (s *Server) Start() error {
	go s.Server.Serve(s.listener)
	log.Info("profile started", log.FieldMod(ModeName))
	go func() {
		ch := <-s.exit
		ch <- s.Server.Close()
	}()
	return nil
}

// Stop ..
func (s *Server) Stop() error {
	ch := make(chan error)
	s.exit <- ch
	err := <-ch
	log.Info("profile stopped", log.FieldMod(ModeName))
	return err
}

func (s *Server) String() string {
	return ModeName
}
