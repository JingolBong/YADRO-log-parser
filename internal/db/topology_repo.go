package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/JingolBong/testTask/internal/models"
)

func (s *Storage) GetNodesByLogID(ctx context.Context, logID int) ([]models.Node, error) {
	const query = `
		SELECT log_id, node_guid, node_type, name, num_ports 
		FROM nodes 
		WHERE log_id = $1;
	`
	rows, err := s.db.QueryContext(ctx, query, logID)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса узлов: %w", err)
	}
	defer rows.Close()

	var nodes []models.Node
	for rows.Next() {
		var n models.Node
		if err := rows.Scan(&n.LogID, &n.GUID, &n.Type, &n.Name, &n.NumPorts); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}

func (s *Storage) GetNodeDetails(ctx context.Context, nodeGUID string) (*models.NodeInfo, error) {
	const query = `
		SELECT log_id, node_guid, details 
		FROM nodes_info 
		WHERE node_guid = $1 
		ORDER BY log_id DESC 
		LIMIT 1;
	`
	var info models.NodeInfo
	var detailsJSON []byte

	err := s.db.QueryRowContext(ctx, query, nodeGUID).Scan(&info.LogID, &info.GUID, &detailsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("детали узла %s не найдены", nodeGUID)
		}
		return nil, err
	}

	if err := json.Unmarshal(detailsJSON, &info.Details); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON деталей: %w", err)
	}

	return &info, nil
}

func (s *Storage) GetPortsByNodeID(ctx context.Context, nodeGUID string) ([]models.Port, error) {
	const query = `
		SELECT id, log_id, node_guid, port_num, status 
		FROM ports 
		WHERE node_guid = $1 
		ORDER BY port_num ASC;
	`
	rows, err := s.db.QueryContext(ctx, query, nodeGUID)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса портов: %w", err)
	}
	defer rows.Close()

	var ports []models.Port
	for rows.Next() {
		var p models.Port
		if err := rows.Scan(&p.ID, &p.LogID, &p.NodeGUID, &p.PortNum, &p.Status); err != nil {
			return nil, err
		}
		ports = append(ports, p)
	}
	return ports, rows.Err()
}

func (s *Storage) SaveTopology(ctx context.Context, logID int, nodes []models.Node, nodesInfo []models.NodeInfo, ports []models.Port) error {
	return s.RunInTx(ctx, func(tx *sql.Tx) error {

		if err := s.batchInsertNodes(ctx, tx, logID, nodes); err != nil {
			return err
		}

		if err := s.batchInsertNodesInfo(ctx, tx, logID, nodesInfo); err != nil {
			return err
		}

		if err := s.batchInsertPorts(ctx, tx, logID, ports); err != nil {
			return err
		}

		return nil
	})
}

func (s *Storage) batchInsertNodes(ctx context.Context, tx *sql.Tx, logID int, nodes []models.Node) error {
	if len(nodes) == 0 {
		return nil
	}

	var args []interface{}
	var values []string
	cols := 5

	for i, node := range nodes {
		offset := i * cols
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d)",
			offset+1, offset+2, offset+3, offset+4, offset+5))

		args = append(args, logID, node.GUID, node.Type, node.Name, node.NumPorts)
	}

	query := fmt.Sprintf(`
		INSERT INTO nodes (log_id, node_guid, node_type, name, num_ports)
		VALUES %s
		ON CONFLICT (log_id, node_guid) DO NOTHING;
	`, strings.Join(values, ","))

	_, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("batch insert nodes error: %w", err)
	}
	return nil
}

func (s *Storage) batchInsertPorts(ctx context.Context, tx *sql.Tx, logID int, ports []models.Port) error {
	if len(ports) == 0 {
		return nil
	}

	var args []interface{}
	var values []string
	cols := 4

	for i, port := range ports {
		offset := i * cols
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d)",
			offset+1, offset+2, offset+3, offset+4))

		args = append(args, logID, port.NodeGUID, port.PortNum, port.Status)
	}

	query := fmt.Sprintf(`
		INSERT INTO ports (log_id, node_guid, port_num, status)
		VALUES %s;
	`, strings.Join(values, ","))

	_, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("batch insert ports error: %w", err)
	}
	return nil
}

func (s *Storage) batchInsertNodesInfo(ctx context.Context, tx *sql.Tx, logID int, infos []models.NodeInfo) error {
	if len(infos) == 0 {
		return nil
	}

	var args []interface{}
	var values []string
	cols := 3

	for i, info := range infos {
		offset := i * cols
		values = append(values, fmt.Sprintf("($%d, $%d, $%d)", offset+1, offset+2, offset+3))

		jsonBytes, _ := json.Marshal(info.Details)

		args = append(args, logID, info.GUID, string(jsonBytes))
	}

	query := fmt.Sprintf(`
		INSERT INTO nodes_info (log_id, node_guid, details)
		VALUES %s
		ON CONFLICT (log_id, node_guid) DO UPDATE SET details = EXCLUDED.details;
	`, strings.Join(values, ","))

	_, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("batch insert nodes info error: %w", err)
	}
	return nil
}
