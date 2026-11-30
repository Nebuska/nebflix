package temp

import (
	"encoding/json"
	"io"
	"net/http"
)

func GetMovies() string {
	return getFromSource("/catalog/movie/top")
}

func GetTvSeries() string {
	return getFromSource("/catalog/series/top")
}

func getFromSource(endpoint string) string {
	SOURCE := "https://api.streamx.qzz.io"
	get, err := http.Get(SOURCE + endpoint)
	if err != nil {
		return "Failed to fetch tv series"
	}
	defer get.Body.Close()

	body, err := io.ReadAll(get.Body)
	if err != nil {
		return "Failed to fetch tv series"
	}

	var result struct {
		Metas json.RawMessage `json:"metas"`
	}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return "Failed to fetch tv series"
	}
	return result.Metas.String()
}
