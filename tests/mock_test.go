package tests

import (
	"bytes"
	"cryptopay"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type mockTransport struct {
	response *http.Response
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return m.response, nil
}

func TestMockCreateInvoice(t *testing.T) {
	mockResponse := `{
		"state": 0,
		"result": {
			"uuid": "mock-uuid",
			"order_id": "mock-order",
			"amount": "10.00",
			"status": "paid"
		}
	}`

	client := &http.Client{
		Transport: &mockTransport{
			response: &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(bytes.NewBufferString(mockResponse)),
				Header:     make(http.Header),
			},
		},
	}

	sdk := cryptopay.New(client, "m123", "p123", "out123")
	invoice, err := sdk.CreateInvoice(&cryptopay.InvoiceRequest{
		Amount: "10",
		Currency: "USD",
	})

	require.NoError(t, err)
	require.NotNil(t, invoice)
	require.Equal(t, "mock-uuid", invoice.UUID)
}
