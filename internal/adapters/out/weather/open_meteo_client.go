package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/naldsonChagas/go-hex-api/internal/ports/out"
)

var _ out.WeatherClient = (*OpenMeteoClient)(nil)

type OpenMeteoClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewOpenMeteoClient(baseURL string) *OpenMeteoClient {
	return &OpenMeteoClient{
		httpClient: &http.Client{},
		baseURL:    baseURL,
	}
}

func (c *OpenMeteoClient) ValidateCoordinates(ctx context.Context, lat, lon float64) (bool, error) {
	u, err := url.Parse(fmt.Sprintf("%s/v1/forecast", c.baseURL))
	if err != nil {
		return false, nil
	}

	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%f", lat))
	q.Set("longitude", fmt.Sprintf("%f", lon))
	q.Set("current", "temperature_2m")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false, nil
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, nil
	}

	var result struct {
		Current *struct {
			Temperature2m *float64 `json:"temperature_2m"`
		} `json:"current"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, nil
	}

	if result.Current == nil || result.Current.Temperature2m == nil {
		return false, nil
	}

	return true, nil
}
