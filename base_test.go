package sets

import "testing"

func TestUnionScope(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		min1    testTyp
		max1    testTyp
		min2    testTyp
		max2    testTyp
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
		{"相等情况", 0, 1000, 500, 2000, []testTyp{500, 1000}, []testTyp{500, 1000}, []testTyp{500, 1000}, 500, 1000},
		{"有交集情况", 0, 1000, 500, 2000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 600, 1000, 1001, 2000}, []testTyp{100, 200, 500, 600, 1000, 1001, 2000}, 100, 2000},
		{"无交集情况", 0, 1000, 500, 2000, []testTyp{100, 200, 500, 1000}, []testTyp{600, 1001, 2000},
			[]testTyp{100, 200, 500, 600, 1000, 1001, 2000}, 100, 2000},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{500}, []testTyp{500}, 500, 500},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{600}, []testTyp{500, 600}, 500, 600},

		// 更换范围
		{"有交集情况", 500, 2000, 0, 1000, []testTyp{500, 600, 1000, 2000}, []testTyp{400, 500, 1000}, []testTyp{400, 500, 600, 1000, 2000}, 400, 2000},
		{"没有交集情况", 500, 2000, 0, 1000, []testTyp{1000, 2000}, []testTyp{400, 500, 900}, []testTyp{400, 500, 900, 1000, 2000}, 400, 2000},

		{"负数基数", -1000, 0, -500, 2000, []testTyp{-500, -100}, []testTyp{-500, -100}, []testTyp{-500, -100}, -500, -100},
		{"负数有交集情况", -1000, 0, -500, 2000, []testTyp{-1000, -500, -100}, []testTyp{-500, -100, 1000}, []testTyp{-1000, -500, -100, 1000}, -1000, 1000},
		{"负数无交集情况", -1000, 0, -500, 2000, []testTyp{-1000, -500, -100}, []testTyp{1000}, []testTyp{-1000, -500, -100, 1000}, -1000, 1000},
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
			min, ok := got.Min()
			max, ok := got.Max()
			if !ok && got.Len() > 0 {
				t.Errorf("got min or max error")
			}
			if min != tt.min && ok {
				t.Errorf("got min error,got:%v, want:%v", min, tt.min)
			}
			if max != tt.max && ok {
				t.Errorf("got max error,got:%v, want:%v", max, tt.max)
			}

			for i := range slice {
				if slice[i] != tt.want[i] {
					t.Logf("a slice:%v", a.Slice())
					t.Logf("b slice:%v", b.Slice())
					t.Errorf("Equal() = %v, want %v", got.Slice(), tt.want)
				}
			}
		})
	}
	// 与自身求并集
	var a Scope[testTyp]
	a.InitRange(0, 1000)
	for i := 0; i < 1000; i++ {
		a.Add(i)
	}
	got := UnionScope(&a, &a)
	if got.Len() != 1000 {
		t.Errorf("UnionScope(a,a) got len error,got:%v, want:%v", got.Len(), 1000)
	}
}

