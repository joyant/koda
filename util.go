package koda

import (
	"errors"
	"os"
	"reflect"
	"strings"

	"github.com/joyant/koda/config/source/mse"

	"github.com/joyant/koda/config/source/acm"
)

func loadAcmOptsFromEnv() (*acm.ACMOptions, error) {
	opt := new(acm.ACMOptions)
	if err := loadNacosOptsFromEnv(opt); err != nil {
		return opt, err
	}

	// opt endpoint fixture
	opt.Endpoint = opt.Endpoint + ":8080"
	return opt, nil
}

func loadMseOptsFromEnv() (*mse.MSEOptions, error) {
	opt := new(mse.MSEOptions)
	if err := loadNacosOptsFromEnv(opt); err != nil {
		return opt, err
	}
	return opt, nil
}

func loadNacosOptsFromEnv(opt any) error {
	if reflect.ValueOf(opt).Kind() != reflect.Ptr {
		return errors.New("opt must be ptr")
	}
	rv := reflect.ValueOf(opt).Elem()
	for i := 0; i < rv.NumField(); i++ {
		f := rv.Type().Field(i)
		envOpts := strings.Split(f.Tag.Get("env"), ",")
		envName, tag := envOpts[0], envOpts[1]
		if envVal := os.Getenv(envName); envVal == "" && tag == "required" {
			return errors.New("missing env: " + envName)
		} else {
			field := rv.Field(i)
			if field.CanSet() {
				field.SetString(envVal)
			}
		}
	}
	if rv.FieldByName("LogDir").String() == "" {
		rv.FieldByName("LogDir").SetString("/tmp/nacos/log")
	}
	if rv.FieldByName("CacheDir").String() == "" {
		rv.FieldByName("CacheDir").SetString("/tmp/nacos/cache")
	}

	return nil
}
