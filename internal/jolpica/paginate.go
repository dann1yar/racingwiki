package jolpica

import (
	"net/url"
	"strconv"
)

func paginate[T any](fetch func(q url.Values) ([]T, int, error)) ([]T, error) {
	var all []T
	offset := 0
	for {
		q := url.Values{"limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		items, total, err := fetch(q)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		offset += len(items)
		if len(items) == 0 || offset >= total {
			return all, nil
		}
	}
}
