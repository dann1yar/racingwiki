package jolpica

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

type Result struct {
	Number       string `json:"number"`
	Position     string `json:"position"`
	PositionText string `json:"positionText"`
	Points       string `json:"points"`
	Driver       struct {
		DriverID string `json:"driverId"`
	} `json:"Driver"`
	Constructor struct {
		ConstructorID string `json:"constructorId"`
	} `json:"Constructor"`
	Grid   string `json:"grid"`
	Laps   string `json:"laps"`
	Status string `json:"status"`
	Time   *struct {
		Millis string `json:"millis"`
	} `json:"Time"`
	FastestLap *struct {
		Rank string `json:"rank"`
		Lap  string `json:"lap"`
		Time struct {
			Time string `json:"time"`
		} `json:"Time"`
	} `json:"FastestLap"`
}

type ResultRow struct {
	Round  int
	Result Result
}

func (c *Client) SeasonResults(ctx context.Context, season int) ([]ResultRow, error) {
	var all []ResultRow
	offset := 0
	for {
		var resp struct {
			MRData struct {
				Total     string `json:"total"`
				RaceTable struct {
					Races []struct {
						Round   string   `json:"round"`
						Results []Result `json:"Results"`
					} `json:"Races"`
				} `json:"RaceTable"`
			} `json:"MRData"`
		}
		q := url.Values{"limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		if err := c.get(ctx, fmt.Sprintf("/%d/results/", season), q, &resp); err != nil {
			return nil, err
		}

		rows := 0
		for _, race := range resp.MRData.RaceTable.Races {
			round, err := strconv.Atoi(race.Round)
			if err != nil {
				return nil, err
			}
			for _, r := range race.Results {
				all = append(all, ResultRow{Round: round, Result: r})
				rows++
			}
		}
		total, _ := strconv.Atoi(resp.MRData.Total)
		offset += rows
		if rows == 0 || offset >= total {
			return all, nil
		}
	}
}
