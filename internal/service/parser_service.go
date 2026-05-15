package service

import (
	"context"

	"github.com/JingolBong/testTask/internal/db"
	"github.com/JingolBong/testTask/internal/models"
	"github.com/JingolBong/testTask/internal/parser"
)

type LogService struct {
	repo *db.Storage
}

func NewLogService(repo *db.Storage) *LogService {
	return &LogService{repo: repo}
}

func (s *LogService) ProcessLog(ctx context.Context, filePath string) (int, error) {
	logID, err := s.repo.CreateLogEntry(ctx, filePath)
	if err != nil {
		return 0, err
	}

	nodes, nodesInfo, ports, err := parser.ParseArchive(filePath)
	if err != nil {
		_ = s.repo.UpdateLogStatus(ctx, logID, "error", 0, 0)
		return 0, err
	}

	err = s.repo.SaveTopology(ctx, logID, nodes, nodesInfo, ports)
	if err != nil {
		_ = s.repo.UpdateLogStatus(ctx, logID, "error", 0, 0)
		return 0, err
	}

	_ = s.repo.UpdateLogStatus(ctx, logID, "success", len(nodes), len(ports))

	return logID, nil
}

func (s *LogService) DeleteLog(ctx context.Context, logID int) error {
	return s.repo.DeleteLog(ctx, logID)
}

func (s *LogService) GetLogByID(ctx context.Context, logID int) (*models.LogEntry, error) {
	return s.repo.GetLogByID(ctx, logID)
}

func (s *LogService) GetNodesByLogID(ctx context.Context, logID int) ([]models.Node, error) {
	return s.repo.GetNodesByLogID(ctx, logID)
}

func (s *LogService) GetNodeDetails(ctx context.Context, nodeGUID string) (*models.NodeInfo, error) {
	return s.repo.GetNodeDetails(ctx, nodeGUID)
}

func (s *LogService) GetPortsByNodeID(ctx context.Context, nodeGUID string) ([]models.Port, error) {
	return s.repo.GetPortsByNodeID(ctx, nodeGUID)
}
