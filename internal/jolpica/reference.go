package jolpica

import (
	"context"
	"net/url"
	"strconv"
)

type Season struct {
	Season string `json:"season"`
	URL    string `json:"url"`
}

type Constructor struct {
	ConstructorID string `json:"constructorId"`
	URL           string `json:"url"`
	Name          string `json:"name"`
	Nationality   string `json:"nationality"`
}

type Driver struct {
	DriverID        string `json:"driverId"`
	PermanentNumber string `json:"permanentNumber"`
	Code            string `json:"code"`
	URL             string `json:"url"`
	GivenName       string `json:"givenName"`
	FamilyName      string `json:"familyName"`
	DateOfBirth     string `json:"dateOfBirth"`
	Nationality     string `json:"nationality"`
}

func (c *Client) Seasons(ctx context.Context) ([]Season, error) {
	return paginate(func(q url.Values) ([]Season, int, error) {
		var resp struct {
			MRData struct {
				Total       string `json:"total"`
				SeasonTable struct {
					Seasons []Season `json:"Seasons"`
				} `json:"SeasonTable"`
			} `json:"MRData"`
		}
		if err := c.get(ctx, "/seasons/", q, &resp); err != nil {
			return nil, 0, err
		}
		total, _ := strconv.Atoi(resp.MRData.Total)
		return resp.MRData.SeasonTable.Seasons, total, nil
	})
}

func (c *Client) Constructors(ctx context.Context) ([]Constructor, error) {
	return paginate(func(q url.Values) ([]Constructor, int, error) {
		var resp struct {
			MRData struct {
				Total            string `json:"total"`
				ConstructorTable struct {
					Constructors []Constructor `json:"Constructors"`
				} `json:"ConstructorTable"`
			} `json:"MRData"`
		}
		if err := c.get(ctx, "/constructors/", q, &resp); err != nil {
			return nil, 0, err
		}
		total, _ := strconv.Atoi(resp.MRData.Total)
		return resp.MRData.ConstructorTable.Constructors, total, nil
	})
}

func (c *Client) Drivers(ctx context.Context) ([]Driver, error) {
	return paginate(func(q url.Values) ([]Driver, int, error) {
		var resp struct {
			MRData struct {
				Total       string `json:"total"`
				DriverTable struct {
					Drivers []Driver `json:"Drivers"`
				} `json:"DriverTable"`
			} `json:"MRData"`
		}
		if err := c.get(ctx, "/drivers/", q, &resp); err != nil {
			return nil, 0, err
		}
		total, _ := strconv.Atoi(resp.MRData.Total)
		return resp.MRData.DriverTable.Drivers, total, nil
	})
}
