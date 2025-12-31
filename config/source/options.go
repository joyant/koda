package source

import (
	"context"
)

type Options struct {
	// Source Format
	Format string

	// for alternative data
	Context context.Context
}

type Option func(o *Options)

func NewOptions(opts ...Option) Options {
	options := Options{
		Context: context.Background(),
	}

	for _, o := range opts {
		o(&options)
	}

	return options
}

// WithEncoder sets the source encoder
func WithFormat(f string) Option {
	return func(o *Options) {
		o.Format = f
	}
}
