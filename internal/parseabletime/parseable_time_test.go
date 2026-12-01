package parseabletime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseableTimeUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		data string
		want time.Time
	}{
		{
			name: "RFC3339 UTC",
			data: `"2026-05-01T14:00:00Z"`,
			want: time.Date(2026, time.May, 1, 14, 0, 0, 0, time.UTC),
		},
		{
			name: "RFC3339 offset",
			data: `"2026-05-01T16:00:00+02:00"`,
			want: time.Date(2026, time.May, 1, 14, 0, 0, 0, time.UTC),
		},
		{
			name: "timestamp without timezone",
			data: `"2026-05-01T14:00:00"`,
			want: time.Date(2026, time.May, 1, 14, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var parsed ParseableTime
			if err := json.Unmarshal([]byte(tt.data), &parsed); err != nil {
				t.Fatalf("unexpected error parsing timestamp: %v", err)
			}

			if got := time.Time(parsed); !got.Equal(tt.want) {
				t.Fatalf("parsed timestamp = %s, want %s", got, tt.want)
			}
		})
	}
}
