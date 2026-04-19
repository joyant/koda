// Package config provides dynamic configuration loading, access, and watching.
package config

import (
	"context"
	"fmt"
	"strings"

	"github.com/joyant/koda/config/reader/json"

	"github.com/joyant/koda/config/loader"
	"github.com/joyant/koda/config/reader"
	"github.com/joyant/koda/config/source"
	"github.com/joyant/koda/config/source/file"
)

// Config is an interface abstraction for dynamic configuration
type Config interface {
	// provide the reader.Values interface
	reader.Values
	// Init the config
	Init(opts ...Option) error
	// Options in the config
	Options() Options
	// Stop the config loader/watcher
	Close() error
	// Load config sources
	Load(source ...source.Source) error
	// Force a source changeset sync
	Sync() error
	// Watch a value for changes
	Watch(path ...string) (Watcher, error)
}

// Watcher is the config watcher
type Watcher interface {
	Next() (reader.Value, error)
	Stop() error
}

type Options struct {
	Loader loader.Loader
	Reader reader.Reader
	Source []source.Source

	// for alternative data
	Context context.Context
}

type Option func(o *Options)

var (
	// Default Config Manager
	DefaultConfig, _ = NewConfig()
	// CustomConfigVal custom config from server, default is nil
	CustomConfigVal *CustomConfig
)

// NewConfig returns new config
func NewConfig(opts ...Option) (Config, error) {
	return newConfig(opts...)
}

// Bytes returns config as raw json
func Bytes() []byte {
	return DefaultConfig.Bytes()
}

// Map returns config as a map
func Map() map[string]any {
	return DefaultConfig.Map()
}

// Scan values to a go type
func Scan(v any) error {
	return DefaultConfig.Scan(v)
}

// Force a source changeset sync
func Sync() error {
	return DefaultConfig.Sync()
}

// Get a value from the config
func Get(path ...string) reader.Value {
	defaultV := DefaultConfig.Get(path...)
	newV, err := mergeCustomConfig(defaultV, path...)
	if err != nil {
		fmt.Printf("merge config error: %v", err)
		return defaultV
	}
	return newV
}

func DeepGet(path string) reader.Value {
	pathArr := strings.Split(path, ".")
	defaultV := DefaultConfig.Get(pathArr...)
	newV, err := mergeCustomConfig(defaultV, pathArr...)
	if err != nil {
		fmt.Printf("merge config error: %v", err)
		return defaultV
	}
	return newV
}

func BytesWithCustomConfig() []byte {
	defaultV := DefaultConfig.Get()
	newV, err := mergeCustomConfig(defaultV, []string{}...)
	if err != nil {
		fmt.Printf("merge config error: %v", err)
		return defaultV.Bytes()
	}
	return newV.Bytes()
}

func mergeCustomConfig(oldV reader.Value, path ...string) (reader.Value, error) {
	if CustomConfigVal == nil {
		return oldV, nil
	}
	val := CustomConfigVal.Get(path...)
	if val.Empty() {
		return oldV, nil
	}
	mergeVal := json.NewValue()
	err := mergeVal.Merge(oldV)
	if err != nil {
		return nil, fmt.Errorf("merge config error: %v", err)
	}
	err = mergeVal.Merge(val)
	if err != nil {
		return nil, fmt.Errorf("merge config error: %v", err)
	}
	return mergeVal, nil
}

// Load config sources
func Load(source ...source.Source) error {
	return DefaultConfig.Load(source...)
}

// Watch a value for changes
func Watch(path ...string) (Watcher, error) {
	return DefaultConfig.Watch(path...)
}

// LoadFile is short hand for creating a file source and loading it
func LoadFile(path string) error {
	return Load(file.NewSource(
		file.WithPath(path),
	))
}

func Close() error {
	return DefaultConfig.Close()
}

// RegisterCustomConf
//
//	@Description: register custom config
//	Register custom configuration by business service, priority is higher than default config
//	@param confString must be valid json string
//	@return error
func RegisterCustomConf(confString []byte) error {
	cs := &source.ChangeSet{
		Data:   confString,
		Format: "json",
		Source: "custom",
	}
	reader := json.NewReader()
	vals, err := reader.Values(cs)
	if err != nil {
		return err
	}
	CustomConfigVal = NewCustomConfig(vals)
	return nil
}
