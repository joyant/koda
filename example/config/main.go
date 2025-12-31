package main

import (
	"fmt"

	"github.com/joyant/koda"
	"github.com/joyant/koda/config"
	"github.com/joyant/koda/log"
	"github.com/joyant/koda/server"
	"github.com/joyant/koda/server/xgin"
)

func main() {
	//m := map[string]string{
	//	"MSE_ACCESSKEY":   "",
	//	"MSE_SECRETKEY":   "",
	//	"MSE_SERVER_ADDR": "",
	//	"MSE_NAMESPACE":   "",
	//	"MSE_DATAID":      "",
	//	"MSE_GROUP":       "",
	//}
	//for k, v := range m {
	//	os.Setenv(k, v)
	//}

	var application koda.Application
	err := application.Startup()
	if err != nil {
		panic(err)
	}

	//redisReqTimeout := config.DeepGet("redis.timeout").Duration(3 * time.Second)
	//fmt.Printf("timeout=%+v\n", redisReqTimeout)
	sentryLevel := config.DeepGet("log.sentry_level").String("info")
	logLevel := config.DeepGet("log_level").String("")
	testConfig := config.DeepGet("test_config").StringSlice([]string{})

	fmt.Printf("sentry level:%s\n", sentryLevel)
	fmt.Printf("log level:%s\n", logLevel)
	fmt.Printf("test config:%+v\n", testConfig)

	// sartart serve3r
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
	s := xgin.FromConfig("server").Build()
	ginServer := s.(*xgin.Server)
	RegisterRouters(ginServer)
	return s
}

func RegisterRouters(s *xgin.Server) {

}
