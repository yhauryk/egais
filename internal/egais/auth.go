package egais

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/FlavioCFOliveira/gengo"
)

type AuthRequest struct {
	Server []AuthRequestServer `json:"server"`
}

type AuthRequestServer struct {
	TypeMes   string `json:"type_mes"`
	RequestID string `json:"request_id"`
	Schema    string `json:"schema"`
	NameFunc  string `json:"name_func"`
	Username  string `json:"username"`
	Password  string `json:"password"`
}

type AuthResponse struct {
	Server []AuthResponseServer `json:"server"`
	Error  []AuthResponseError  `json:"error"`
}

type AuthResponseServer struct {
	Token string `json:"token"`
}

type AuthResponseError struct {
	MessageType string `json:"mes_type"`
	Message     string `json:"message"`
}

func (c *Client) GetToken(username, passwordHash string) (string, error) {
	req := &AuthRequest{
		Server: []AuthRequestServer{
			{
				TypeMes:   "authorisation",
				RequestID: gengo.StringAlphanumeric(12),
				Schema:    "bgl",
				NameFunc:  "get_datauser",
				Username:  username,
				Password:  passwordHash,
			},
		},
	}

	raw, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal auth request: %v", err)
	}

	resp, err := c.httpClient.Post(c.url, "application/json", bytes.NewBuffer(raw))
	if err != nil {
		return "", fmt.Errorf("failed to post auth request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to post auth response: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read auth response: %v", err)
	}

	var response AuthResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal auth response: %v", err)
	}

	if response.Error != nil && len(response.Error) > 0 && response.Error[0].MessageType != "" {
		return "", fmt.Errorf("failed to auth: %s", response.Error[0].Message)
	}

	if len(response.Server) != 1 {
		return "", fmt.Errorf("failed to auth: no token found")
	}

	t := response.Server[0].Token
	if t == "" {
		return "", fmt.Errorf("failed to auth: no token found")
	}

	c.token = t
	return t, nil
}
