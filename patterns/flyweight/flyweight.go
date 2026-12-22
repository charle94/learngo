package flyweight

import "fmt"

// Flyweight is shared intrinsic state. Extrinsic state is passed in.
type Flyweight interface {
	Operation(extrinsic int) string
}

type shared struct {
	key string
}

func (s shared) Operation(extrinsic int) string {
	return fmt.Sprintf("shared %s %d", s.key, extrinsic)
}

type unshared struct{}

func (unshared) Operation(extrinsic int) string {
	return fmt.Sprintf("unshared %d", extrinsic)
}

// Factory caches shared flyweights by key.
type Factory struct {
	pool map[string]Flyweight
}

func NewFactory() *Factory {
	return &Factory{pool: make(map[string]Flyweight)}
}

func (f *Factory) Get(key string) Flyweight {
	if fw, ok := f.pool[key]; ok {
		return fw
	}
	fw := &shared{key: key}
	f.pool[key] = fw
	return fw
}

func (f *Factory) Count() int { return len(f.pool) }

func NewUnshared() Flyweight { return unshared{} }
