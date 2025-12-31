package encoder

import (
	"github.com/ghodss/yaml"
)

type yamlEncoder struct{}

func (y yamlEncoder) Encode(v any) ([]byte, error) {
	return yaml.Marshal(v)
}

func (y yamlEncoder) Decode(d []byte, v any) error {
	return yaml.Unmarshal(d, v)
}

func (y yamlEncoder) String() string {
	return "yaml"
}

func NewYamlEncoder() Encoder {
	return yamlEncoder{}
}
