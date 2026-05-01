package clickhouse

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/google/uuid"
)

type LogsetStorage struct {
	ch driver.Conn
}

func NewLogsetStorage(ch driver.Conn) *LogsetStorage {
	return &LogsetStorage{ch: ch}
}

func (s *LogsetStorage) Get(ctx context.Context, logsetID uuid.UUID) ([]map[string]any, error) {
	rows, err := s.ch.Query(ctx, "SELECT raw FROM logs WHERE logset_id = $1", logsetID)
	if err != nil {
		return nil, fmt.Errorf("query logs: %w", err)
	}
	defer rows.Close() //nolint:errcheck

	var logs []map[string]any
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(raw), &obj); err != nil {
			return nil, fmt.Errorf("unmarshal log: %w", err)
		}
		logs = append(logs, obj)
	}

	return logs, nil
}

func (s *LogsetStorage) Insert(ctx context.Context, logsetID uuid.UUID, logs []map[string]any) error {
	batch, err := s.ch.PrepareBatch(ctx, "INSERT INTO logs (logset_id, raw)")
	if err != nil {
		return fmt.Errorf("prepare batch: %w", err)
	}

	for _, log := range logs {
		raw, err := json.Marshal(log)
		if err != nil {
			return fmt.Errorf("marshal log: %w", err)
		}
		if err := batch.Append(logsetID, string(raw)); err != nil {
			return fmt.Errorf("append to batch: %w", err)
		}
	}

	if err := batch.Send(); err != nil {
		return fmt.Errorf("send batch: %w", err)
	}

	return nil
}

type Stats struct {
	TotalCount   int            `json:"total_count"`
	LevelCounts  map[string]int `json:"level_counts"`
	FirstTimestamp string       `json:"first_timestamp,omitempty"`
	LastTimestamp  string       `json:"last_timestamp,omitempty"`
}

func (s *LogsetStorage) GetStats(ctx context.Context, logsetID uuid.UUID) (*Stats, error) {
	// Get total count
	var totalCount int
	err := s.ch.QueryRow(ctx, "SELECT count() FROM logs WHERE logset_id = $1", logsetID).Scan(&totalCount)
	if err != nil {
		return nil, fmt.Errorf("query count: %w", err)
	}

	if totalCount == 0 {
		return &Stats{
			TotalCount:  0,
			LevelCounts: make(map[string]int),
		}, nil
	}

	// Get level counts (assuming logs have a 'level' field)
	levelRows, err := s.ch.Query(ctx, `
		SELECT 
			JSONExtractString(raw, 'level') as level,
			count() as cnt
		FROM logs 
		WHERE logset_id = $1 
		GROUP BY level
		ORDER BY cnt DESC
	`, logsetID)
	if err != nil {
		return nil, fmt.Errorf("query level counts: %w", err)
	}
	defer levelRows.Close() //nolint:errcheck

	levelCounts := make(map[string]int)
	for levelRows.Next() {
		var level string
		var cnt int
		if err := levelRows.Scan(&level, &cnt); err != nil {
			return nil, fmt.Errorf("scan level row: %w", err)
		}
		if level == "" {
			level = "unknown"
		}
		levelCounts[level] = cnt
	}

	// Get time range (assuming logs have a 'timestamp' field)
	var firstTimestamp, lastTimestamp string
	err = s.ch.QueryRow(ctx, `
		SELECT 
			min(JSONExtractString(raw, 'timestamp')),
			max(JSONExtractString(raw, 'timestamp'))
		FROM logs 
		WHERE logset_id = $1
	`, logsetID).Scan(&firstTimestamp, &lastTimestamp)
	if err != nil {
		return nil, fmt.Errorf("query time range: %w", err)
	}

	return &Stats{
		TotalCount:     totalCount,
		LevelCounts:    levelCounts,
		FirstTimestamp: firstTimestamp,
		LastTimestamp:  lastTimestamp,
	}, nil
}
