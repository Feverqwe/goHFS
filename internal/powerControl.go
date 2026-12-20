package internal

import (
	"log"
	"sync"
	"time"
)

type PowerControl struct {
	mu           sync.Mutex
	requests     int
	acquire      func() (func() error, error)
	release      func() error
	idleDelay    time.Duration
	releaseTimer *time.Timer
	closed       bool
}

func (s *PowerControl) Inc() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return
	}
	s.requests++
	if s.requests != 1 {
		return
	}
	if s.releaseTimer != nil {
		s.releaseTimer.Stop()
		s.releaseTimer = nil
	}
	if s.release == nil {
		release, err := s.acquire()
		if err != nil {
			log.Printf("Prevent idle sleep: %v", err)
			return
		}
		s.release = release
	}
}

func (s *PowerControl) Dec() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return
	}
	s.requests--
	if s.requests != 0 || s.release == nil {
		return
	}
	if s.idleDelay == 0 {
		s.releaseAssertion()
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(s.idleDelay, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.releaseTimer == timer {
			s.releaseTimer = nil
			s.releaseAssertion()
		}
	})
	s.releaseTimer = timer
}

func (s *PowerControl) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	if s.releaseTimer != nil {
		s.releaseTimer.Stop()
		s.releaseTimer = nil
	}
	if s.release != nil {
		s.releaseAssertion()
	}
}

// releaseAssertion is called with mu held.
func (s *PowerControl) releaseAssertion() {
	if err := s.release(); err != nil {
		log.Printf("Release idle sleep prevention: %v", err)
	}
	s.release = nil
}
