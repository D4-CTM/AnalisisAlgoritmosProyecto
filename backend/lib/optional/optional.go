package optional

import "encoding/json"

type Optional[T any] struct {
	value T
	ok    bool
}

func Of[T any](v T) Optional[T] {
	return Optional[T]{value: v, ok: true}
}

func Empty[T any]() Optional[T] {
	return Optional[T]{}
}

func (o Optional[T]) HasData() bool { 
	return o.ok 
}

func (o Optional[T]) Get() (T, bool) { 
	return o.value, o.ok 
}

// OrElse returns the contained value if one is present,
// otherwise it returns def.
func (o Optional[T]) OrElse(def T) T {
	if o.ok {
		return o.value
	}
	return def
}

func (o *Optional[T]) Set(v T) { 
	o.value, o.ok = v, true 
}

func (o *Optional[T]) Clear()  { 
	var zero T
	o.value, o.ok = zero, false 
}

// Deserializer implementations of the `json` interface
func (o *Optional[T]) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		o.Clear()
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Set(v)
	return nil
}

// Serializer implementations of the `json` interface
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.ok {
		return []byte("null"), nil
	}
	return json.Marshal(o.value)
}
