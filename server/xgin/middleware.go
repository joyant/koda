package xgin

import (
	"bytes"
	"context"
	"fmt"
	"io/ioutil"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joyant/koda/constant"
	"github.com/joyant/koda/log"
	"github.com/joyant/koda/metrics"
	"github.com/joyant/koda/ratelimiter"
	"github.com/joyant/koda/tracing"
	"go.uber.org/zap"
)

var (
	dunno     = []byte("???")
	centerDot = []byte("·")
	dot       = []byte(".")
	slash     = []byte("/")
)

func recoverMiddleware(slowQueryThresholdInMilli uint64, disableAccessLog bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var beg = time.Now()
		var fields = make([]log.Field, 0, 8)
		var brokenPipe bool
		defer func() {
			//Latency
			theLogger := log.LogFromContext(c.Request.Context())
			fields = append(fields, theLogger.GetGlobalFields()...)
			costDuration := time.Since(beg)
			fields = append(fields, log.FieldCost(costDuration))
			isSlow := false
			if slowQueryThresholdInMilli > 0 {
				if cost := uint64(costDuration) / 1e6; cost > slowQueryThresholdInMilli {
					fields = append(fields, zap.Uint64("slow", cost))
					isSlow = true
				}
			}
			if rec := recover(); rec != nil {
				if ne, ok := rec.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}
				var err = rec.(error)
				fields = append(fields, zap.ByteString("stack", stack(3)))
				fields = append(fields, zap.String("err", err.Error()))
				theLogger.Error("access error", fields...)
				theLogger.Info("access", fields...)
				// If the connection is dead, we can't write a status to it.
				if brokenPipe {
					c.Error(err) // nolint: errcheck
					c.Abort()
					return
				}
				c.AbortWithStatus(http.StatusInternalServerError)
				return
			}

			fields = append(fields,
				zap.String("method", c.Request.Method),
				zap.Int("code", c.Writer.Status()),
				zap.Int("size", c.Writer.Size()),
				zap.String("host", c.Request.Host),
				zap.String("path", c.Request.URL.Path),
				zap.String("fullpath", c.FullPath()),
				zap.String("ip", clientIP(c)),
			)

			lastError := c.Errors.Last()
			if lastError != nil {
				fields = append(fields, log.FieldErr(lastError.Err))
				statusCode := c.Writer.Status()
				if statusCode >= 500 {
					theLogger.Error(fmt.Sprint(lastError.Meta), fields...)
				} else if statusCode >= 400 && statusCode < 500 {
					theLogger.Warn(fmt.Sprint(lastError.Meta), fields...)
				} else {
					theLogger.Info("access", fields...)
				}
				return
			}

			if isSlow {
				theLogger.Warn("access slow", fields...)
			}
			if !disableAccessLog {
				theLogger.Info("access", fields...)
			}
		}()
		c.Next()
	}
}

func timeoutMiddleware(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		finish := make(chan struct{}, 1)

		go func() {
			c.Next()
			finish <- struct{}{}
		}()

		select {
		case <-ctx.Done():
			if ctx.Err() == context.DeadlineExceeded {
				c.AbortWithStatusJSON(http.StatusRequestTimeout, gin.H{"error": "request timeout"})
				return
			}
		case <-finish:
			return
		}
	}
}

func metricServerInterceptor() gin.HandlerFunc {
	return func(c *gin.Context) {
		beg := time.Now()
		c.Next()

		metrics.ServerHandleSummary.Observe(float64(time.Since(beg).Milliseconds()), metrics.TypeHTTP, fmt.Sprintf("%s %s", c.Request.Method, c.FullPath()), "")
		metrics.ServerHandleCounter.Inc(metrics.TypeHTTP, fmt.Sprintf("%s %s", c.Request.Method, c.FullPath()), "", strconv.Itoa(c.Writer.Status()))
		return
	}
}

func rateLimitingMiddleware() gin.HandlerFunc {
	limiter := ratelimiter.GetMiddlewareLimiter()
	return func(c *gin.Context) {
		if !ratelimiter.EnableMiddleware() {
			c.Next()
			return
		}
		done, allow := limiter.AllowWithDone()
		if !allow {
			log.LogFromContext(c.Request.Context()).Error("global limiter", log.FieldMod("gin"), log.Any("limiter_stat", limiter.Stat()))
			c.AbortWithError(500, constant.ErrServiceOverloaded)
			return
		}
		c.Next()
		done()
	}
}

func tracingServerInterceptor() gin.HandlerFunc {
	return func(c *gin.Context) {
		span, ctx := tracing.StartSpanFromContext(
			c.Request.Context(),
			c.Request.Method+" "+c.FullPath(),
			tracing.TagComponent("http"),
			tracing.TagSpanKind("server"),
			tracing.HeaderExtractor(c.Request.Header),
			tracing.CustomTag("http.url", c.Request.URL),
			tracing.CustomTag("http.method", c.Request.Method),
			tracing.CustomTag("peer.ipv4", extractPeer(c)),
		)

		// add tracing logger
		logCtx := log.ContextWithLog(ctx, log.NewTracingLog(ctx))
		c.Request = c.Request.WithContext(logCtx)
		defer span.Finish()

		c.Next()
		span.SetTag("http.status_code", c.Writer.Status())
	}
}

func stack(skip int) []byte {
	buf := new(bytes.Buffer) // the returned data
	// As we loop, we open files and read them. These variables record the currently
	// loaded file.
	var lines [][]byte
	var lastFile string
	for i := skip; ; i++ { // Skip the expected number of frames
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}
		// Print this much at least.  If we can't find the source, it won't show.
		fmt.Fprintf(buf, "%s:%d (0x%x)\n", file, line, pc)
		if file != lastFile {
			data, err := ioutil.ReadFile(file)
			if err != nil {
				continue
			}
			lines = bytes.Split(data, []byte{'\n'})
			lastFile = file
		}
		fmt.Fprintf(buf, "\t%s: %s\n", function(pc), source(lines, line))
	}
	return buf.Bytes()
}

func function(pc uintptr) []byte {
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return dunno
	}
	name := []byte(fn.Name())
	// The name includes the path name to the package, which is unnecessary
	// since the file name is already included.  Plus, it has center dots.
	// That is, we see
	//	runtime/debug.*T·ptrmethod
	// and want
	//	*T.ptrmethod
	// Also the package path might contains dot (e.g. code.google.com/...),
	// so first eliminate the path prefix
	if lastSlash := bytes.LastIndex(name, slash); lastSlash >= 0 {
		name = name[lastSlash+1:]
	}
	if period := bytes.Index(name, dot); period >= 0 {
		name = name[period+1:]
	}
	name = bytes.Replace(name, centerDot, dot, -1)
	return name
}

func source(lines [][]byte, n int) []byte {
	n-- // in stack trace, lines are 1-indexed but our array is 0-indexed
	if n < 0 || n >= len(lines) {
		return dunno
	}
	return bytes.TrimSpace(lines[n])
}

func extractPeer(ctx *gin.Context) string {
	pid := ctx.Request.Header.Get("X-Real-Ip") // # nginx client ip
	if len(pid) == 0 {
		pid = "unknown"
	}
	return pid
}

func clientIP(ctx *gin.Context) string {
	pid := ctx.Request.Header.Get("X-Real-Ip") // # nginx client ip
	if len(pid) == 0 {
		pid = ctx.ClientIP()
	}
	if len(pid) == 0 {
		pid = "unknown"
	}
	return pid
}
