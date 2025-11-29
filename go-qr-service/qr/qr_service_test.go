package qr

import "testing"

func TestQRDecomposition(t *testing.T) {
	A := Matrix{
		{1, 2},
		{3, 4},
		{5, 6},
	}

	Q, R, err := QRDecomposition(A)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(Q) == 0 || len(R) == 0 {
		t.Fatalf("Q or R is empty")
	}

	if len(R) != 2 {
		t.Fatalf("R should be 2x2")
	}
}
