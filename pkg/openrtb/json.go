package openrtb

import (
	"io"

	gojson "github.com/goccy/go-json"
)

// Unmarshal parses JSON data using the high-performance go-json library.
func Unmarshal(data []byte, v any) error {
	return gojson.Unmarshal(data, v)
}

// Marshal serializes v to JSON using the high-performance go-json library.
func Marshal(v any) ([]byte, error) {
	return gojson.Marshal(v)
}

// NewDecoder returns a streaming JSON decoder backed by go-json.
func NewDecoder(r io.Reader) *gojson.Decoder {
	return gojson.NewDecoder(r)
}

// NewEncoder returns a streaming JSON encoder backed by go-json.
func NewEncoder(w io.Writer) *gojson.Encoder {
	return gojson.NewEncoder(w)
}
