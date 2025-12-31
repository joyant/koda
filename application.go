package koda

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"time"

	"github.com/joyant/koda/config"
	"github.com/joyant/koda/config/source"
	"github.com/joyant/koda/config/source/acm"
	"github.com/joyant/koda/config/source/file"
	"github.com/joyant/koda/config/source/mse"
	"github.com/joyant/koda/log"
	"github.com/joyant/koda/metrics"
	"github.com/joyant/koda/ratelimiter"
	"github.com/joyant/koda/sentry"
	"github.com/joyant/koda/server"
	"github.com/joyant/koda/server/xprofile"
	"github.com/joyant/koda/tracing"
	"github.com/joyant/koda/tracing/jaeger"
	"github.com/joyant/koda/util/xcolor"
	"github.com/joyant/koda/util/xdefer"
	"github.com/joyant/koda/util/xgo"
	"github.com/joyant/koda/util/xruntime"
	"github.com/joyant/koda/worker"
	_ "go.uber.org/automaxprocs"
)

const (
	DefaultFileConfig = "config/config.toml"
)

type Application struct {

	// init once
	initOnce    sync.Once
	startupOnce sync.Once

	// Server
	Servers []server.Server
	// Profile Server
	Profile server.Server

	Worker worker.Worker

	//BeforeStop
	BeforeStart []func() error
	//AfterStop
	AfterStart []func() error

	//BeforeStop
	BeforeStop []func() error
	//AfterStop
	AfterStop []func() error

	// Hide Banner
	HideBanner bool
	// Disable Profile
	DisableProfile bool
	// Disable Tracing
	DisableTracing bool
	// Disable Sentry
	DisableSentry bool

	// Other options for implementations of the interface
	// can be stored in a context
	Context context.Context
}

// Startup initializes and starts the application
func (app *Application) Startup() error {
	app.initialize()
	return app.startup()
}

func (app *Application) initialize() {
	app.initOnce.Do(func() {
		//initialize
		app.Servers = make([]server.Server, 0)
		app.Worker = worker.NewNopWorker()
		app.BeforeStart = make([]func() error, 0)
		app.AfterStart = make([]func() error, 0)
		app.BeforeStop = make([]func() error, 0)
		app.AfterStop = make([]func() error, 0)
	})
}

func (app *Application) startup() (err error) {
	app.startupOnce.Do(func() {
		err = xgo.SerialUntilError(
			app.parseFlags,
			app.printBanner,
			app.loadConfig,
			app.initLogger,
			app.initMaxProcs,
			app.initTracing,
			app.initProfile,
			app.initSentry,
			app.initRateLimiter,
		)()
	})
	return
}

func (app *Application) start() error {
	if err := xgo.SerialUntilError(app.BeforeStart...)(); err != nil {
		return err
	}

	for _, s := range app.Servers {
		if err := s.Start(); err != nil {
			return err
		}
	}

	if !app.DisableProfile {
		if err := app.Profile.Start(); err != nil {
			return err
		}
		metrics.Startup()
	}

	if err := xgo.SerialUntilError(app.AfterStart...)(); err != nil {
		return err
	}

	return nil
}

func (app *Application) stop() error {
	if err := xgo.SerialUntilError(app.BeforeStop...)(); err != nil {
		return err
	}

	for _, s := range app.Servers {
		if err := s.Stop(); err != nil {
			return err
		}
	}

	if !app.DisableProfile {
		if err := app.Profile.Stop(); err != nil {
			return err
		}
	}

	if err := xgo.SerialUntilError(app.AfterStop...)(); err != nil {
		return err
	}
	log.Info("application stop function called", log.FieldMod("app"))

	app.clean()

	return nil
}

func (app *Application) Run() error {
	if err := app.start(); err != nil {
		return err
	}

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, xruntime.ShutdownSignals()...)

	// wait for shutdown signals
	sig := <-ch

	log.Info(fmt.Sprintf("application shut down by signal : %s", sig.String()), log.FieldMod("app"))
	return app.stop()
}

func (app *Application) WithServer(s server.Server) {
	if s == nil {
		return
	}
	app.Servers = append(app.Servers, s)
}

func (app *Application) WithBeforeStart(f ...func() error) {
	app.BeforeStart = append(app.BeforeStart, f...)
}

