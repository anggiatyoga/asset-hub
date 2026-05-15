package services

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

type PriceData struct {
	Price      float64   `json:"price"`
	Change24h  float64   `json:"change_24h"`
	LastUpdate time.Time `json:"last_update"`
}

type CoinGeckoResponse map[string]map[string]float64

func FetchCryptoPrices(ids []string) (map[string]PriceData, error) {
	url := fmt.Sprintf("https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd&include_24hr_change=true", strings.Join(ids, ","))
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var data CoinGeckoResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	result := make(map[string]PriceData)
	for id, val := range data {
		result[id] = PriceData{
			Price:     val["usd"],
			Change24h: val["usd_24h_change"],
		}
	}

	return result, nil
}

func FetchTwelveDataPrice(symbol, apiKey string) (PriceData, error) {
	url := fmt.Sprintf("https://api.twelvedata.com/quote?symbol=%s&apikey=%s", symbol, apiKey)
	
	resp, err := http.Get(url)
	if err != nil {
		return PriceData{}, err
	}
	defer resp.Body.Close()

	var data struct {
		Price         string `json:"previous_close"`
		PercentChange string `json:"percent_change"`
	}
	
	body, _ := ioutil.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &data); err != nil {
		return PriceData{}, err
	}

	var price, change float64
	fmt.Sscanf(data.Price, "%f", &price)
	fmt.Sscanf(data.PercentChange, "%f", &change)

	return PriceData{
		Price:     price,
		Change24h: change,
	}, nil
}
