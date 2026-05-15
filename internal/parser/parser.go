package parser

import (
	"archive/zip"
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/JingolBong/testTask/internal/models"
)

func ParseArchive(zipPath string) ([]models.Node, []models.NodeInfo, []models.Port, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ошибка открытия архива: %w", err)
	}
	defer r.Close()

	var sharpFile *zip.File
	var csvFile *zip.File

	for _, f := range r.File {
		if strings.HasSuffix(f.Name, "ibdiagnet2.sharp_an_info") {
			sharpFile = f
		} else if strings.HasSuffix(f.Name, "ibdiagnet2.db_csv") {
			csvFile = f
		}
	}

	if csvFile == nil {
		return nil, nil, nil, fmt.Errorf("файл ibdiagnet2.db_csv не найден в архиве")
	}

	sharpMetadata := make(map[string]map[string]interface{})
	if sharpFile != nil {
		if rc, err := sharpFile.Open(); err == nil {
			sharpMetadata = parseSharpInfo(rc)
			rc.Close()
		}
	}

	rc, err := csvFile.Open()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ошибка чтения db_csv: %w", err)
	}
	defer rc.Close()

	return parseDbCsv(rc, sharpMetadata)
}

func parseSharpInfo(r io.Reader) map[string]map[string]interface{} {
	scanner := bufio.NewScanner(r)
	res := make(map[string]map[string]interface{})
	currentGuid := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "---") {
			continue
		}

		if strings.HasPrefix(line, "SW_GUID=") {
			currentGuid = strings.TrimPrefix(line, "SW_GUID=")
			res[currentGuid] = make(map[string]interface{})
			continue
		}

		if currentGuid != "" && strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])

			if intVal, err := strconv.Atoi(val); err == nil {
				res[currentGuid][key] = intVal
			} else {
				res[currentGuid][key] = val
			}
		}
	}
	return res
}

func parseDbCsv(r io.Reader, sharpMetadata map[string]map[string]interface{}) ([]models.Node, []models.NodeInfo, []models.Port, error) {
	scanner := bufio.NewScanner(r)
	var nodes []models.Node
	var nodesInfo []models.NodeInfo
	var ports []models.Port

	infoMap := make(map[string]map[string]interface{})
	section := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "START_") {
			section = line
			scanner.Scan()
		}

		if strings.HasPrefix(line, "END_") {
			section = ""
			continue
		}

		fields := parseCSVLine(line)
		if len(fields) == 0 {
			continue
		}

		switch section {
		case "START_NODES":
			if len(fields) < 7 {
				continue
			}
			name := fields[0]
			numPorts, _ := strconv.Atoi(fields[1])
			nodeType := "switch"
			if fields[2] == "1" {
				nodeType = "host"
			}
			guid := fields[6]

			nodes = append(nodes, models.Node{
				GUID:     guid,
				Type:     nodeType,
				Name:     name,
				NumPorts: numPorts,
			})

			if _, ok := infoMap[guid]; !ok {
				infoMap[guid] = make(map[string]interface{})
			}
			infoMap[guid]["system_image_guid"] = fields[5]
			infoMap[guid]["class_version"] = fields[3]
			infoMap[guid]["base_version"] = fields[4]

			cleanGuid := strings.TrimPrefix(guid, "0x")
			if sharp, exists := sharpMetadata[cleanGuid]; exists {
				infoMap[guid]["sharp_info"] = sharp
			}

		case "START_PORTS":
			if len(fields) < 21 {
				continue
			}
			nodeGuid := fields[0]
			portNum, _ := strconv.Atoi(fields[2])
			status := fields[20]

			ports = append(ports, models.Port{
				NodeGUID: nodeGuid,
				PortNum:  portNum,
				Status:   status,
			})

		case "START_SYSTEM_GENERAL_INFORMATION":
			if len(fields) < 5 {
				continue
			}
			guid := fields[0]
			if _, ok := infoMap[guid]; !ok {
				infoMap[guid] = make(map[string]interface{})
			}
			infoMap[guid]["serial_number"] = fields[1]
			infoMap[guid]["part_number"] = fields[2]
			infoMap[guid]["revision"] = fields[3]
			infoMap[guid]["product_name"] = fields[4]
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, nil, err
	}

	for guid, details := range infoMap {
		nodesInfo = append(nodesInfo, models.NodeInfo{
			GUID:    guid,
			Details: details,
		})
	}

	return nodes, nodesInfo, ports, nil
}

func parseCSVLine(line string) []string {
	r := csv.NewReader(strings.NewReader(line))
	r.TrimLeadingSpace = true
	record, err := r.Read()
	if err != nil {
		return strings.Split(line, ",")
	}
	return record
}
