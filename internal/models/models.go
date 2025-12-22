package models

import (
	"encoding/json"
	"fmt"
)

// Episode represents an episode metadata record
type Episode struct {
	ID     int    `db:"id" json:"id"`
	Number int    `db:"number" json:"number"`
	Title  string `db:"title" json:"title"`
	HLSURL string `db:"hls_url" json:"hls_url"`
	Locked bool   `db:"locked" json:"locked"`
}

// Series represents a series with episodes
type Series struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Episodes []Episode `json:"episodes"`
}

// MockSeries returns a sample series with generated HLS URLs
func MockSeries(id string) Series {
	eps := make([]Episode, 0, 12)
	for i := 1; i <= 12; i++ {
		eps = append(eps, Episode{
			ID:     i,
			Number: i,
			Title:  fmt.Sprintf("Episode %d", i),
			//HLSURL: fmt.Sprintf("https://cdn.example.com/series/%s/ep%d/master.m3u8", id, i),
			HLSURL: "https://webtoon-dev.s3.eu-north-1.amazonaws.com/output/master.m3u8",
			Locked: i == 10 || i == 11 || i == 12,
		})
	}

	return Series{
		ID:       id,
		Title:    "Sample Series Title",
		Episodes: eps,
	}
}

func FindEpisodeByNumber(eps []Episode, number int) *Episode {
	for i := range eps {
		if eps[i].Number == number {
			return &eps[i]
		}
	}
	return nil
}

func (s Series) ToJSON() string {
	b, _ := json.Marshal(s)
	return string(b)
}
