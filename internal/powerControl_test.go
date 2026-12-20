package internal

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestPowerControlHoldsWhileRequestsOverlap(t *testing.T) {
	acquired, released := 0, 0
	control := PowerControl{acquire: func() (func() error, error) {
		acquired++
		return func() error {
			released++
			return nil
		}, nil
	}}
	defer control.Close()

	const clients = 16
	var entered, requests sync.WaitGroup
	entered.Add(clients)
	start, finish := make(chan struct{}), make(chan struct{})
	for range clients {
		requests.Go(func() {
			<-start
			control.Inc()
			entered.Done()
			<-finish
			control.Dec()
		})
	}
	close(start)
	entered.Wait()
	if acquired != 1 || released != 0 {
		t.Errorf("during concurrent requests: acquired %d, released %d", acquired, released)
	}
	close(finish)
	requests.Wait()
	if released != 1 {
		t.Fatalf("released %d times after the last request", released)
	}
}

func TestPowerControlReusesAssertionDuringIdleGrace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquired, released := 0, 0
		control := PowerControl{
			idleDelay: time.Second,
			acquire: func() (func() error, error) {
				acquired++
				return func() error {
					released++
					return nil
				}, nil
			},
		}
		defer control.Close()
		control.Inc()
		control.Dec()
		time.Sleep(500 * time.Millisecond)
		control.Inc()
		time.Sleep(time.Second)
		synctest.Wait()
		if acquired != 1 || released != 0 {
			t.Fatalf("after activity resumed: acquired %d, released %d", acquired, released)
		}
		control.Dec()
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if released != 1 {
			t.Fatalf("released %d times after the idle grace period", released)
		}
	})
}