func TestInsertionScope(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		min1    testTyp
		max1    testTyp
		min2    testTyp
		max2    testTyp
		addVal1 []testTyp
		addVal2 []testTyp
		// Named input parameters for target function.
		want []testTyp
		min  testTyp
		max  testTyp
	}{
		// TODO: Add test cases.
		{"空集对空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{}, []testTyp{}, 0, 0},
		{"非空对空集", 0, 1000, 500, 2000, []testTyp{1, 2, 300, 400, 500}, []testTyp{}, []testTyp{}, 0, 0},
		{"空集对非空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{500, 1001, 1002}, []testTyp{}, 0, 0},
		{"相等情况", 0, 1000, 500, 2000, []testTyp{500, 1000}, []testTyp{500, 1000}, []testTyp{500, 1000}, 500, 1000},
		{"有交集情况", 0, 1000, 500, 2000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 600, 1000, 1001, 2000}, []testTyp{500, 1000}, 500, 1000},
		{"没有交集情况", 0, 1000, 500, 2000, []testTyp{1000, 1100, 2000}, []testTyp{400, 500}, []testTyp{}, 0, 0},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{500}, []testTyp{500}, 500, 500},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{600}, []testTyp{}, 0, 0},

		// 更换范围
		{"有交集情况", 500, 2000, 0, 1000, []testTyp{500, 600, 1000, 2000}, []testTyp{400, 500, 1000}, []testTyp{500, 1000}, 500, 1000},
		{"没有交集情况", 500, 2000, 0, 1000, []testTyp{1000, 1100, 2000}, []testTyp{400, 500}, []testTyp{}, 0, 0},

		// 负数
		{"负数基数", -1000, 0, -500, 2000, []testTyp{-500, -100}, []testTyp{-500, -100}, []testTyp{-500, -100}, -500, -100},
		{"负数有交集情况", -1000, 500, -500, 2000, []testTyp{-500, -400, -300, -200, -100}, []testTyp{-300, -200, -100, 0, 100, 200, 300, 400, 500},
			[]testTyp{-300, -200, -100}, -300, -100},
		{"负数没交集情况", -1000, 500, -500, 2000, []testTyp{-500, -400, -300, -200, -100}, []testTyp{0, 100, 200, 300, 400, 500}, []testTyp{}, 0, 0},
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
			got := IntersectionScope(&a, &b)
			min, ok := got.Min()
			max, ok := got.Max()
			slice := got.Slice()
			if !ok && got.Len() > 0 {
				t.Errorf("got min or max error")
			}
			if min != tt.min && ok {
				t.Errorf("got min error,got:%v, want:%v", min, tt.min)
			}
			if max != tt.max && ok {
				t.Errorf("got max error,got:%v, want:%v", max, tt.max)
			}
			if len(slice) != len(tt.want) {
				t.Logf("a slice:%v", a.Slice())
				t.Logf("b slice:%v", b.Slice())
				t.Errorf("got slice length error,got:%v, want:%v,slice:%v", len(slice), len(tt.want), slice)
			}

			for i := range slice {
				if slice[i] != tt.want[i] {
					t.Logf("a slice:%v", a.Slice())
					t.Logf("b slice:%v", b.Slice())
					t.Errorf("Equal() = %v, want %v", got.Slice(), tt.want)
				}
			}
		})
	}
	// 与自身求交集
	var a Scope[testTyp]
	a.InitRange(0, 1000)
	for i := 0; i < 1000; i++ {
		a.Add(i)
	}
	got := IntersectionScope(&a, &a)
	if got.Len() != 1000 {
		t.Errorf("IntersectionScope(a,a) got len error,got:%v, want:%v", got.Len(), 1000)
	}
}

func TestDifferenceScope(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		min1    testTyp
		max1    testTyp
		min2    testTyp
		max2    testTyp
		addVal1 []testTyp
		addVal2 []testTyp
		// Named input parameters for target function.
		want []testTyp
		min  testTyp
		max  testTyp
	}{
		// TODO: Add test cases.
		{"空集对空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{}, []testTyp{}, 0, 0},
		{"非空对空集", 0, 1000, 500, 2000, []testTyp{1, 2, 300, 400, 500}, []testTyp{}, []testTyp{1, 2, 300, 400, 500}, 1, 500},
		{"空集对非空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{500, 1001, 1002}, []testTyp{}, 0, 0},
		{"相等情况", 0, 1000, 500, 2000, []testTyp{500, 1000}, []testTyp{500, 1000}, []testTyp{}, 0, 0},
		{"有交集情况", 0, 1000, 500, 2000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 600, 1000, 1001, 2000}, []testTyp{100, 200}, 100, 200},
		{"没有交集情况", 0, 1000, 500, 2000, []testTyp{400, 500, 800}, []testTyp{600, 700, 1100}, []testTyp{400, 500, 800}, 400, 800},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{500}, []testTyp{}, 0, 0},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{600}, []testTyp{500}, 500, 500},

		// 更换范围
		{"有交集情况", 500, 2000, 0, 1000, []testTyp{500, 600, 1000, 2000}, []testTyp{400, 500, 1000}, []testTyp{600, 2000}, 600, 2000},
		{"没有交集情况", 500, 2000, 0, 1000, []testTyp{1000, 1100, 2000}, []testTyp{400, 500}, []testTyp{1000, 1100, 2000}, 1000, 2000},

		// 负数
		{"负数基数", -1000, 0, -500, 2000, []testTyp{-500, -100}, []testTyp{-500, -100}, []testTyp{}, 0, 0},
		{"负数有交集情况", -1000, 500, -500, 2000, []testTyp{-500, -400, -300, -200, -100}, []testTyp{-300, -200, -100, 0, 100, 200, 300, 400, 500},
			[]testTyp{-500, -400}, -500, -400},
		{"负数没交集情况", -1000, 500, -500, 2000, []testTyp{-500, -400, -300, -200, -100}, []testTyp{0, 100, 200, 300, 400, 500},
			[]testTyp{-500, -400, -300, -200, -100}, -500, -100},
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
			got := DifferenceScope(&a, &b)
			min, ok := got.Min()
			max, ok := got.Max()
			slice := got.Slice()
			if !ok && got.Len() > 0 {
				t.Errorf("got min or max error")
			}
			if min != tt.min && ok {
				t.Errorf("got min error,got:%v, want:%v", min, tt.min)
			}
			if max != tt.max && ok {
				t.Errorf("got max error,got:%v, want:%v", max, tt.max)
			}
			if len(slice) != len(tt.want) {
				t.Logf("a slice:%v", a.Slice())
				t.Logf("b slice:%v", b.Slice())
				t.Errorf("got slice length error,got:%v, want:%v,slice:%v", len(slice), len(tt.want), slice)
			}

			t.Logf("slice:%v", slice)
			for i := range slice {
				if slice[i] != tt.want[i] {
					t.Logf("a slice:%v", a.Slice())
					t.Logf("b slice:%v", b.Slice())
					t.Errorf("Equal() = %v, want %v", got.Slice(), tt.want)
				}
			}
		})
	}
	// 与自身求差集
	var a Scope[testTyp]
	a.InitRange(0, 1000)
	for i := 0; i < 1000; i++ {
		a.Add(i)
	}
	got := DifferenceScope(&a, &a)
	if got.Len() != 0 {
		t.Errorf("DifferenceScope(a,a) got len error,got:%v, want:%v", got.Len(), 0)
	}
}

