package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestAPISurumBilgisiniDondurur(t *testing.T) {
	// NEDEN: Kimlik değişiklikleri mevcut sürüm uç noktasını etkilememeli.
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}
