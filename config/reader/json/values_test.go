package json

import (
	"testing"

	simple "github.com/bitly/go-simplejson"
	"github.com/stretchr/testify/assert"
)

func TestMerge(t *testing.T) {
	// Test data
	jData := []byte(`{
		"stringMap": {"key1": "value1", "key2": "value2"},
		"int": 1,
		"float64": 1.1,
		"bool": true,
		"string": "original",
		"stringSlice": ["original1", "original2"],
		"nestedStringMap": {"key1": {"nestedKey1": "nestedValue1"}},
		"emptyString": "test2",
		"emptyMap": {"key1": 1}
	}`)
	nData := []byte(`{
		"stringMap": {"key2": "new_value2", "key3": "value3"},
		"int": 2,
		"float64": 2.2,
		"bool": false,
		"string": "new",
		"stringSlice": ["new1", "new2"],
		"nestedStringMap": {"key1": {"nestedKey2": "nestedValue2"}, "key2": {"nestedKey3": "nestedValue3"}},
		"emptyString": "",
		"emptyArray": [],
		"emptyMap": {}
	}`)

	// Initialize j and n
	j := &jsonValue{simple.New()}
	err := j.UnmarshalJSON(jData)
	assert.NoError(t, err)

	n := &jsonValue{simple.New()}
	err = n.UnmarshalJSON(nData)
	assert.NoError(t, err)

	// Test Merge method
	err = j.Merge(n)
	assert.NoError(t, err)

	// Check if the merge result is correct
	assert.Equal(t, map[string]any{
		"key1": "value1",
		"key2": "new_value2",
		"key3": "value3",
	}, j.GetPath("stringMap").Interface())

	v, _ := j.GetPath("int").Int()
	assert.Equal(t, 2, v)
	fv, _ := j.GetPath("float64").Float64()
	assert.Equal(t, 2.2, fv)
	bv, _ := j.GetPath("bool").Bool()
	assert.Equal(t, false, bv)
	sv, _ := j.GetPath("string").String()
	assert.Equal(t, "new", sv)
	nv, _ := j.GetPath("stringSlice").Array()
	assert.Equal(t, []any{"original1", "original2", "new1", "new2"}, nv)
	esv, _ := j.GetPath("emptyString").String()
	assert.Equal(t, "", esv)
	emv, _ := j.GetPath("emptyMap").Map()
	assert.Equal(t, map[string]any{}, emv)
	eav, _ := j.GetPath("emptyArray").Array()
	assert.Equal(t, []any{}, eav)
	// For nested map types, we have to use a custom assertion as nested map types are returned as map[string]interface{} from Map()
	mv, _ := j.GetPath("nestedStringMap").Map()
	assert.Equal(t, map[string]any{
		"key1": map[string]any{"nestedKey1": "nestedValue1", "nestedKey2": "nestedValue2"},
		"key2": map[string]any{"nestedKey3": "nestedValue3"},
	}, mv)

}
