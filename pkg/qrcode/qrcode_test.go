package qrcode

import (
	"testing"
)

func TestEncodeURL(t *testing.T) {
	url := "https://example.com/verify/FAC-2026-9901"
	qr, err := Encode(url)
	if err != nil {
		t.Fatalf("Error codificando código QR: %v", err)
	}

	if qr.Size < 21 {
		t.Errorf("El tamaño del QR es inválido: %d", qr.Size)
	}

	// Verificar finders en las esquinas
	// Superior izquierda: (0,0) debe ser negro (true), (0,1) negro, (1,1) blanco, etc.
	if !qr.Matrix[0][0] || !qr.Matrix[0][6] || !qr.Matrix[6][0] {
		t.Errorf("Patrones finder incorrectos en esquinas")
	}

	t.Logf("Código QR generado exitosamente. Dimensión: %dx%d módulos", qr.Size, qr.Size)
}

func BenchmarkQRCodeGeneration(b *testing.B) {
	url := "https://dgii.gov.do/fe/e-NCF?RncEmisor=101010101&RncComprador=202020202&eNCF=E310000000001"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Encode(url)
		if err != nil {
			b.Fatal(err)
		}
	}
}
