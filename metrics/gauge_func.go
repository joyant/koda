package metrics

import "github.com/prometheus/client_golang/prometheus"

// GaugeVecOpts ...
type GaugeFuncVecOpts struct {
	Namespace string
	Subsystem string
	Name      string
	Help      string
	Labels    []string
	Fn        func() float64
}

type gaugeFuncVec struct {
	prometheus.GaugeFunc
}

// Build ...
func (opts GaugeFuncVecOpts) Build() *gaugeFuncVec {
	gaugeFunc := prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Subsystem: DefaultNamespace,
			Name:      opts.Name,
			Help:      opts.Help,
		},
		opts.Fn)
	prometheus.MustRegister(gaugeFunc)
	return &gaugeFuncVec{
		GaugeFunc: gaugeFunc,
	}
}

// NewGaugeVec ...
func NewGaugeFuncVec(name string, labels []string, fn func() float64) *gaugeFuncVec {
	return GaugeFuncVecOpts{
		Namespace: DefaultNamespace,
		Name:      name,
		Help:      name,
		Labels:    labels,
		Fn:        fn,
	}.Build()
}