func TestComplementScope(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		min1    testTyp
		max1    testTyp
		min2    testTyp
		max2    testTyp
		addVal1 []testTyp
		addVal2 []testTyp
		// Named input parameters for target function.
		want []testTyp
		min  testTyp
		max  testTyp
	}{
		// TODO: Add test cases.
		{"空集对空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{}, []testTyp{}, 0, 0},
		{"非空对空集", 0, 1000, 500, 2000, []testTyp{1, 2, 300, 400, 500}, []testTyp{}, []testTyp{1, 2, 300, 400, 500}, 1, 500},
		{"空集对非空集", 0, 1000, 500, 2000, []testTyp{}, []testTyp{500, 1001, 1002}, []testTyp{500, 1001, 1002}, 500, 1002},
		{"相等情况", 0, 1000, 500, 2000, []testTyp{500, 1000}, []testTyp{500, 1000}, []testTyp{}, 0, 0},
		{"相等情况", 0, 1000, 500, 2000, []testTyp{500, 1000}, []testTyp{500, 1000}, []testTyp{}, 0, 0},
		{"有交集情况", 0, 1000, 500, 2000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 600, 1000, 1001, 2000}, []testTyp{100, 200, 600, 1001, 2000}, 100, 2000},
		{"没有交集情况", 0, 1000, 500, 2000, []testTyp{400, 500, 800}, []testTyp{600, 700, 1100}, []testTyp{400, 500, 600, 700, 800, 1100}, 400, 1100},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{500}, []testTyp{}, 0, 0},
		{"只有一个元素", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{600}, []testTyp{500, 600}, 500, 600},

		// 更换范围
		{"有交集情况", 500, 2000, 0, 1000, []testTyp{500, 600, 1000, 2000}, []testTyp{400, 500, 1000}, []testTyp{400, 600, 2000}, 400, 2000},
		{"没有交集情况", 500, 2000, 0, 1000, []testTyp{1000, 1100, 2000}, []testTyp{400, 500}, []testTyp{400, 500, 1000, 1100, 2000}, 400, 2000},

		// 负数
		{"负数基数", -1000, 0, -500, 2000, []testTyp{-500, -100}, []testTyp{-500, -100}, []testTyp{}, 0, 0},
		{"负数有交集情况", -1000, 500, -500, 2000, []testTyp{-500, -400, -300, -200, -100}, []testTyp{-300, -200, -100, 0, 100, 500},
			[]testTyp{-500, -400, 0, 100, 500}, -500, 500},
		{"负数没交集情况", -1000, 500, -500, 2000, []testTyp{-500, -400, -300, -200, -100}, []testTyp{0, 100, 200, 300, 400, 500},
			[]testTyp{-500, -400, -300, -200, -100, 0, 100, 200, 300, 400, 500}, -500, 500},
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
			got := ComplementScope(&a, &b)
			min, ok := got.Min()
			max, ok := got.Max()
			slice := got.Slice()
			if !ok && got.Len() > 0 {
				t.Errorf("got min or max error")
			}
			if min != tt.min && ok {
				t.Errorf("got min error,got:%v, want:%v", min, tt.min)
			}
			if max != tt.max && ok {
				t.Errorf("got max error,got:%v, want:%v", max, tt.max)
			}
			if len(slice) != len(tt.want) {
				t.Logf("a slice:%v", a.Slice())
				t.Logf("b slice:%v", b.Slice())
				t.Errorf("got slice length error,got:%v, want:%v,slice:%v", len(slice), len(tt.want), slice)
			}

			for i := range slice {
				if slice[i] != tt.want[i] {
					t.Logf("a slice:%v", a.Slice())
					t.Logf("b slice:%v", b.Slice())
					t.Errorf("Equal() = %v, want %v", got.Slice(), tt.want)
				}
			}
		})
	}
	// 与自身求补集
	var a Scope[testTyp]
	a.InitRange(0, 1000)
	for i := 0; i < 1000; i++ {
		a.Add(i)
	}
	got := ComplementScope(&a, &a)
	if got.Len() != 0 {
		t.Errorf("ComplementScope(a,a) got len error,got:%v, want:%v", got.Len(), 0)
	}
}

