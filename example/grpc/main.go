package main

import (
	"context"
	"fmt"

	"github.com/joyant/koda"
	"github.com/joyant/koda/log"
	"github.com/joyant/koda/server"
	"github.com/joyant/koda/server/xgrpc"
	"google.golang.org/grpc/examples/helloworld/helloworld"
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
	helloworld.RegisterGreeterServer(s, new(Greeter))
	return s
}

type Greeter struct {
	helloworld.UnimplementedGreeterServer
}

func (g Greeter) SayHello(context context.Context, request *helloworld.HelloRequest) (*helloworld.HelloReply, error) {
	return &helloworld.HelloReply{
		Message: "Hello lele",
	}, nil
}
