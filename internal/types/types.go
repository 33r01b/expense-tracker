package types

import (
	"bytes"
	"encoding/json"
)

type OptionalNullable[T any] struct {
	Set   bool
	Value *T
}

func (o *OptionalNullable[T]) UnmarshalJSON(data []byte) error {
	o.Set = true

	if bytes.Equal(data, []byte("null")) {
		o.Value = nil
		return nil
	}

	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	o.Value = &v
	return nil
}
