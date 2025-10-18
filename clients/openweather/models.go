package clients

type CoordinatesResponse struct {
	Name string  `json:name`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

type Coordinates struct {
	Lat float64
	Lon float64
}

type Weather struct {
	Temp   float64
	Clouds int
}

type WeatherResponse struct {
	Main struct {
		Temp   float64 `json:"temp"`
		Clouds int     `json:"clouds"`
	} `json:"main"`
}
