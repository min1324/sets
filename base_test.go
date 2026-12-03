package sets

import (
	"testing"
)

func TestUnionScope(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		min1    uint64
		max1    uint64
		min2    uint64
		max2    uint64
		addVal1 []testTyp
		addVal2 []testTyp
		// Named input parameters for target function.
		want []testTyp
		min  testTyp
		max  testTyp
	}{
		// TODO: Add test cases.
		// 不同基数测试
		{"空集对空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{}, []testTyp{}, 0, 0},
		{"非空对空集", 0, 1000, 500, 2000, []testTyp{1, 2, 300, 400, 500}, []testTyp{}, []testTyp{1, 2, 300, 400, 500}, 1, 500},
		{"空集对非空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{500, 1001, 1002}, []testTyp{500, 1001, 1002}, 500, 1002},
		{"非空相等情况", 0, 1000, 500, 2000, []testTyp{500, 1000}, []testTyp{500, 1000}, []testTyp{500, 1000}, 500, 1000},
		{"非空不相等情况", 0, 1000, 500, 2000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 600, 1000, 1001, 2000}, []testTyp{100, 200, 500, 600, 1000, 1001, 2000}, 100, 2000},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{500}, []testTyp{500}, 500, 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a, b Scope[testTyp]
			a.InitRange(tt.min1, tt.max1)
			b.InitRange(tt.min2, tt.max2)
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := UnionScope(&a, &b)
			slice := got.Slice()
			for i := range slice {
				if slice[i] != tt.want[i] {
					t.Logf("a slice:%v", a.Slice())
					t.Logf("b slice:%v", b.Slice())
					t.Errorf("Equal() = %v, want %v", got.Slice(), tt.want)
				}
			}
			min, ok := got.Min()
			max, ok := got.Max()
			if !ok && got.Len() > 0 {
				t.Errorf("got min or max error")
			}
			if min != tt.min {
				t.Errorf("got min error,got:%v, want:%v", min, tt.min)
			}
			if max != tt.max {
				t.Errorf("got max error,got:%v, want:%v", max, tt.max)
			}
		})
	}
}

func TestMuxSet_Diff_Base_Equal(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		min1    uint64
		max1    uint64
		min2    uint64
		max2    uint64
		addVal1 []testTyp
		addVal2 []testTyp
		// Named input parameters for target function.
		want bool
	}{
		// TODO: Add test cases.
		// 不同基数测试
		{"空集对空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{}, true},
		{"非空对空集", 0, 1000, 500, 2000, []testTyp{300, 400, 500}, []testTyp{}, false},
		{"空集对非空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{300, 400, 500}, false},
		{"非空相等情况", 0, 512, 65, 216, []testTyp{66, 67, 127, 128, 129, 215, 216}, []testTyp{66, 67, 127, 128, 129, 215, 216}, true},
		{"非空不相等情况", 0, 512, 65, 216, []testTyp{63, 64, 65, 215, 216}, []testTyp{64, 65, 215, 216, 217}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var src, dst Scope[testTyp]
			src.InitRange(tt.min1, tt.max1)
			dst.InitRange(tt.min2, tt.max2)
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.Equal(&dst)
			if got != tt.want {
				t.Logf("a slice:%v", src.Slice())
				t.Logf("b slice:%v", dst.Slice())
				t.Errorf("Equal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMuxSet_Diff_Base_SubSet(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		min1    uint64
		max1    uint64
		min2    uint64
		max2    uint64
		addVal1 []testTyp
		addVal2 []testTyp
		// Named input parameters for target function.
		want bool
	}{
		// TODO: Add test cases.
		// 不同基数测试
		{"空集对空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{}, true},
		{"非空对空集", 0, 1000, 500, 2000, []testTyp{300, 400, 500}, []testTyp{}, false},
		{"空集对非空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{300, 400, 500}, true},
		{"非空子集", 0, 512, 65, 216, []testTyp{66, 129, 215, 216}, []testTyp{66, 67, 127, 128, 129, 215, 216}, true},
		{"非空非子集", 0, 512, 65, 216, []testTyp{63, 64, 216}, []testTyp{64, 65, 215, 216, 217}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var src, dst Scope[testTyp]
			src.InitRange(tt.min1, tt.max1)
			dst.InitRange(tt.min2, tt.max2)
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.IsSubset(&dst)
			if got != tt.want {
				t.Logf("a slice:%v", src.Slice())
				t.Logf("b slice:%v", dst.Slice())
				t.Errorf("Equal() = %v, want %v", got, tt.want)
			}
		})
	}
}
