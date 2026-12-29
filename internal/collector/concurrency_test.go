package collector

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	netatmo "github.com/exzz/netatmo-api-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

func TestConcurrentScrapesSingleRefresh(t *testing.T) {
	now := time.Unix(100000, 0)
	var calls atomic.Int32

	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once

	unblock := func() {
		releaseOnce.Do(func() { close(release) })
	}
	defer unblock()

	c := New(
		logrus.New(),
		func() (*netatmo.DeviceCollection, error) {
			n := calls.Add(1)

			if n == 1 {
				entered <- struct{}{}
			}

			<-release

			data := &netatmo.DeviceCollection{}
			data.Body.Devices = []*netatmo.Device{
				multiStationFixture(
					"station-1", "Home", "House",
					now.Unix()-60, true, 0, 7,
				),
			}

			return data, nil
		},
		time.Hour,
		time.Hour,
	)

	c.clock = func() time.Time { return now }

	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(c)

	if _, err := registry.Gather(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("API refresh did not start")
	}

	var wg sync.WaitGroup

	for i := 0; i < 32; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if _, err := registry.Gather(); err != nil {
				t.Errorf("Concurrent scrape: %v", err)
			}
		}()
	}

	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Scrapes blocked by API network request")
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("Expected one API request, got %d", got)
	}

	unblock()

	deadline := time.Now().Add(5 * time.Second)

	for {
		c.refreshLock.Lock()
		running := c.refreshInProgress
		c.refreshLock.Unlock()

		if !running {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("Refresh did not complete")
		}

		time.Sleep(time.Millisecond)
	}

	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}

	presence := 0
	up := false

	for _, family := range families {
		switch family.GetName() {
		case "netatmo_up":
			up = len(family.Metric) == 1 &&
				family.Metric[0].GetGauge().GetValue() == 1

		case "netatmo_sensor_present":
			for _, metric := range family.Metric {
				if metric.GetGauge().GetValue() != 1 {
					t.Fatal("Unexpected sensor presence")
				}
				presence++
			}
		}
	}

	if !up || presence != 7 {
		t.Fatalf("Expected healthy cache and seven sensors, up=%v sensors=%d",
			up, presence)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("Unexpected additional API requests: %d", got)
	}

	t.Log("32 concurrent scrapes, one API request, seven sensors")
}
