package main

import "testing"

func TestTwoSum(t *testing.T) {
	root := tn(5, tn(3, tn(2, nil, nil), tn(4, nil, nil)), tn(6, nil, tn(7, nil, nil)))
	cases := []struct {
		target int
		want   bool
	}{
		{9, true}, // 2+7
		{28, false},
		{4, false}, // 2+2 would need the same node twice
		{6, true},  // 2+4
		{13, true}, // 6+7
		{1, false},
	}
	for _, c := range cases {
		if got := TwoSum(root, c.target); got != c.want {
			t.Errorf("TwoSum(%d) = %v, want %v", c.target, got, c.want)
		}
	}
	if TwoSum(nil, 5) {
		t.Error("empty tree has no pairs")
	}
	if TwoSum(tn(3, nil, nil), 6) {
		t.Error("single node cannot pair with itself")
	}
}
