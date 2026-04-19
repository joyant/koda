package main

import (
	"fmt"

	"github.com/joyant/koda"
	"github.com/joyant/koda/log"
	"github.com/joyant/koda/server"
	"github.com/joyant/koda/server/xgrpc"
	"google.golang.org/grpc/health"
	grpc_health_v1 "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	var application koda.Application
	err := application.Startup()
	if err != nil {
		panic(err)
	}

	// start server
	application.WithServer(startHTTPServer())
	err = application.Run()
	if err != nil {
		log.Error(
			fmt.Sprintf("error occured in main[%s]", err),
			log.FieldMod("main"),
		)
	}
}

func startHTTPServer() server.Server {
	s := xgrpc.DefaultConfig().BuildServer()
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	return s
}
