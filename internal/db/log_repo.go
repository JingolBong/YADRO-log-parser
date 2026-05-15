package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/JingolBong/testTask/internal/models"
)

func (s *Storage) GetLogByID(ctx context.Context, logID int) (*models.LogEntry, error) {
	const query = `
		SELECT id, file_path, status, nodes_count, ports_count, upload_date 
		FROM logs 
		WHERE id = $1;
	`
	var log models.LogEntry
	err := s.db.QueryRowContext(ctx, query, logID).Scan(
		&log.ID, &log.FilePath, &log.Status, &log.NodesCount, &log.PortsCount, &log.UploadDate,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("лог с ID %d не найден", logID)
		}
		return nil, fmt.Errorf("ошибка получения лога: %w", err)
	}
	return &log, nil
}

func (s *Storage) CreateLogEntry(ctx context.Context, filePath string) (int, error) {
	const query = `
		INSERT INTO logs (file_path, status) 
		VALUES ($1, 'processing') 
		RETURNING id;
	`
	var id int
	err := s.db.QueryRowContext(ctx, query, filePath).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("ошибка создания записи лога: %w", err)
	}
	return id, nil
}

func (s *Storage) UpdateLogStatus(ctx context.Context, logID int, status string, nodesCount, portsCount int) error {
	const query = `
		UPDATE logs 
		SET status = $1, nodes_count = $2, ports_count = $3 
		WHERE id = $4;
	`
	_, err := s.db.ExecContext(ctx, query, status, nodesCount, portsCount, logID)
	if err != nil {
		return fmt.Errorf("ошибка обновления статуса лога %d: %w", logID, err)
	}
	return nil
}

func (s *Storage) DeleteLog(ctx context.Context, logID int) error {
	const query = `DELETE FROM logs WHERE id = $1;`

	result, err := s.db.ExecContext(ctx, query, logID)
	if err != nil {
		return fmt.Errorf("ошибка при удалении лога %d: %w", logID, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("лог с id %d не найден", logID)
	}

	return nil
}
