// Package cryptopay provides a Go wrapper for the CryptoPay API.
// Author: Zachary
// Version: 1.0.0

package cryptopay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const APIURL = "https://api.cryptomus.com/v1"

type Client struct {
	merchant      string
	paymentApiKey string
	payoutApiKey  string
	client        *http.Client
}

func New(client *http.Client, merchant, paymentApiKey, payoutApiKey string) *Client {
	return &Client{
		client:        client,
		merchant:      merchant,
		paymentApiKey: paymentApiKey,
		payoutApiKey:  payoutApiKey,
	}
}

func (c *Client) fetch(method string, endpoint string, payload any) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	sign := c.signRequest(c.paymentApiKey, body)
	req, err := http.NewRequest(method, APIURL+endpoint, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("merchant", c.merchant)
	req.Header.Set("sign", sign)
	res, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return res, fmt.Errorf("api request failed with status: %d", res.StatusCode)
	}

	return res, nil
}
