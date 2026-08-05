package calculator

import "testing"

func check(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Error("出现错误了")
	}
}

func TestAdd(t *testing.T) {
	check(t, Add(1, 2), 5)
}
