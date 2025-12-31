package encoder

import (
	"encoding/json"
)

type jsonEncoder struct{}

func (j jsonEncoder) Encode(v any) ([]byte, error) {
	return json.Marshal(v)
}

func (j jsonEncoder) Decode(d []byte, v any) error {
	return json.Unmarshal(d, v)
}

func (j jsonEncoder) String() string {
	return "json"
}

func NewJsonEncoder() Encoder {
	return jsonEncoder{}
}
