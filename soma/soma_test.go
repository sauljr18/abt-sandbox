package soma

import "testing"

func TestSoma(t *testing.T) {
	if got := Soma(2, 3); got != 5 {
		t.Fatalf("Soma(2, 3) = %d, quero 5", got)
	}
}
