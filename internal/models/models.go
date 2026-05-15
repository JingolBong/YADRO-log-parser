package models

import "time"

type LogEntry struct {
	ID         int       `json:"id"`
	FilePath   string    `json:"file_path"`
	Status     string    `json:"status"`
	NodesCount int       `json:"nodes_count"`
	PortsCount int       `json:"ports_count"`
	UploadDate time.Time `json:"upload_date"`
}

type Node struct {
	LogID    int    `json:"log_id"`
	GUID     string `json:"node_guid"`
	Type     string `json:"node_type"`
	Name     string `json:"name"`
	NumPorts int    `json:"num_ports"`
}

type NodeInfo struct {
	LogID   int                    `json:"log_id"`
	GUID    string                 `json:"node_guid"`
	Details map[string]interface{} `json:"details"`
}

type Port struct {
	ID       int    `json:"id"`
	LogID    int    `json:"log_id"`
	NodeGUID string `json:"node_guid"`
	PortNum  int    `json:"port_num"`
	Status   string `json:"status"`
}