func (app *Application) WithAfterStart(f ...func() error) {
	app.AfterStart = append(app.AfterStart, f...)
}

func (app *Application) WithBeforeStop(f ...func() error) {
	app.BeforeStop = append(app.BeforeStop, f...)
}

func (app *Application) WithAfterStop(f ...func() error) {
	app.AfterStop = append(app.AfterStop, f...)
}

func (app *Application) parseFlags() error {
	return nil
}

func (app *Application) printBanner() error {
	if app.HideBanner {
		return nil
	}

	const banner = `
██   ██  ██████  ██████   █████  
██  ██  ██    ██ ██   ██ ██   ██ 
█████   ██    ██ ██   ██ ███████ 
██  ██  ██    ██ ██   ██ ██   ██ 
██   ██  ██████  ██████  ██   ██ 
Welcome to koda, starting application ...
`
	fmt.Println(xcolor.Blue(banner))
	return nil
}

func (app *Application) loadConfig() error {
	s := make([]source.Source, 0)
	if xruntime.IsDebug() {
		configPath := DefaultFileConfig
		s = append(s, file.NewSource(file.WithPath(configPath)))
	} else if xruntime.IsConfigFile() {
		configPath := xruntime.ConfigFile(DefaultFileConfig)
		s = append(s, file.NewSource(file.WithPath(configPath)))
	} else if xruntime.IsMse() {
		// mse config center
		clientOpts, err := loadMseOptsFromEnv()
		if err != nil {
			return err
		}
		client, err := mse.GetMseClient(clientOpts)
		if err != nil {
			return err
		}
		s = append(s, mse.NewSource(mse.WithClient(client), source.WithFormat("yaml")))
	} else {
		// acm config center
		clientOpts, err := loadAcmOptsFromEnv()
		if err != nil {
			return err
		}
		client, err := acm.GetAcmClient(clientOpts)
		if err != nil {
			return err
		}
		s = append(s, acm.NewSource(
			acm.WithClient(client),
			source.WithFormat("yaml"),
		))
	}

	err := config.Load(s...)
	if err != nil {
		return err
	}

	// Register close function
	xdefer.Register(config.Close)

	return nil
}

func (app *Application) initLogger() error {
	log.DefaultLogger = log.FromConfig("log").Build()
	xdefer.Register(func() error {
		log.DefaultLogger.Flush()
		log.KodaLogger.Flush()
		return nil
	})
	return nil
}

func (app *Application) initMaxProcs() error {
	nuCPU := config.DeepGet("app.maxProcs").Int(0)
	if nuCPU > 0 {
		runtime.GOMAXPROCS(nuCPU)
		log.Info("set max procs", log.FieldMod("proc"), log.Int64("procs", int64(nuCPU)))
	}
	log.Info("auto max procs by uber-automaxprocs", log.FieldMod("procs"))
	return nil
}

func (app *Application) initProfile() error {
	if app.DisableProfile {
		log.Info("profile disabled", log.FieldMod("app"))
		return nil
	}

	app.Profile = xprofile.FromConfig("profile").Build()
	return nil
}

func (app *Application) initTracing() error {
	// init tracing component jaeger
	if app.DisableTracing {
		log.Info("tracing disabled", log.FieldMod("app"))
		return nil
	}
	var config = jaeger.FromConfig("tracing")
	tracing.SetGlobalTracer(config.Build())
	return nil
}

func (app *Application) initSentry() error {
	if app.DisableSentry {
		log.Info("sentry disabled", log.FieldMod("app"))
		return nil
	}

	sentry.FromConfig("sentry").Build()
	xdefer.Register(sentry.Flush)

	return nil
}

func (app *Application) initRateLimiter() error {
	confs, _ := ratelimiter.LoadFromConfig()
	if len(confs) == 0 {
		return nil
	}

	err := ratelimiter.BuildFromConfig()
	if err != nil {
		return err
	}
	log.Info("init ratelimiter", log.FieldMod("app"))

	go func() {
		for {
			time.Sleep(time.Minute * 2)
			ratelimiter.BuildFromConfig()
		}
	}()

	return nil
}

func (app *Application) clean() {
	// Execute defer clean
	xdefer.Clean()
}
