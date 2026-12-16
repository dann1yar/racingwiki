package jolpica

import (
	"context"
	"fmt"
	"net/url"
)

type DriverStanding struct {
	Position string `json:"position"`
	Points   string `json:"points"`
	Wins     string `json:"wins"`
	Driver   struct {
		DriverID string `json:"driverId"`
	} `json:"Driver"`
	Constructors []struct {
		ConstructorID string `json:"constructorId"`
	} `json:"Constructors"`
}

type DriverStandings struct {
	Season int
	Round  int
	Items  []DriverStanding
}

type ConstructorStanding struct {
	Position    string `json:"position"`
	Points      string `json:"points"`
	Wins        string `json:"wins"`
	Constructor struct {
		ConstructorID string `json:"constructorId"`
	} `json:"Constructor"`
}

type ConstructorStandings struct {
	Season int
	Round  int
	Items  []ConstructorStanding
}

func (c *Client) DriverStandings(ctx context.Context, season, round int) (*DriverStandings, error) {
	var resp struct {
		MRData struct {
			StandingsTable struct {
				StandingsLists []struct {
					DriverStandings []DriverStanding `json:"DriverStandings"`
				} `json:"StandingsLists"`
			} `json:"StandingsTable"`
		} `json:"MRData"`
	}

	q := url.Values{"limit": {"100"}}

	path := fmt.Sprintf("/%d/%d/driverstandings/", season, round)

	if err := c.get(ctx, path, q, &resp); err != nil {
		return nil, err
	}

	lists := resp.MRData.StandingsTable.StandingsLists
	if len(lists) == 0 {
		return nil, nil
	}

	return &DriverStandings{
		Season: season,
		Round:  round,
		Items:  lists[0].DriverStandings,
	}, nil
}

func (c *Client) ConstructorStandings(ctx context.Context, season, round int) (*ConstructorStandings, error) {
	var resp struct {
		MRData struct {
			StandingsTable struct {
				StandingsLists []struct {
					ConstructorStandings []ConstructorStanding `json:"ConstructorStandings"`
				} `json:"StandingsLists"`
			} `json:"StandingsTable"`
		} `json:"MRData"`
	}

	q := url.Values{"limit": {"100"}}

	path := fmt.Sprintf("/%d/%d/constructorstandings/", season, round)

	if err := c.get(ctx, path, q, &resp); err != nil {
		return nil, err
	}

	lists := resp.MRData.StandingsTable.StandingsLists
	if len(lists) == 0 {
		return nil, nil
	}

	return &ConstructorStandings{
		Season: season,
		Round:  round,
		Items:  lists[0].ConstructorStandings,
	}, nil
}
