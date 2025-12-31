package json

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	simple "github.com/bitly/go-simplejson"
	"github.com/joyant/koda/config/reader"
	"github.com/joyant/koda/config/source"
)

type jsonValues struct {
	ch *source.ChangeSet
	sj *simple.Json
}

type jsonValue struct {
	*simple.Json
}

func newValues(ch *source.ChangeSet) (reader.Values, error) {
	sj := simple.New()
	data, _ := reader.ReplaceEnvVars(ch.Data)
	if err := sj.UnmarshalJSON(data); err != nil {
		sj.SetPath(nil, string(ch.Data))
	}
	return &jsonValues{ch, sj}, nil
}

func (j *jsonValues) Get(path ...string) reader.Value {
	return &jsonValue{j.sj.GetPath(path...)}
}

func (j *jsonValues) Del(path ...string) {
	// delete the tree?
	if len(path) == 0 {
		j.sj = simple.New()
		return
	}

	if len(path) == 1 {
		j.sj.Del(path[0])
		return
	}

	vals := j.sj.GetPath(path[:len(path)-1]...)
	vals.Del(path[len(path)-1])
	j.sj.SetPath(path[:len(path)-1], vals.Interface())
	return
}

func (j *jsonValues) Set(val any, path ...string) {
	j.sj.SetPath(path, val)
}

func (j *jsonValues) Bytes() []byte {
	b, _ := j.sj.MarshalJSON()
	return b
}

func (j *jsonValues) Map() map[string]any {
	m, _ := j.sj.Map()
	return m
}

func (j *jsonValues) Scan(v any) error {
	b, err := j.sj.MarshalJSON()
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (j *jsonValues) String() string {
	return "json"
}

func (j *jsonValue) Bool(def bool) bool {
	b, err := j.Json.Bool()
	if err == nil {
		return b
	}

	str, ok := j.Interface().(string)
	if !ok {
		return def
	}

	b, err = strconv.ParseBool(str)
	if err != nil {
		return def
	}

	return b
}

func (j *jsonValue) Int(def int) int {
	i, err := j.Json.Int()
	if err == nil {
		return i
	}

	str, ok := j.Interface().(string)
	if !ok {
		return def
	}

	i, err = strconv.Atoi(str)
	if err != nil {
		return def
	}

	return i
}

func NewValue() reader.Value {
	sj := simple.New()
	return &jsonValue{sj}
}

func (j *jsonValue) String(def string) string {
	return j.Json.MustString(def)
}

func (j *jsonValue) Float64(def float64) float64 {
	f, err := j.Json.Float64()
	if err == nil {
		return f
	}

	str, ok := j.Interface().(string)
	if !ok {
		return def
	}

	f, err = strconv.ParseFloat(str, 64)
	if err != nil {
		return def
	}

	return f
}

func (j *jsonValue) Duration(def time.Duration) time.Duration {
	v, err := j.Json.String()
	if err != nil {
		return def
	}

	value, err := time.ParseDuration(v)
	if err != nil {
		return def
	}

	return value
}

func (j *jsonValue) StringSlice(def []string) []string {
	v, err := j.Json.String()
	if err == nil {
		sl := strings.Split(v, ",")
		if len(sl) > 1 {
			return sl
		}
	}
	return j.Json.MustStringArray(def)
}

func (j *jsonValue) StringMap(def map[string]string) map[string]string {
	m, err := j.Json.Map()
	if err != nil {
		return def
	}

	res := map[string]string{}

	for k, v := range m {
		res[k] = fmt.Sprintf("%v", v)
	}

	return res
}

func (j *jsonValue) Scan(v any) error {
	b, err := j.Json.MarshalJSON()
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (j *jsonValue) Bytes() []byte {
	b, err := j.Json.Bytes()
	if err != nil {
		// try return marshalled
		b, err = j.Json.MarshalJSON()
		if err != nil {
			return []byte{}
		}
		return b
	}
	return b
}

func (j *jsonValue) Merge(newVal reader.Value) error {
	newJsonValue, ok := newVal.(*jsonValue)
	if !ok {
		return fmt.Errorf("unsupported value type: %T", newVal)
	}

	return j.mergeRecursive(newJsonValue, []string{})
}

// mergeRecursive
//
//	@Description: Support custom configuration merge capability
//	1. Array type: append to old data
//	2. Non-array type: recursively traverse to root key according to path. If key exists, overwrite old value. If not, create new path and value.
//	Note: 1. Custom configuration can only express addition, not deletion. Deletion needs to be expressed by new key in business code.
//	      2. Avoid performance issues, limit path level less than 10, otherwise report error.
//	@receiver j
//	@param newJson
//	@param path
//	@return error
func (j *jsonValue) mergeRecursive(newJson *jsonValue, path []string) error {
	const MaxRecLen = 10
	if len(path) >= MaxRecLen {
		return fmt.Errorf("max recursive limit reached: %d, path:%v", MaxRecLen, path)
	}

	newVal := newJson.GetPath(path...)
	switch t := newVal.Interface().(type) {
	case map[string]any:
		if len(t) == 0 {
			j.SetPath(path, newVal.Interface())
			return nil
		}
		for k := range t {
			newPath := append(path, k)
			if err := j.mergeRecursive(newJson, newPath); err != nil {
				return err
			}
		}
	case []any:
		newValArray := t
		oldVal, ok := j.GetPath(path...).Interface().([]any)
		if !ok {
			j.SetPath(path, newValArray)
			return nil
		}
		// Otherwise append new elements to the old array
		j.SetPath(path, append(oldVal, newValArray...))
	default:
		if newVal.Interface() != nil {
			j.SetPath(path, newVal.Interface())
		}
	}
	return nil
}

func (j *jsonValue) Empty() bool {
	return j.Interface() == nil
}
