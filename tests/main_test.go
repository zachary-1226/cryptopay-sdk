package tests

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"cryptopay"
)

var TestClient *cryptopay.Client
var IsIntegration bool

func TestMain(m *testing.M) {
	fmt.Println("Zachary 的本地服务测试已启动，一切正常...")
	httpClient := http.Client{}
	merchant := os.Getenv("CRYPTOMUS_MERCHANT")
	paymentAPIKey := os.Getenv("CRYPTOMUS_PAYMENT_KEY")
	payoutAPIKey := os.Getenv("CRYPTOMUS_PAYOUT_KEY")

	if merchant == "" || paymentAPIKey == "" {
		fmt.Println("未检测到 API 密钥，将跳过真实接口测试，仅运行 Mock 测试。")
		IsIntegration = false
	} else {
		IsIntegration = true
	}

	TestClient = cryptopay.New(&httpClient, merchant, paymentAPIKey, payoutAPIKey)

	os.Exit(m.Run())
}
