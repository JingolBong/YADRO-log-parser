package parser

import (
	"archive/zip"
	"bytes"
	"os"
	"testing"
)

func TestParseArchive_Success(t *testing.T) {
	buf := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buf)

	csvFile, _ := zipWriter.Create("ibdiagnet2.db_csv")
	csvContent := `START_NODES
NodeDesc,NumPorts,NodeType,ClassVersion,BaseVersion,SystemImageGUID,NodeGUID,PortGUID
"SWITCH_1",65,2,1,1,0xswitch1,0xswitch1,0xswitch1
END_NODES

START_PORTS
NodeGuid,PortGuid,PortNum,MKey,GIDPrfx,MSMLID,LID,CapMsk,M_KeyLeasePeriod,DiagCode,LinkWidthActv,LinkWidthSup,LinkWidthEn,LocalPortNum,LinkSpeedEn,LinkSpeedActv,LMC,MKeyProtBits,LinkDownDefState,PortPhyState,PortState
0xswitch1,0xswitch1,1,0xffffffffff,0xffffffffff,0,0,0,0,0,2,19,19,1,3845,2052,0,0,2,5,4
END_PORTS`
	_, _ = csvFile.Write([]byte(csvContent))

	sharpFile, _ := zipWriter.Create("ibdiagnet2.sharp_an_info")
	sharpContent := `-------------------------------------------------------------------------------------------
SW_GUID=switch1
-------------------------------------------------------------------------------------------
endianness = 10`
	_, _ = sharpFile.Write([]byte(sharpContent))
	zipWriter.Close()

	tmpFile, _ := os.CreateTemp("", "test_log_*.zip")
	defer os.Remove(tmpFile.Name())
	_, _ = tmpFile.Write(buf.Bytes())
	tmpFile.Close()

	nodes, info, ports, err := ParseArchive(tmpFile.Name())

	if err != nil {
		t.Fatalf("Ожидался успешный парсинг, получена ошибка: %v", err)
	}
	if len(nodes) != 1 || nodes[0].GUID != "0xswitch1" {
		t.Errorf("Ошибка парсинга узлов: получено %v", nodes)
	}
	if len(ports) != 1 || ports[0].PortNum != 1 {
		t.Errorf("Ошибка парсинга портов: получено %v", ports)
	}
	if len(info) != 1 || info[0].Details["sharp_info"].(map[string]interface{})["endianness"] != 10 {
		t.Errorf("Ошибка сборки SHARP-метаданных: получено %v", info)
	}
}
