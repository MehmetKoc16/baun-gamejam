package feature_test

import (
	"testing"

	"app/tests"
)

func TestAPISurumBilgisiKamuyaAcikDegil(t *testing.T) {
	// NEDEN: Çerçeve sürümünü açıklamak saldırgana bilinen açıkları hedefleme kolaylığı verir
	// (ASVS V14.3.3); şablondan gelen /api/version ucu kaldırıldı.
	client := tests.New(t)

	client.GetJSON("/api/version").AssertNotFound()
}
