package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"time"
)

type forecast struct {
	Hourly struct {
		Time        []int64   `json:"time"`
		Temperature []float64 `json:"temperature_2m"`
	} `json:"hourly"`
}

func main() {
	lat := flag.Float64("lat", 48.8566, "latitude")
	lon := flag.Float64("lon", 2.3522, "longitude")
	flag.Parse()

	url := fmt.Sprintf("https://api.open-meteo.com/v1/meteofrance?latitude=%f&longitude=%f&hourly=temperature_2m&forecast_days=1&timeformat=unixtime", *lat, *lon)
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var f forecast
	if err := json.NewDecoder(resp.Body).Decode(&f); err != nil {
		panic(err)
	}

	now := time.Now().Unix()
	for i, t := range f.Hourly.Time {
		if t >= now && i < len(f.Hourly.Temperature) {
			fmt.Printf("%.1f °C\n", f.Hourly.Temperature[i])
			return
		}
	}
	fmt.Println("pas de prévision")
}
