package config

import (
	"github.com/joyant/koda/config/reader"
)

// CustomConfig
// @Description: custom config
// Custom configuration passed by business party, update mechanism is not supported
type CustomConfig struct {
	vals reader.Values
}

func NewCustomConfig(vals reader.Values) *CustomConfig {
	return &CustomConfig{vals: vals}
}

// Get
//
//	@Description: get value
//	@receiver c
//	@param path
//	@return reader.Value
func (c *CustomConfig) Get(path ...string) reader.Value {
	if c.vals != nil {
		return c.vals.Get(path...)
	}
	// no value
	return newValue()
}
