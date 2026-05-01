package response

import "github.com/google/uuid"

type CreateLogset struct {
	LogsetID uuid.UUID `json:"logset_id"`
	Count    int       `json:"count"`
}

type GetLogset struct {
	UUID  uuid.UUID        `json:"uuid"`
	Count int              `json:"count"`
	Logs  []map[string]any `json:"logs"`
}

type GetLogsetStats struct {
	UUID           uuid.UUID        `json:"uuid"`
	TotalCount     int              `json:"total_count"`
	LevelCounts    map[string]int   `json:"level_counts"`
	FirstTimestamp string           `json:"first_timestamp,omitempty"`
	LastTimestamp  string           `json:"last_timestamp,omitempty"`
}
