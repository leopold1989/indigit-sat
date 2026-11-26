package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func unmarshalScheme(raw []byte) (Scheme, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var s Scheme
	if err := dec.Decode(&s); err != nil {
		return Scheme{}, err
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return Scheme{}, fmt.Errorf("多余内容")
	}
	return s, nil
}
