package config

import "sync"

type Store struct {
	mu      sync.RWMutex
	config  Config
	history map[int]Config
}

func NewStore() *Store {
	initial := Config{
		Version: 1,
		Data:    make(map[string]string),
	}

	h := make(map[int]Config)
	h[initial.Version] = cloneConfig(initial)

	return &Store{
		config:  initial,
		history: h,
	}
}

func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneConfig(s.config)
}

// Update returns updated config + changed keys
func (s *Store) Update(newData map[string]string) (Config, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	changed := diffKeys(s.config.Data, newData)

	s.config.Version++
	s.config.Data = cloneMap(newData)

	// snapshot
	s.history[s.config.Version] = cloneConfig(s.config)

	return cloneConfig(s.config), changed

	//for k, v := range newData {
	//	if old, ok := s.config.Data[k]; !ok || old != v {
	//		changed = append(changed, k)
	//	}
	//}

	// s.config.Version++
	// s.config.Data = newData

	//return s.config, changed
}

func (s *Store) RollbackTo(version int) (Config, []string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	snap, ok := s.history[version]
	if !ok {
		return Config{}, nil, false
	}

	changed := diffKeys(s.config.Data, snap.Data)

	s.config.Version++
	s.config.Data = cloneMap(snap.Data)

	// snapshot rollback as a new version too
	s.history[s.config.Version] = cloneConfig(s.config)

	return cloneConfig(s.config), changed, true
}

func diffKeys(oldData, newData map[string]string) []string {
	changedSet := make(map[string]struct{})

	//keys changed or added
	for k, newV := range newData {
		if oldV, ok := oldData[k]; !ok || oldV != newV {
			changedSet[k] = struct{}{}
		}
	}

	//key removed
	for k := range oldData {
		if _, ok := newData[k]; !ok {
			changedSet[k] = struct{}{}
		}
	}

	out := make([]string, 0, len(changedSet))
	for k := range changedSet {
		out = append(out, k)
	}
	return out
}

func cloneMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneConfig(c Config) Config {
	return Config{
		Version: c.Version,
		Data:    cloneMap(c.Data),
	}
}
