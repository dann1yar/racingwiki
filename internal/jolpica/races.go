package jolpica

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

type Session struct {
	Date string `json:"date"`
	Time string `json:"time"`
}

type Race struct {
	Season   string `json:"season"`
	Round    string `json:"round"`
	URL      string `json:"url"`
	RaceName string `json:"raceName"`
	Circuit  struct {
		CircuitID string `json:"circuitId"`
	} `json:"Circuit"`
	Date string `json:"date"`
	Time string `json:"time"`

	FirstPractice    *Session `json:"FirstPractice"`
	SecondPractice   *Session `json:"SecondPractice"`
	ThirdPractice    *Session `json:"ThirdPractice"`
	Qualifying       *Session `json:"Qualifying"`
	Sprint           *Session `json:"Sprint"`
	SprintQualifying *Session `json:"SprintQualifying"`
	SprintShootout   *Session `json:"SprintShootout"`
}

type NamedSession struct {
	Kind string
	Session
}

func (r Race) Sessions() []NamedSession {
	var out []NamedSession
	add := func(kind string, s *Session) {
		if s != nil && s.Date != "" && s.Time != "" {
			out = append(out, NamedSession{Kind: kind, Session: *s})
		}
	}
	add("FirstPractice", r.FirstPractice)
	add("SecondPractice", r.SecondPractice)
	add("ThirdPractice", r.ThirdPractice)
	add("SprintShootout", r.SprintShootout)
	add("SprintQualifying", r.SprintQualifying)
	add("Sprint", r.Sprint)
	add("Qualifying", r.Qualifying)
	add("Race", &Session{Date: r.Date, Time: r.Time})
	return out
}

func (c *Client) Races(ctx context.Context, season int) ([]Race, error) {
	return paginate(func(q url.Values) ([]Race, int, error) {
		var resp struct {
			MRData struct {
				Total     string `json:"tota;"`
				RaceTable struct {
					Races []Race `json:"Races"`
				} `json:"RaceTable"`
			} `json:"MRData"`
		}
		if err := c.get(ctx, fmt.Sprintf("/%d/races/", season), q, &resp); err != nil {
			return nil, 0, err
		}
		total, _ := strconv.Atoi(resp.MRData.Total)
		return resp.MRData.RaceTable.Races, total, nil
	})
}
