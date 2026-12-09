package domain

import "testing"

func TestPageOffset(t *testing.T) {
	if got := PageOffset(2, 10); got != 20 {
		t.Errorf("PageOffset(2, 10) = %d, want 20", got)
	}
}
