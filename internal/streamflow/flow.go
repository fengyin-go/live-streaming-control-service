package streamflow

import (
	"context"
	"live-streaming/internal/streamstate"
)

func Collect(ctx context.Context, producer streamstate.Producer, values []string, reject int) ([]string, error) {
	items, _ := producer.Start(values, reject)
	result := []string{}
	for value := range items {
		result = append(result, value)
	}
	return result, nil
}
