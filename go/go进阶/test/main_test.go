package main

import "testing"

func TestAdd(t *testing.T) {
	res := Add(1, 3)
	want := 4
	if res != want {
		t.Errorf("Add(2,3) 期望=%d,实际=%d", want, res)
	}
}

func TestIsEven(t *testing.T) {
	if !IsEven(4) {
		t.Errorf("4应该是偶数")
	}
	if IsEven(5) {
		t.Errorf("5不是偶数")
	}
}
