package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Запросы к апи для получения json с данными и преобразованием его
type OpenWeatherClient struct {
	apiKey string
}

func New(apiKey string) *OpenWeatherClient {
	return &OpenWeatherClient{
		apiKey: apiKey,
	}
}

func (o OpenWeatherClient) Coordinates(city string) (Coordinates, error) {
	url := "https://api.openweathermap.org/geo/1.0/direct?q=%s&limit=1&appid=%s"
	response, err := http.Get(fmt.Sprintf(url, city, o.apiKey))
	if err != nil {
		return Coordinates{}, fmt.Errorf("error get coordinates: %w", err)
	}
	if response.StatusCode != 200 {
		return Coordinates{}, fmt.Errorf("StatudCode: %d", response.StatusCode)
	}

	var coordinatesResponse []CoordinatesResponse
	err = json.NewDecoder(response.Body).Decode(&coordinatesResponse)
	if err != nil {
		return Coordinates{}, fmt.Errorf("error unmarshal response: %w", err)
	}

	if len(coordinatesResponse) == 0 {
		return Coordinates{}, fmt.Errorf("error empty coordinates")
	}
	return Coordinates{
		Lat: coordinatesResponse[0].Lat,
		Lon: coordinatesResponse[0].Lon,
	}, nil
}

func (o OpenWeatherClient) City(Lat float64, Lon float64) (Weather, error) {
	url := "https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&appid=%s&units=metric"
	response, err := http.Get(fmt.Sprintf(url, Lat, Lon, o.apiKey))
	if err != nil {
		return Weather{}, fmt.Errorf("Error of get weather: %w", err)
	}

	if response.StatusCode != 200 {
		return Weather{}, fmt.Errorf("Status code get weather: %d", response.StatusCode)
	}

	var weatherResponse WeatherResponse

	err = json.NewDecoder(response.Body).Decode(&weatherResponse)
	if err != nil {
		return Weather{}, fmt.Errorf("Error unmarshal response to get wheather: %w", err)
	}

	return Weather{
		Temp:   weatherResponse.Main.Temp,
		Clouds: weatherResponse.Main.Clouds,
	}, nil
}
