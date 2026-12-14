package egais

import (
	"net/http"
	"time"
)

type Client struct {
	url        string
	httpClient *http.Client
	token      string
}

func NewClient(url string) *Client {
	return &Client{
		url: url,
		httpClient: &http.Client{
			Timeout: time.Second * 10,
		},
	}
}
