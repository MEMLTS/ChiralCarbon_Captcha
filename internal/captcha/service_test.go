package captcha_test

import (
	"strings"
	"testing"

	"chiralcarboncaptcha/internal/captcha"
)

func TestServiceReturnsCaptchaDTO(t *testing.T) {
	service, err := captcha.NewService()
	if err != nil {
		t.Fatal(err)
	}
	dto, err := service.GetChiralCarbonCaptcha(captcha.Query{Hint: true, Answer: true})
	if err != nil {
		t.Fatal(err)
	}
	if dto.CID == 0 {
		t.Fatal("expected CID")
	}
	if !strings.HasPrefix(dto.Base64, "data:image/png;base64,") {
		t.Fatalf("base64 prefix mismatch: %.32q", dto.Base64)
	}
	if len(dto.Regions) == 0 {
		t.Fatal("expected answer regions")
	}
}

func TestServiceCanHideAnswer(t *testing.T) {
	service, err := captcha.NewService()
	if err != nil {
		t.Fatal(err)
	}
	dto, err := service.GetChiralCarbonCaptcha(captcha.Query{Answer: false})
	if err != nil {
		t.Fatal(err)
	}
	if len(dto.Regions) != 0 {
		t.Fatalf("regions = %v, want hidden", dto.Regions)
	}
}
