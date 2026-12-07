package parseabletime

import (
	"encoding/json"
	"time"
)

const (
	dateLayout = "2006-01-02T15:04:05"
)

type ParseableTime time.Time

func (p *ParseableTime) UnmarshalJSON(b []byte) error {
	var value string
	if err := json.Unmarshal(b, &value); err != nil {
		return err
	}

	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		t, err = time.Parse(dateLayout, value)
		if err != nil {
			return err
		}
	}

	*p = ParseableTime(t)

	return nil
}
