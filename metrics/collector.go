package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	DefaultCollector *appMetricsCollector
)

type MetricValueVec struct {
	Value  float64
	Labels []string
}
type ValueFuncVec func() ([]MetricValueVec, error)

type appMetricsCollector struct {
	zone    string
	descMap map[string]*prometheus.Desc
	metrics []*customMetrics
}

type customMetrics struct {
	name   string
	help   string
	labels []string
	vtype  prometheus.ValueType
	fn     ValueFuncVec
}

func NewAppMetricsCollector() *appMetricsCollector {
	c := &appMetricsCollector{
		descMap: make(map[string]*prometheus.Desc),
		metrics: make([]*customMetrics, 0),
	}
	prometheus.MustRegister(c)
	return c
}

func (c *appMetricsCollector) AddMetric(name string, vtype prometheus.ValueType, fn ValueFuncVec, labels ...string) {
	desc := prometheus.NewDesc(
		name,
		name,
		labels,
		prometheus.Labels{},
	)
	c.descMap[name] = desc

	metric := &customMetrics{
		name:   name,
		help:   name,
		labels: labels,
		vtype:  vtype,
		fn:     fn,
	}
	c.metrics = append(c.metrics, metric)
}

func (c *appMetricsCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, desc := range c.descMap {
		ch <- desc
	}
}

func (c *appMetricsCollector) Collect(ch chan<- prometheus.Metric) {
	for _, metric := range c.metrics {
		desc := c.descMap[metric.name]
		values, err := metric.fn()
		if err != nil {
			continue
		}

		for _, v := range values {
			ch <- prometheus.MustNewConstMetric(
				desc,
				metric.vtype,
				v.Value,
				v.Labels...,
			)
		}
	}
}

func AddMetric(name string, vtype prometheus.ValueType, fn ValueFuncVec, labels ...string) {
	if DefaultCollector == nil {
		DefaultCollector = NewAppMetricsCollector()
	}
	DefaultCollector.AddMetric(name, vtype, fn, labels...)
}
