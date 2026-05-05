package tests

import (
	"testing"

	"cryptopay"

	"github.com/stretchr/testify/require"
)

func TestCreateStaticWallet(t *testing.T) {
	if !IsIntegration {
		t.Skip("跳过真实接口测试")
	}
	staticWalletReq := &cryptopay.StaticWalletRequest{
		Currency: "TRX",
		Network:  "tron",
		OrderId:  "xxx",
		StaticWalletRequestOptions: &cryptopay.StaticWalletRequestOptions{
			UrlCallback: "https://example.com/cryptopay/callback",
		},
	}

	staticWallet, err := TestClient.CreateStaticWallet(staticWalletReq)
	require.NoError(t, err)
	require.NotEmpty(t, staticWallet)
}
