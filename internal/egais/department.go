package egais

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"

	"github.com/FlavioCFOliveira/gengo"
)

type DepartmentRequest struct {
	Server []DepartmentRequestServer `json:"server"`
}

type DepartmentRequestServer struct {
	TypeMes   string `json:"type_mes"`
	RequestID string `json:"request_id"`
	Schema    string `json:"schema"`
	NameFunc  string `json:"name_func"`
	QueryType string `json:"type_query"`
	Token     string `json:"token"`
}

type DepartmentResponse struct {
	Fields []string                  `json:"field_names"`
	Data   [][]int64                 `json:"data"`
	Error  []DepartmentResponseError `json:"error"`
}

type DepartmentResponseError struct {
	MessageType string `json:"mes_type"`
	Message     string `json:"message"`
}

const (
	LevelParent  = "level_parent"
	DepartmentID = "department_id"
)

type DepartmentInfo struct {
	LevelParent  string
	DepartmentID string
}

func (c *Client) GetDepartmentInfo() (*DepartmentInfo, error) {
	if c.token == "" {
		return nil, fmt.Errorf("failed to fetch department info: no token provided")
	}

	req := &DepartmentRequest{
		Server: []DepartmentRequestServer{
			{
				TypeMes:   "request",
				RequestID: gengo.StringAlphanumeric(12),
				Schema:    "bgl",
				NameFunc:  fmt.Sprintf("SELECT ugp.group_post_id, case when d.short_name = 'РУП \"Белгослес\"' or d.department_id = ANY(string_to_array(department_tree_subject_get(4515),',')::int[]) then 1 when ugp.group_post_id = 72 then 2 else COALESCE(d.level_parent, -1) end as level_parent, e.organization_id, d.department_id FROM bgl.users AS u join user_group_posts ugp on ugp.user_id = u.user_id JOIN employees AS e ON e.employee_id = u.employee_id JOIN departments AS d ON d.organization_id = e.organization_id WHERE u.token_id = '%s'", c.token),
				QueryType: "sql",
				Token:     c.token,
			},
		},
	}

	raw, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal department info: %w", err)
	}

	resp, err := c.httpClient.Post(c.url, "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch department info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch department info: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read department response body: %w", err)
	}

	var response DepartmentResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal department response: %w", err)
	}

	if response.Error != nil && len(response.Error) > 0 && response.Error[0].MessageType != "" {
		return nil, fmt.Errorf("failed to fetch department info: %s", response.Error[0].Message)
	}

	if len(response.Fields) == 0 {
		return nil, errors.New("failed to fetch department info: no fields found")
	}

	lParentIndex := slices.Index(response.Fields, LevelParent)
	depIDIndex := slices.Index(response.Fields, DepartmentID)

	if lParentIndex == -1 || depIDIndex == -1 {
		return nil, errors.New("failed to fetch department info: no fields found")
	}

	if len(response.Data) == 0 || len(response.Data[0]) == 0 {
		return nil, errors.New("failed to fetch department info: no data found")
	}

	info := &DepartmentInfo{
		LevelParent:  fmt.Sprintf("%d", response.Data[0][lParentIndex]),
		DepartmentID: fmt.Sprintf("%d", response.Data[0][depIDIndex]),
	}

	return info, nil
}