func TestMuxSet_Diff_Base_SubSet(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		min1    testTyp
		max1    testTyp
		min2    testTyp
		max2    testTyp
		addVal1 []testTyp
		addVal2 []testTyp
		// Named input parameters for target function.
		want bool
	}{
		// TODO: Add test cases.
		// 不同基数测试
		{"空集对空集-是", 0, 1000, 500, 2000, []testTyp{}, []testTyp{}, true},
		{"非空对空集-否", 0, 1000, 500, 2000, []testTyp{300, 400, 500}, []testTyp{}, false},
		{"空集对非空集-是", 0, 1000, 500, 2000, []testTyp{}, []testTyp{300, 400, 500}, true},
		{"非空相等情况-是", 0, 1000, 500, 2000, []testTyp{500, 1000}, []testTyp{500, 1000}, true},
		{"非空不相等情况--否", 0, 1000, 500, 2000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 1000, 1001, 2000}, false},
		{"非空不相等情况--是", 0, 1000, 500, 2000, []testTyp{500, 1000},
			[]testTyp{500, 1000, 1001, 2000}, true},
		{"只有一个元素--是", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{500}, true},
		{"只有一个元素--否", 0, 1000, 500, 2000, []testTyp{500}, []testTyp{600}, false},

		// 更换范围
		{"非空不相等情况--是", 500, 2000, 0, 1000, []testTyp{500, 600}, []testTyp{400, 500, 600, 1000}, true},
		{"非空不相等情况--否", 500, 2000, 0, 1000, []testTyp{500, 1000, 2000}, []testTyp{400, 500, 1000}, false},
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
				t.Errorf("IsSubset() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScope_BatchAdd(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		min     testTyp
		max     testTyp
		addVal  []testTyp
		wantval []testTyp
		want    int
	}{
		// TODO: Add test cases.
		{"空集", 0, 1000, []testTyp{}, []testTyp{}, 0},
		{"非空集", 0, 1000, []testTyp{1, 2, 300, 400, 500}, []testTyp{1, 2, 300, 400, 500}, 5},
		{"只有一个元素", 0, 1000, []testTyp{500}, []testTyp{500}, 1},
		{"超出范围", 0, 1000, []testTyp{500, 1001, 1002}, []testTyp{500}, 1},

		{"基数不为0", 800, 1200, []testTyp{800, 900, 1000, 1100, 1200}, []testTyp{800, 900, 1000, 1100, 1200}, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var s Scope[testTyp]
			s.InitRange(tt.min, tt.max)
			got := s.BatchAdd(tt.addVal...)
			slice := s.Slice()
			if got != tt.want {
				t.Errorf("BatchAdd() = %v, want %v,slice:%v", got, tt.want, slice)
			}
			if len(slice) != len(tt.wantval) {
				t.Logf("a slice:%v", slice)
				t.Errorf("got slice length error,got:%v, want:%v", len(slice), len(tt.wantval))
			}
			for i := range slice {
				if slice[i] != tt.wantval[i] {
					t.Logf("add slice:%v", slice)
					t.Errorf("got slice error,got:%v, want:%v", slice[i], tt.wantval[i])
				}
			}
		})
	}
	// 未初始化批量入队
	var s Scope[int]
	got := s.BatchAdd(1, 2, 3, 20, 50, 100, 120)
	if got != 7 {
		t.Errorf("BatchAdd() = %v, want %v", got, 7)
	}
	slice := s.Slice()
	if len(slice) != 7 {
		t.Errorf("got slice length error,got:%v, want:{1, 2, 3, 20, 50, 100, 120}", len(slice))
	}
}

