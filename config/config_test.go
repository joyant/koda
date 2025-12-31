package config

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type ConfigTestSuite struct {
	suite.Suite
}

func setupConfig(needCustom bool) error {
	// Setup DefaultConfig
	_, filename, _, _ := runtime.Caller(0) // Fetch the full path of this test file
	rootDir := filepath.Dir(filename)
	defaultTestPath := rootDir + "/../test/test_config.json"
	cusutomTestPath := rootDir + "/../test/test_custom_config.json"
	err := LoadFile(defaultTestPath)
	if err != nil {
		return err
	}

	if needCustom {
		fh, err := os.Open(cusutomTestPath)
		if err != nil {
			return err
		}
		defer fh.Close()
		b, err := ioutil.ReadAll(fh)
		if err != nil {
			return err
		}
		err = RegisterCustomConf(b)
		if err != nil {
			return err
		}
	}
	return nil
}

func clearConfig() {
	Close()
	CustomConfigVal = nil
	DefaultConfig, _ = NewConfig()
}

// SetupSuite executes before the test suite starts
func (suite *ConfigTestSuite) SetupSuite() {
	err := setupConfig(true)
	require.NoError(suite.T(), err, "setup config error")
}

// TearDownSuite executes after the test suite ends
func (suite *ConfigTestSuite) TearDownSuite() {
	clearConfig()
}

// TestConfigTestSuite runs the test suite
func TestConfigTestSuite(t *testing.T) {
	suite.Run(t, new(ConfigTestSuite))
}

func (suite *ConfigTestSuite) TestDeepGet() {
	val := DeepGet("key1")
	assert.Equal(suite.T(), "value1", val.String(""))

	val = DeepGet("key2")
	assert.Equal(suite.T(), "new_value2", val.String(""))

	val = DeepGet("nested")
	assert.Equal(suite.T(),
		map[string]string{
			"key3": "new_value3", "key4": "0", "key5": "false", "key6": "not_null",
			"nested2": "map[key7:new_value7 key8:new_value8]",
		},
		val.StringMap(map[string]string{}))

	val = DeepGet("nested.key3")
	assert.Equal(suite.T(), "new_value3", val.String(""))

	val = DeepGet("nested.key4")
	assert.Equal(suite.T(), 0, val.Int(0))

	val = DeepGet("nested.key5")
	assert.Equal(suite.T(), false, val.Bool(true))

	val = DeepGet("nested.key6")
	assert.Equal(suite.T(), "not_null", val.String(""))

	val = DeepGet("nested.nested2.key7")
	assert.Equal(suite.T(), "new_value7", val.String(""))

	val = DeepGet("nested.nested2.key8")
	assert.Equal(suite.T(), "new_value8", val.String(""))

	val = DeepGet("new_key")
	assert.Equal(suite.T(), "new_value", val.String(""))

	val = DeepGet("array")
	assert.Equal(suite.T(), []string{"1", "2", "3", "4"}, val.StringSlice([]string{}))

	val = DeepGet("booth_none")
	assert.Equal(suite.T(), "none", val.String("none"))

	val = DeepGet("arrayMap")
	valBytes := val.Bytes()
	assert.Equal(suite.T(), "[{\"mk1\":5,\"mk2\":6},{\"mk1\":1,\"mk2\":2},{\"mk1\":3,\"mk2\":4}]", string(valBytes))
}

func (suite *ConfigTestSuite) TestGet() {
	val := Get("new_key")
	assert.Equal(suite.T(), "new_value", val.String(""))

	val = Get("array")
	assert.Equal(suite.T(), []string{"1", "2", "3", "4"}, val.StringSlice([]string{}))

	val = Get("booth_none")
	assert.Equal(suite.T(), "none", val.String("none"))

	val = Get("nested", "nested2", "key8")
	assert.Equal(suite.T(), "new_value8", val.String(""))

}
func (suite *ConfigTestSuite) TestBytesWithCustomConfig() {
	val := Bytes()
	assert.Equal(suite.T(),
		"{\"array\":[\"1\",\"2\"],\"arrayMap\":[{\"mk1\":5,\"mk2\":6}],\"key1\":\"value1\",\"key2\":\"value2\",\"nested\":{\"key3\":\"value3\",\"key4\":10,\"key5\":true,\"key6\":null,\"nested2\":{\"key7\":\"value7\"}}}",
		string(val))
	val = BytesWithCustomConfig()
	assert.Equal(suite.T(),
		"{\"array\":[\"1\",\"2\",\"3\",\"4\"],\"arrayMap\":[{\"mk1\":5,\"mk2\":6},{\"mk1\":1,\"mk2\":2},{\"mk1\":3,\"mk2\":4}],\"key1\":\"value1\",\"key2\":\"new_value2\",\"nested\":{\"key3\":\"new_value3\",\"key4\":0,\"key5\":false,\"key6\":\"not_null\",\"nested2\":{\"key7\":\"new_value7\",\"key8\":\"new_value8\"}},\"new_key\":\"new_value\"}",
		string(val))
}

// BenchmarkDeepGetWithCustom benchmarks DeepGet with custom config
func BenchmarkDeepGetWithCustom(b *testing.B) {
	setupConfig(true)

	keys := []string{"key1", "nested.key3", "nested.nested2.key7"}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		for _, key := range keys {
			DeepGet(key)
		}
	}
	b.StopTimer()
	clearConfig()
}

// BenchmarkDeepGet benchmarks DeepGet
func BenchmarkDeepGet(b *testing.B) {
	setupConfig(false)
	keys := []string{"key1", "nested.key3", "nested.nested2.key7"}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		for _, key := range keys {
			DeepGet(key)
		}
	}
	b.StopTimer()
	clearConfig()
}
