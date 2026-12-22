package singleton

import "sync"

// Instance is the single shared value.
type Instance struct {
	Name string
}

var (
	instance *Instance
	once     sync.Once
)

// Get returns the process-wide instance, creating it on first call.
func Get() *Instance {
	once.Do(func() {
		instance = &Instance{Name: "john"}
	})
	return instance
}