func TestScope_Contains(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		min    testTyp
		max    testTyp
		addVal []testTyp
		vals   []testTyp
		want   bool
	}{
		// TODO: Add test cases.
		{"空集对空集", 0, 1000, []testTyp{}, []testTyp{}, true},
		{"非空对空集", 0, 1000, []testTyp{1, 2, 300, 400, 500}, []testTyp{}, true},
		{"空集对非空集", 0, 1000, []testTyp{}, []testTyp{500, 1001, 1002}, false},
		{"非空包含情况", 0, 1000, []testTyp{500, 1000}, []testTyp{500, 1000}, true},
		{"非空不包含情况", 0, 1000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 1000, 1001, 2000}, false},
		{"非空包含情况", 0, 1000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 1000}, true},
		{"只有一个元素", 0, 1000, []testTyp{500}, []testTyp{500}, true},
		{"只有一个元素", 0, 1000, []testTyp{500}, []testTyp{600}, false},

		// 基数不为0
		{"基数不为0", 800, 1200, []testTyp{800, 900, 1000, 1100, 1200}, []testTyp{800, 900, 1000}, true},
		{"基数不为0", 800, 1200, []testTyp{800, 900, 1000, 1100, 1200}, []testTyp{800, 900, 1001}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var s Scope[testTyp]
			s.InitRange(tt.min, tt.max)
			if got := s.BatchAdd(tt.addVal...); got != len(tt.addVal) {
				t.Errorf("BatchAdd() = %v, want %v,slice:%v", got, len(tt.addVal), s.Slice())
			}
			got := s.Contains(tt.vals...)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("Contains() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScope_BatchRemove(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		min    testTyp
		max    testTyp
		addVal []testTyp
		vals   []testTyp
		res    []testTyp
		want   int
	}{
		// TODO: Add test cases.
		{"空集", 0, 1000, []testTyp{}, []testTyp{}, []testTyp{}, 0},
		{"非空包含情况", 0, 1000, []testTyp{1, 2, 300, 400, 500}, []testTyp{300, 400, 500}, []testTyp{1, 2}, 3},
		{"非空不包含情况", 0, 1000, []testTyp{100, 200, 500, 1000},
			[]testTyp{555, 556}, []testTyp{100, 200, 500, 1000}, 0},
		{"非空包含情况", 0, 1000, []testTyp{100, 200, 500, 1000},
			[]testTyp{500, 1000}, []testTyp{100, 200}, 2},
		{"只有一个元素--是", 0, 1000, []testTyp{500}, []testTyp{500}, []testTyp{}, 1},
		{"只有一个元素--否", 0, 1000, []testTyp{500}, []testTyp{600}, []testTyp{500}, 0},
		{"超出范围", 0, 1000, []testTyp{500, 600, 700}, []testTyp{1100, 1200}, []testTyp{500, 600, 700}, 0},

		// 基数不为0
		{"基数不为0", 800, 1200, []testTyp{800, 900, 1000, 1100, 1200}, []testTyp{800, 900, 1000}, []testTyp{1100, 1200}, 3},
		{"基数不为0", 800, 1200, []testTyp{800, 900, 1000, 1100, 1200}, []testTyp{800, 900, 1001}, []testTyp{1000, 1100, 1200}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var s Scope[testTyp]
			s.InitRange(tt.min, tt.max)
			s.BatchAdd(tt.addVal...)

			got := s.BatchRemove(tt.vals...)
			slice := s.Slice()
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("Contains() = %v, want %v,slice:%v", got, tt.want, slice)
			}
			if len(slice) != len(tt.res) {
				t.Logf("a slice:%v", slice)
				t.Errorf("got slice length error,got:%v, want:%v", len(slice), len(tt.res))
			}
			for i := range slice {
				if slice[i] != tt.res[i] {
					t.Logf("add slice:%v", slice)
					t.Errorf("got slice error,got:%v, want:%v", slice[i], tt.res[i])
				}
			}
		})
	}
}

