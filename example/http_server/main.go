package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joyant/koda"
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
		panic(fmt.Sprintf("%+v", err))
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
	s := xgin.FromConfig("server").BuildServer()
	RegisterRouters(s.Engine)
	return s
}

func RegisterRouters(g *gin.Engine) {
	group := g.Group("/api/v1")
	group.GET("/test_log", TestTracingLog)
}

func TestTracingLog(c *gin.Context) {
	logger := log.LogFromContext(c.Request.Context())
	logger.AddGlobalFields(log.String("globalkey", "value"))
	logger.Info(
		"test log",
		log.FieldMod("test_log"),
	)

	InnerFunc(c.Request.Context())
	data := gin.H{
		"code": 200,
		"msg":  "ok",
	}
	c.JSON(http.StatusOK, data)
}

func InnerFunc(ctx context.Context) {
	logger := log.LogFromContext(ctx)
	logger.Info(
		"inner fun log",
		log.FieldMod("test_log"),
	)
}
