package cache

import (
	"sync"
	"time"

	"github.com/taubyte/tau/core/services/substrate/components"
)

// The Cache struct wraps cache methods for use by node-services.
type Cache struct {
	cacheMap map[string]map[string]components.Serviceable
	locker   sync.RWMutex
	// validated is when each serviceable, by id, was last validated.
	validated sync.Map
}

// revalidateEvery is how long a validated serviceable is served unchecked.
var revalidateEvery = time.Second