func TestScope_Base_Max(t *testing.T) {
	// 基数不为0的大小测试
	var s Scope[int]
	s.InitRange(500, 1000)
	// got, ok := s.Max()
	// if ok {
	// 	t.Errorf("Max(nil) = %v, want %v", true, false)
	// }
	// if got != 0 {
	// 	t.Errorf("Max(nil) = %v, want %v", got, 0)
	// }
	s.Add(600)
	got, ok := s.Max()
	if !ok {
		t.Errorf("Max(600) = %v, want %v", ok, true)
	}
	if got != 600 {
		t.Errorf("Max(600) = %v, want %v", got, 600)
	}
}

func TestScope_Diff_Base_Equal(t *testing.T) {
	var a, b Scope[int]
	a.InitRange(500, 1500)
	b.InitRange(0, 1000)
	for i := 500; i < 1000; i++ {
		a.Add(i)
		b.Add(i)
	}
	got := a.Equal(&b)
	if !got {
		t.Errorf("Equal() = %v, want %v", got, true)
	}
	a.BatchRemove(700, 701, 702, 800)
	got = a.Equal(&b)
	if got {
		t.Logf("a:%v", a.Slice())
		t.Logf("b:%v", b.Slice())
		t.Errorf("Equal() = %v, want %v,", got, false)
	}
	b.BatchRemove(700, 701, 702, 800)
	got = b.Equal(&a)
	if !got {
		t.Errorf("Equal() = %v, want %v", got, true)
	}
}

func TestScope_Range(t *testing.T) {
	type testTyp = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		min     testTyp
		max     testTyp
		addVal  []testTyp
		left    testTyp
		right   testTyp
		wantval []testTyp
	}{
		// TODO: Add test cases.
		{"空集", 0, 1000, []testTyp{}, 0, 0, []testTyp{}},
		{"正常范围", 0, 1000, []testTyp{500, 600, 700, 800, 900, 1000}, 0, 1000, []testTyp{500, 600, 700, 800, 900, 1000}},
		{"左侧超出范围", 0, 1000, []testTyp{500, 600, 700, 800, 900, 1000}, -100, 700, []testTyp{500, 600, 700}},

		{"空集", 500, 1000, []testTyp{}, 0, 1000, []testTyp{}},
		{"正常范围", 500, 1000, []testTyp{500, 600, 700, 800, 900, 1000}, 500, 800, []testTyp{500, 600, 700, 800}},
		{"左侧超出范围", 500, 1000, []testTyp{500, 600, 700, 800, 900, 1000}, 0, 700, []testTyp{500, 600, 700}},
		{"右侧超出范围", 500, 1000, []testTyp{500, 600, 700, 800, 900, 1000}, 800, 1500, []testTyp{800, 900, 1000}},
		{"左右超出范围", 500, 1000, []testTyp{500, 600, 700, 800, 900, 1000}, 0, 1500, []testTyp{500, 600, 700, 800, 900, 1000}},
		{"右侧小于范围", 500, 1000, []testTyp{500, 600, 700, 800, 900, 1000}, 0, 499, []testTyp{}},
		{"左侧大于范围", 500, 1000, []testTyp{500, 600, 700, 800, 900, 1000}, 1001, 1500, []testTyp{}},

		{"负数测试", -1000, 0, []testTyp{-1000, -900, -800, -700, -600, -500}, -1000, 0, []testTyp{-1000, -900, -800, -700, -600, -500}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var s Scope[testTyp]
			s.InitRange(tt.min, tt.max)
			if got := s.BatchAdd(tt.addVal...); got != len(tt.addVal) {
				t.Errorf("BatchAdd() = %v, want %v,slice:%v", got, len(tt.addVal), s.Slice())
			}
			got := s.Range(tt.left, tt.right)
			// TODO: update the condition below to compare got with tt.want.
			if len(got) != len(tt.wantval) {
				t.Errorf("Range() len = %v, want %v", len(got), len(tt.wantval))
			}
			for i := range got {
				if got[i] != tt.wantval[i] {
					t.Errorf("Range() = %v, want %v", got[i], tt.wantval[i])
				}
			}
		})
	}
}
