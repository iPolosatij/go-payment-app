package robokassa

import (
	"crypto/md5"
	"fmt"
	"net/url"
	"os"
	"strconv"

	"github.com/google/uuid"
)

type RobokassaClient struct {
	Login     string
	Password1 string
	Password2 string
	TestMode  bool
}

func NewRobokassaClient() *RobokassaClient {
	testMode, _ := strconv.ParseBool(os.Getenv("ROBOKASSA_TEST_MODE"))
	return &RobokassaClient{
		Login:     os.Getenv("ROBOKASSA_LOGIN"),
		Password1: os.Getenv("ROBOKASSA_PASSWORD1"),
		Password2: os.Getenv("ROBOKASSA_PASSWORD2"),
		TestMode:  testMode,
	}
}

func (r *RobokassaClient) GeneratePaymentURL(invoiceID string, amount float64, description string) string {
	baseURL := "https://auth.robokassa.ru/Merchant/Index.aspx"
	if r.TestMode {
		baseURL = "https://auth.robokassa.ru/Merchant/Index.aspx?IsTest=1"
	}

	invID := invoiceID
	if invID == "" {
		invID = uuid.New().String()
	}

	amountStr := fmt.Sprintf("%.2f", amount)

	signatureValue := fmt.Sprintf("%s:%s:%s:%s", r.Login, amountStr, invID, r.Password1)
	signature := fmt.Sprintf("%x", md5.Sum([]byte(signatureValue)))

	params := url.Values{}
	params.Add("MerchantLogin", r.Login)
	params.Add("OutSum", amountStr)
	params.Add("InvId", invID)
	params.Add("Description", description)
	params.Add("SignatureValue", signature)
	params.Add("IsTest", strconv.Itoa(boolToInt(r.TestMode)))

	return baseURL + "?" + params.Encode()
}

func (r *RobokassaClient) ValidateResult(params map[string]string) bool {
	outSum := params["OutSum"]
	invId := params["InvId"]
	signature := params["SignatureValue"]

	expectedSignature := fmt.Sprintf("%x", md5.Sum([]byte(outSum+":"+invId+":"+r.Password2)))
	return signature == expectedSignature
}

func (r *RobokassaClient) ValidateSuccess(params map[string]string) bool {
	outSum := params["OutSum"]
	invId := params["InvId"]
	signature := params["SignatureValue"]

	expectedSignature := fmt.Sprintf("%x", md5.Sum([]byte(outSum+":"+invId+":"+r.Password1)))
	return signature == expectedSignature
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
