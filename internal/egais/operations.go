package egais

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"

	"github.com/FlavioCFOliveira/gengo"
)

type OperationsRequest struct {
	Server []OperationsRequestServer `json:"server"`
}

type OperationsRequestServer struct {
	TypeMes   string                        `json:"type_mes"`
	RequestID string                        `json:"request_id"`
	Schema    string                        `json:"schema"`
	NameFunc  string                        `json:"name_func"`
	QueryType string                        `json:"type_query"`
	Token     string                        `json:"token"`
	Params    OperationsRequestServerParams `json:"params"`
}

type OperationsRequestServerParams struct {
	FieldData []any `json:"field_data"`
}

type OperationsResponse struct {
	Fields []string                  `json:"field_names"`
	Data   [][]any                   `json:"data"`
	Error  []OperationsResponseError `json:"error"`
}

type OperationsResponseError struct {
	MessageType string `json:"mes_type"`
	Message     string `json:"message"`
}

const (
	FieldVolume       = "volume_m3"
	FieldOrgLeave     = "org_leave_short_name"
	FieldOrgPost      = "org_posting_short_name"
	FieldTransport    = "transport_name"
	FieldNomenclature = "nomenclature_name"
)

type OperationInfo struct {
	OrgLeave     string
	OrgPost      string
	Transport    string
	Nomenclature string
	Volume       float64
}

func (c *Client) GetOperations(levelParent, depID, dateFrom, dateTo string) ([]OperationInfo, error) {
	if c.token == "" {
		return nil, errors.New("failed to fetch operations: no token provided")
	}

	req := &OperationsRequest{
		Server: []OperationsRequestServer{
			{
				TypeMes:   "request",
				RequestID: gengo.StringAlphanumeric(12),
				Schema:    "bgl",
				NameFunc:  "registry_operations_storages_get",
				QueryType: "query",
				Token:     c.token,
				Params: OperationsRequestServerParams{
					FieldData: []any{
						c.token,
						levelParent,
						depID,
						"0",
						struct {
							Param string `json:"param"`
						}{Param: "NULL"},
						"A.is_accepted~coalesce(A.consignee_type, 1)~A.doc_storage_type_id~(wd1.wooddoc_type_id is null) or wd1.wooddoc_type_id~sl.storage_type_id~A.date_doc~50000",
						fmt.Sprintf("1~1~(12)~2~11~''%s'' AND ''%s''~0", dateFrom, dateTo),
						"=~=~in~<>~<>~BETWEEN~limit",
					},
				},
			},
		},
	}

	raw, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal operations request: %w", err)
	}

	resp, err := c.httpClient.Post(c.url, "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch operations: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch operations: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read operations response body: %w", err)
	}

	var response OperationsResponse
	if err = json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal operations response body: %w", err)
	}

	if response.Error != nil && len(response.Error) > 0 && response.Error[0].MessageType != "" {
		return nil, fmt.Errorf("failed to fetch operations: %s", response.Error[0].Message)
	}

	if len(response.Fields) == 0 {
		return nil, errors.New("failed to fetch operations: no fields found")
	}

	orgLeaveIndex := slices.Index(response.Fields, FieldOrgLeave)
	orgPostIndex := slices.Index(response.Fields, FieldOrgPost)
	transportIndex := slices.Index(response.Fields, FieldTransport)
	nomenclatureIndex := slices.Index(response.Fields, FieldNomenclature)
	volumeIndex := slices.Index(response.Fields, FieldVolume)

	if orgLeaveIndex == -1 || orgPostIndex == -1 || transportIndex == -1 || nomenclatureIndex == -1 || volumeIndex == -1 {
		return nil, errors.New("failed to fetch operations: invalid operations response")
	}

	if len(response.Data) == 0 {
		return nil, errors.New("failed to fetch operations: no data found")
	}

	var result []OperationInfo
	for _, data := range response.Data {
		orgLeave := data[orgLeaveIndex].(string)
		orgPost := data[orgPostIndex].(string)
		transport := data[transportIndex].(string)
		nomenclature := data[nomenclatureIndex].(string)
		v, err := strconv.ParseFloat(data[volumeIndex].(string), 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse operation volume, operation: %s -> %s %s. Volume: %s", orgLeave, orgPost, nomenclature, data[volumeIndex].(string))
		}

		o := OperationInfo{
			OrgLeave:     orgLeave,
			OrgPost:      orgPost,
			Transport:    transport,
			Nomenclature: nomenclature,
			Volume:       v,
		}

		result = append(result, o)
	}

	return result, nil
}
