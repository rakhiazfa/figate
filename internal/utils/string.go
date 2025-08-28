package utils

import (
	"encoding/json"
	"strconv"
)

func ToString(v interface{}) string {
	switch value := v.(type) {
	case string:
		return value
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(value)
	default:
		bytes, _ := json.Marshal(value)
		return string(bytes)
	}
}
