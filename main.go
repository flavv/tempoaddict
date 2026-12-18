package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

type city struct {
	Name string
	Lat  float64
	Lon  float64
}

var cities = []city{
	{Name: "Paris", Lat: 48.8566, Lon: 2.3522},
	{Name: "Lyon", Lat: 45.7640, Lon: 4.8357},
	{Name: "Marseille", Lat: 43.2965, Lon: 5.3698},
	{Name: "Toulouse", Lat: 43.6047, Lon: 1.4442},
	{Name: "Bordeaux", Lat: 44.8378, Lon: -0.5792},
	{Name: "Lille", Lat: 50.6292, Lon: 3.0573},
	{Name: "Nantes", Lat: 47.2184, Lon: -1.5536},
	{Name: "Strasbourg", Lat: 48.5734, Lon: 7.7521},
	{Name: "Rennes", Lat: 48.1173, Lon: -1.6778},
	{Name: "Montpellier", Lat: 43.6108, Lon: 3.8767},
	{Name: "Nice", Lat: 43.7102, Lon: 7.2620},
	{Name: "Grenoble", Lat: 45.1885, Lon: 5.7245},
	{Name: "Dijon", Lat: 47.3220, Lon: 5.0415},
	{Name: "Brest", Lat: 48.3904, Lon: -4.4861},
	{Name: "Ajaccio", Lat: 41.9192, Lon: 8.7386},
}

type forecast struct {
	Hourly struct {
		Time        []int64   `json:"time"`
		Temperature []float64 `json:"temperature_2m"`
	} `json:"hourly"`
}

type average struct {
	City string  `json:"city"`
	Date string  `json:"date"`
	Temp float64 `json:"temp_c"`
}

func fetchForecast(client *http.Client, c city) (forecast, error) {
	var f forecast
	u, err := url.Parse("https://api.open-meteo.com/v1/forecast")
	if err != nil {
		return f, err
	}
	q := u.Query()
	q.Set("latitude", strconv.FormatFloat(c.Lat, 'f', 4, 64))
	q.Set("longitude", strconv.FormatFloat(c.Lon, 'f', 4, 64))
	q.Set("hourly", "temperature_2m")
	q.Set("forecast_days", "6")
	q.Set("timezone", "Europe/Paris")
	q.Set("timeformat", "unixtime")
	u.RawQuery = q.Encode()

	resp, err := client.Get(u.String())
	if err != nil {
		return f, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return f, fmt.Errorf("API returned %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&f); err != nil {
		return f, err
	}
	return f, nil
}

func computeAverages(f forecast, c city, loc *time.Location, today time.Time) []average {
	sums := make(map[string]float64)
	counts := make(map[string]int)
	start := today.AddDate(0, 0, 1).Format("2006-01-02")
	end := today.AddDate(0, 0, 5).Format("2006-01-02")

	for i, ts := range f.Hourly.Time {
		if i >= len(f.Hourly.Temperature) {
			break
		}
		t := time.Unix(ts, 0).In(loc)
		if t.Hour() < 6 || t.Hour() > 22 {
			continue
		}
		date := t.Format("2006-01-02")
		if date < start || date > end {
			continue
		}
		sums[date] += f.Hourly.Temperature[i]
		counts[date]++
	}

	var result []average
	for d := 1; d <= 5; d++ {
		date := today.AddDate(0, 0, d).Format("2006-01-02")
		if counts[date] == 0 {
			continue
		}
		avg := sums[date] / float64(counts[date])
		result = append(result, average{
			City: c.Name,
			Date: date,
			Temp: math.Round(avg*10) / 10,
		})
	}
	return result
}

func run() error {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return err
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	client := &http.Client{Timeout: 20 * time.Second}
	results := make([]average, 0)

	for _, c := range cities {
		f, err := fetchForecast(client, c)
		if err != nil {
			return fmt.Errorf("%s: %w", c.Name, err)
		}
		results = append(results, computeAverages(f, c, loc, today)...)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
