package services

import (
	"testing"
)

func TestZiyaretciIPAdresiMaskelenir(t *testing.T) {
	// NEDEN: Örnek hesabı paylaşan yabancılar birbirinin tam adresini görmemeli; gerçek kurulumda yönetici görmeli.
	for adres, beklenen := range map[string]string{
		"203.0.113.10": "203.0.*.*", "::ffff:203.0.113.10": "203.0.*.*", "2001:db8:1:2::5": "2001:0db8:*", "bozuk": "gizli",
	} {
		t.Setenv("DEMO_SIFIRLA", "true")
		if got := maskVisitorIP(&adres); *got != beklenen {
			t.Errorf("%s: %s, %s bekleniyordu", adres, *got, beklenen)
		}
		t.Setenv("DEMO_SIFIRLA", "false")
		if got := maskVisitorIP(&adres); *got != adres {
			t.Errorf("demo kapalıyken %s maskelendi", adres)
		}
	}
	if maskVisitorIP(nil) != nil {
		t.Error("boş adres değişti")
	}
}
