package codec

import (
	"encoding/json"
	"io"
)

func Decode(r io.Reader, v any) error { return json.NewDecoder(r).Decode(v) }
func Encode(v any) ([]byte, error)    { return json.Marshal(v) }
func MustEncode(v any) []byte {
	b, err := Encode(v)
	if err != nil {
		panic(err)
	}
	return b
}
func IsObject(data []byte) bool { var v map[string]any; return json.Unmarshal(data, &v) == nil }
