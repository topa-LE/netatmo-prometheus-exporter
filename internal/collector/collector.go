package collector

import (
	"github.com/topa-LE/netatmo-prometheus-exporter/internal/modulelabels"
	"sync"
	"time"

	netatmo "github.com/exzz/netatmo-api-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

var (
	prefix        = "netatmo_"
	netatmoUpDesc = prometheus.NewDesc(prefix+"up",
		"Zero if there was an error during the last refresh try.",
		nil, nil)

	refreshIntervalDesc = prometheus.NewDesc(
		prefix+"refresh_interval_seconds",
		"Contains the configured refresh interval in seconds. This is provided as a convenience for calculations with the cache update time.",
		nil, nil)
	refreshPrefix        = prefix + "last_refresh_"
	refreshTimestampDesc = prometheus.NewDesc(
		refreshPrefix+"time",
		"Contains the time of the last refresh try, successful or not.",
		nil, nil)
	refreshDurationDesc = prometheus.NewDesc(
		refreshPrefix+"duration_seconds",
		"Contains the time it took for the last refresh to complete, even if it was unsuccessful.",
		nil, nil)

	cacheTimestampDesc = prometheus.NewDesc(
		prefix+"cache_updated_time",
		"Contains the time of the cached data.",
		nil, nil)

	varLabels = []string{
		"module",
		"station",
		"home",
	}

	sensorPrefix = prefix + "sensor_"

	staleDesc = prometheus.NewDesc(
		sensorPrefix+"stale",
		"One if the sensor measurement timestamp is missing, invalid or stale.",
		varLabels,
		nil)

	updatedDesc = prometheus.NewDesc(
		sensorPrefix+"updated",
		"Timestamp of last update",
		varLabels,
		nil)

	tempDesc = prometheus.NewDesc(
		sensorPrefix+"temperature_celsius",
		"Temperature measurement in celsius",
		varLabels,
		nil)

	humidityDesc = prometheus.NewDesc(
		sensorPrefix+"humidity_percent",
		"Relative humidity measurement in percent",
		varLabels,
		nil)

	cotwoDesc = prometheus.NewDesc(
		sensorPrefix+"co2_ppm",
		"Carbondioxide measurement in parts per million",
		varLabels,
		nil)

	noiseDesc = prometheus.NewDesc(
		sensorPrefix+"noise_db",
		"Noise measurement in decibels",
		varLabels,
		nil)

	pressureDesc = prometheus.NewDesc(
		sensorPrefix+"pressure_mb",
		"Atmospheric pressure measurement in millibar",
		varLabels,
		nil)

	windStrengthDesc = prometheus.NewDesc(
		sensorPrefix+"wind_strength_kph",
		"Wind strength in kilometers per hour",
		varLabels,
		nil)

	windDirectionDesc = prometheus.NewDesc(
		sensorPrefix+"wind_direction_degrees",
		"Wind direction in degrees",
		varLabels,
		nil)

	rainDesc = prometheus.NewDesc(
		sensorPrefix+"rain_amount_mm",
		"Rain amount in millimeters",
		varLabels,
		nil)

	gustStrengthDesc = prometheus.NewDesc(
		sensorPrefix+"wind_gust_strength_kph",
		"Highest wind gust speed in kilometers per hour",
		varLabels,
		nil)
	gustDirectionDesc = prometheus.NewDesc(
		sensorPrefix+"wind_gust_direction_degrees",
		"Direction of the highest wind gust in degrees",
		varLabels,
		nil)
	rain1HourDesc = prometheus.NewDesc(
		sensorPrefix+"rain_amount_last_hour_mm",
		"Rain amount during the last hour in millimeters",
		varLabels,
		nil)
	rain1DayDesc = prometheus.NewDesc(
		sensorPrefix+"rain_amount_today_mm",
		"Rain amount during the current day in millimeters",
		varLabels,
		nil)

	batteryDesc = prometheus.NewDesc(
		sensorPrefix+"battery_percent",
		"Battery remaining life (10: low)",
		varLabels,
		nil)
	wifiDesc = prometheus.NewDesc(
		sensorPrefix+"wifi_signal_strength",
		"Wifi signal strength (86: bad, 71: avg, 56: good)",
		varLabels,
		nil)
	rfDesc = prometheus.NewDesc(
		sensorPrefix+"rf_signal_strength",
		"RF signal strength (90: lowest, 60: highest)",
		varLabels,
		nil)
)

// ReadFunction defines the interface for reading from the Netatmo API.
type ReadFunction func() (*netatmo.DeviceCollection, error)

// NetatmoCollector is a Prometheus collector for Netatmo sensor values.
type NetatmoCollector struct {
	ModuleLabels      *modulelabels.Mapper
	Log               logrus.FieldLogger
	RefreshInterval   time.Duration
	StaleThreshold    time.Duration
	ReadFunction      ReadFunction
	clock             func() time.Time
	refreshLock       sync.Mutex
	refreshInProgress bool

	lastRefresh         time.Time
	lastRefreshError    error
	lastRefreshDuration time.Duration
	cacheLock           sync.RWMutex
	cacheTimestamp      time.Time
	cachedData          *netatmo.DeviceCollection
	sensorInventory     map[sensorIdentity]sensorPresence
}

func New(log *logrus.Logger, readFunction ReadFunction, refreshInterval, staleDuration time.Duration) *NetatmoCollector {
	return &NetatmoCollector{
		Log:             log,
		RefreshInterval: refreshInterval,
		StaleThreshold:  staleDuration,
		ReadFunction:    readFunction,
		clock:           time.Now,
	}
}

// Describe implements prometheus.Collector
func (c *NetatmoCollector) Describe(dChan chan<- *prometheus.Desc) {
	dChan <- netatmoUpDesc
	dChan <- refreshIntervalDesc
	dChan <- refreshTimestampDesc
	dChan <- refreshDurationDesc
	dChan <- cacheTimestampDesc
	dChan <- updatedDesc
	dChan <- staleDesc
	dChan <- presentDesc
	dChan <- tempDesc
	dChan <- humidityDesc
	dChan <- cotwoDesc
	dChan <- noiseDesc
	dChan <- pressureDesc
	dChan <- windStrengthDesc
	dChan <- windDirectionDesc
	dChan <- rainDesc
	dChan <- gustStrengthDesc
	dChan <- gustDirectionDesc
	dChan <- rain1HourDesc
	dChan <- rain1DayDesc
	dChan <- batteryDesc
	dChan <- wifiDesc
	dChan <- rfDesc
}

// Collect implements prometheus.Collector
func (c *NetatmoCollector) Collect(mChan chan<- prometheus.Metric) {
	now := c.clock()

	c.refreshLock.Lock()
	if !c.refreshInProgress &&
		(c.lastRefresh.IsZero() ||
			now.Sub(c.lastRefresh) >= c.RefreshInterval) {
		c.refreshInProgress = true
		go c.refreshReserved(now)
	}

	lastRefresh := c.lastRefresh
	lastRefreshError := c.lastRefreshError
	lastRefreshDuration := c.lastRefreshDuration

	c.cacheLock.RLock()
	c.refreshLock.Unlock()

	upValue := 1.0
	if lastRefresh.IsZero() || lastRefreshError != nil {
		upValue = 0
	}

	c.sendMetric(mChan, netatmoUpDesc, prometheus.GaugeValue, upValue)
	c.sendMetric(mChan, refreshIntervalDesc, prometheus.GaugeValue, c.RefreshInterval.Seconds())
	c.sendMetric(mChan, refreshTimestampDesc, prometheus.GaugeValue, convertTime(lastRefresh))
	c.sendMetric(mChan, refreshDurationDesc, prometheus.GaugeValue, lastRefreshDuration.Seconds())

	defer c.cacheLock.RUnlock()

	c.collectPresence(mChan, now)

	c.sendMetric(mChan, cacheTimestampDesc, prometheus.GaugeValue, convertTime(c.cacheTimestamp))
	if c.cachedData != nil {
		for _, dev := range c.cachedData.Devices() {
			homeName := dev.HomeName
			stationName := dev.StationName //nolint: staticcheck
			c.collectData(mChan, dev, stationName, homeName)

			for _, module := range dev.LinkedModules {
				c.collectData(mChan, module, stationName, homeName)
			}
		}
	}
}

// RefreshData causes the collector to try to refresh the cached data.
func (c *NetatmoCollector) RefreshData(now time.Time) {
	c.refreshLock.Lock()
	if c.refreshInProgress {
		c.refreshLock.Unlock()
		return
	}
	c.refreshInProgress = true
	c.refreshLock.Unlock()

	c.refreshReserved(now)
}

// refreshReserved performs one API request after the caller
// reserves the refresh slot. Network I/O never holds either lock.
func (c *NetatmoCollector) refreshReserved(now time.Time) {
	start := c.clock()

	devices, err := c.ReadFunction()
	if err == nil {
		err = c.validateModuleLabels(devices)
	}

	duration := c.clock().Sub(start)

	// Lock order is always refreshLock followed by cacheLock.
	c.refreshLock.Lock()
	defer c.refreshLock.Unlock()

	c.cacheLock.Lock()
	defer c.cacheLock.Unlock()

	c.lastRefresh = now
	c.lastRefreshError = err
	c.lastRefreshDuration = duration
	c.refreshInProgress = false

	if err != nil {
		c.Log.Errorf("Error during refresh: %s", err)
		return
	}

	c.cacheTimestamp = now
	c.cachedData = devices
	c.updatePresence(devices, now)
}

func (c *NetatmoCollector) collectData(ch chan<- prometheus.Metric, device *netatmo.Device, stationName, homeName string) {
	moduleName, err := c.resolveModuleLabel(device)
	if err != nil {
		c.Log.Errorf("Invalid module label: %s", err)
		return
	}

	if device.BatteryPercent != nil {
		c.sendMetric(ch, batteryDesc, prometheus.GaugeValue, float64(*device.BatteryPercent), moduleName, stationName, homeName)
	}
	if device.WifiStatus != nil {
		c.sendMetric(ch, wifiDesc, prometheus.GaugeValue, float64(*device.WifiStatus), moduleName, stationName, homeName)
	}
	if device.RFStatus != nil {
		c.sendMetric(ch, rfDesc, prometheus.GaugeValue, float64(*device.RFStatus), moduleName, stationName, homeName)
	}

	// Metadata is independent of weather measurement freshness.
	data := device.DashboardData
	stale := 1.0

	if data.LastMeasure != nil && *data.LastMeasure > 0 {
		date := time.Unix(*data.LastMeasure, 0)
		age := c.clock().Sub(date)

		c.sendMetric(ch, updatedDesc, prometheus.GaugeValue,
			float64(*data.LastMeasure), moduleName, stationName, homeName)

		if age >= 0 && age <= c.StaleThreshold {
			stale = 0
		}
	}

	c.sendMetric(ch, staleDesc, prometheus.GaugeValue,
		stale, moduleName, stationName, homeName)

	// Never present stale or missing weather data as a fresh zero.
	if stale != 0 {
		return
	}

	if data.Temperature != nil {
		c.sendMetric(ch, tempDesc, prometheus.GaugeValue, float64(*data.Temperature), moduleName, stationName, homeName)
	}

	if data.Humidity != nil {
		c.sendMetric(ch, humidityDesc, prometheus.GaugeValue, float64(*data.Humidity), moduleName, stationName, homeName)
	}

	if data.CO2 != nil {
		c.sendMetric(ch, cotwoDesc, prometheus.GaugeValue, float64(*data.CO2), moduleName, stationName, homeName)
	}

	if data.Noise != nil {
		c.sendMetric(ch, noiseDesc, prometheus.GaugeValue, float64(*data.Noise), moduleName, stationName, homeName)
	}

	if data.Pressure != nil {
		c.sendMetric(ch, pressureDesc, prometheus.GaugeValue, float64(*data.Pressure), moduleName, stationName, homeName)
	}

	if data.WindStrength != nil {
		c.sendMetric(ch, windStrengthDesc, prometheus.GaugeValue, float64(*data.WindStrength), moduleName, stationName, homeName)
	}

	if data.WindAngle != nil {
		c.sendMetric(ch, windDirectionDesc, prometheus.GaugeValue, float64(*data.WindAngle), moduleName, stationName, homeName)
	}

	if data.Rain != nil {
		c.sendMetric(ch, rainDesc, prometheus.GaugeValue, float64(*data.Rain), moduleName, stationName, homeName)
	}
	if data.GustStrength != nil {
		c.sendMetric(ch, gustStrengthDesc, prometheus.GaugeValue, float64(*data.GustStrength), moduleName, stationName, homeName)
	}
	if data.GustAngle != nil {
		c.sendMetric(ch, gustDirectionDesc, prometheus.GaugeValue, float64(*data.GustAngle), moduleName, stationName, homeName)
	}
	if data.Rain1Hour != nil {
		c.sendMetric(ch, rain1HourDesc, prometheus.GaugeValue, float64(*data.Rain1Hour), moduleName, stationName, homeName)
	}
	if data.Rain1Day != nil {
		c.sendMetric(ch, rain1DayDesc, prometheus.GaugeValue, float64(*data.Rain1Day), moduleName, stationName, homeName)
	}

}

func (c *NetatmoCollector) sendMetric(ch chan<- prometheus.Metric, desc *prometheus.Desc, valueType prometheus.ValueType, value float64, labelValues ...string) {
	m, err := prometheus.NewConstMetric(desc, valueType, value, labelValues...)
	if err != nil {
		c.Log.Errorf("Error creating %s metric: %s", updatedDesc.String(), err)
		return
	}
	ch <- m
}

func convertTime(t time.Time) float64 {
	if t.IsZero() {
		return 0.0
	}

	return float64(t.Unix())
}
