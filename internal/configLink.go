package internal

import (
	"os"
	"sync"
	"time"
)

type LinkCache struct {
	expiresAt int64
	isDir     bool
	size      int64
	ctime     int64
}

type Link struct {
	Place    string `json:"place" yaml:"place"`
	Target   string `json:"target" yaml:"target"`
	CacheTTL int64  `json:"cacheTTL" yaml:"cacheTTL"`
	mu       sync.Mutex
	cache    LinkCache
}

func (s *Link) GetCache(f string) LinkCache {
	s.mu.Lock()
	defer s.mu.Unlock()

	cache := s.cache
	if s.CacheTTL > 0 && cache.expiresAt > time.Now().Unix() {
		return cache
	}

	if info, err := os.Stat(f); err == nil {
		cache.isDir = info.IsDir()
		cache.size = info.Size()
		cache.ctime = UnixMilli(info.ModTime())

		if s.CacheTTL > 0 {
			cache.expiresAt = time.Now().Add(time.Duration(s.CacheTTL) * time.Second).Unix()
			s.cache = cache
		}
	}
	return cache
}
