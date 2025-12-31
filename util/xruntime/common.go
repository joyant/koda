package xruntime

import (
	"os"
)

const (
	ENV string = "ENV"

	ENV_LOCAL string = "local"
	ENV_DEV   string = "dev"
	ENV_PROD  string = "prod"

	DEBUG_ENV string = "DEBUG_ENV"

	DEBUG_LOCAL string = "local"
	DEBUG_K8S   string = "k8s"

	CONFIG_TYPE      string = "CONFIG_TYPE"
	CONFIG_TYPE_FILE string = "file"

	CONFIG_FILE string = "CONFIG_FILE"

	MSE_SERVER_ADDR string = "MSE_SERVER_ADDR"
)

func GetEnv() string {
	return os.Getenv(ENV)
}

func IsLocalEnv() bool {
	return GetEnv() == ENV_LOCAL
}

func IsDevEnv() bool {
	return GetEnv() == ENV_DEV
}

func IsProdEnv() bool {
	return GetEnv() == ENV_PROD
}

func GetDebugEnv() string {
	return os.Getenv(DEBUG_ENV)
}

func IsDebug() bool {
	return GetDebugEnv() == DEBUG_LOCAL
}

func IsConfigFile() bool {
	return os.Getenv(CONFIG_TYPE) == CONFIG_TYPE_FILE
}

func IsMse() bool {
	return len(os.Getenv(MSE_SERVER_ADDR)) > 0
}

func ConfigFile(def string) string {
	cfg := os.Getenv(CONFIG_FILE)
	if len(cfg) == 0 {
		return def
	}
	return cfg
}
