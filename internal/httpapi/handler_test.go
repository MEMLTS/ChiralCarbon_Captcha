package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"chiralcarboncaptcha/internal/captcha"
	"chiralcarboncaptcha/internal/httpapi"
)

func TestHandlerPostCaptcha(t *testing.T) {
	service, err := captcha.NewService()
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	httpapi.NewHandler(service).Register(mux)

	req := httptest.NewRequest(http.MethodPost, "/captcha/chiralCarbon/getChiralCarbonCaptcha", strings.NewReader(`{"hint":true,"answer":true}`))
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
	}
	var body struct {
		Status bool `json:"status"`
		Code   int  `json:"code"`
		Data   struct {
			Data captcha.DTO `json:"data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Status || body.Code != http.StatusOK {
		t.Fatalf("response status/code = %v/%d", body.Status, body.Code)
	}
	if body.Data.Data.CID == 0 || !strings.HasPrefix(body.Data.Data.Base64, "data:image/png;base64,") {
		t.Fatalf("invalid dto: %+v", body.Data.Data)
	}
}
