package jolpica

import (
	"context"
	"net/url"
	"strconv"
)

type Circuit struct {
	CircuitID string `json:"circuitId"`
	URL       string `json:"url"`
	Name      string `json:"circuitName"`
	Location  struct {
		Lat      string `json:"lat"`
		Long     string `json:"long"`
		Locality string `json:"locality"`
		Country  string `json:"country"`
	} `json:"Location"`
}

func (c *Client) Circuits(ctx context.Context) ([]Circuit, error) {
	var all []Circuit
	offset := 0
	for {
		var resp struct {
			MRData struct {
				Total        string `json:"total"`
				CircuitTable struct {
					Circuits []Circuit `json:"Circtuits"`
				} `json:"CircuitTable"`
			} `json:"MRData"`
		}
		q := url.Values{"limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		if err := c.get(ctx, "/circiuts/", q, &resp); err != nil {
			return nil, err
		}

		page := resp.MRData.CircuitTable.Circuits
		all = append(all, page...)
		total, _ := strconv.Atoi(resp.MRData.Total)
		offset += len(page)
		if len(page) == 0 || offset >= total {
			return all, nil
		}
	}
}
