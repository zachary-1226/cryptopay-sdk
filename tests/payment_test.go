package tests

import (
	"testing"
	"time"

	"cryptopay"

	"github.com/stretchr/testify/require"
)

func createTestInvoice(t *testing.T) *cryptopay.Payment {
	if !IsIntegration {
		t.Skip("跳过真实接口测试")
	}
	invoiceReq := &cryptopay.InvoiceRequest{
		Amount:   "10",
		Currency: "USD",
		OrderId:  "xxy",
		InvoiceRequestOptions: &cryptopay.InvoiceRequestOptions{
			Network:     "tron",
			UrlCallback: "https://example.com/cryptopay/callback",
		},
	}
	invoice, err := TestClient.CreateInvoice(invoiceReq)
	require.NoError(t, err)
	require.NotEmpty(t, invoice)

	return invoice
}

func TestCreateInvoice(t *testing.T) {
	createTestInvoice(t)
}

func TestGenerateInvoiceQRCode(t *testing.T) {
	invoice := createTestInvoice(t)
	qrCode, err := TestClient.GeneratePaymentQRCode(invoice.UUID)
	require.NoError(t, err)
	require.NotEmpty(t, qrCode)
}

func TestGetPaymentInfo(t *testing.T) {
	invoice := createTestInvoice(t)
	payment, err := TestClient.GetPaymentInfo(&cryptopay.PaymentInfoRequest{PaymentUUID: invoice.UUID})
	require.NoError(t, err)
	require.NotEmpty(t, payment)
}

func TestGeyPaymentHistory(t *testing.T) {
	if !IsIntegration {
		t.Skip("跳过真实接口测试")
	}
	payments, err := TestClient.GetPaymentHistory(time.Now(), time.Now())
	require.NoError(t, err)
	require.NotEmpty(t, payments)
}
