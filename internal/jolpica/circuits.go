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
	return paginate(func(q url.Values) ([]Circuit, int, error) {
		var resp struct {
			MRData struct {
				Total        string `json:"total"`
				CircuitTable struct {
					Circuits []Circuit `json:"Circuits"`
				} `json:"CircuitTable"`
			} `json:"MRData"`
		}
		if err := c.get(ctx, "/circuits/", q, &resp); err != nil {
			return nil, 0, err
		}
		total, _ := strconv.Atoi(resp.MRData.Total)
		return resp.MRData.CircuitTable.Circuits, total, nil
	})
}
