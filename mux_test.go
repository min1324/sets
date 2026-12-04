package sets

import (
	"sync"
	"testing"
)

// ============================ 核心函数测试 ============================

func Test_decodeIdxMod(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		val   uint64
		want  uint64
		want2 uint64
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2 := decodeIdxMod(tt.val)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("decodeIdxMod() = %v, want %v", got, tt.want)
			}
			if true {
				t.Errorf("decodeIdxMod() = %v, want %v", got2, tt.want2)
			}
		})
	}
}

func Test_encodeIdxMod(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		idx  uint64
		mod  uint64
		want uint64
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := encodeIdxMod(tt.idx, tt.mod)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("encodeIdxMod() = %v, want %v", got, tt.want)
			}
		})
	}
}

// ==================================================================================

func newSet() *Scope[uint64] {
	var s Scope[uint64]
	return &s
}

// func newSet() *MuxSet {
// 	var s MuxSet
// 	return &s
// }

// func TestFunc(t *testing.T) {
// 	t.Logf("63:%v", 63>>6)
// 	t.Logf("64:%v", 64>>6)

// 	t.Logf("l,%v", bits.TrailingZeros64(1))

// 	t.Logf("1,%v", encodeIdxMod(0, uint64(bits.TrailingZeros64(1))))
// 	q, w := decodeIdxMod(1)
// 	t.Logf("2,%v,%v", q, w)
// 	t.Fail()
// }

func TestMuxSet_Add(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		max uint64
		// Named input parameters for target function.
		val  uint64
		want bool
	}{
		// TODO: Add test cases.
		{"未初始化能添加", 0, 1, true},
		{"未初始化默认容量值", 0, DefaultCap, true},
		{"未初始化超出默认容量值", 0, DefaultCap + 1, true},
		{"正常", 100, 1, true},
		{"正常", 100, 99, true},
		{"超出cap", 100, 101, false},
		{"超出cap", 100, 1010, false},
		{"边界容量值", 100, 100, true},
		{"0值", 100, 0, true},
		{"重复添加", 100, 1, true},
		{"大数字", 1 << 10, 1 << 9, true},
		{"大数字", 1 << 15, 1 << 14, true},
		{"大数字", 1 << 15, 1 << 18, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSet()
			if tt.max > 0 {
				s.Init(tt.max)
			}
			got := s.Add(tt.val)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("Add(%v) = %v, want %v", tt.val, got, tt.want)
			}
		})
	}
}

func TestMuxSet_Has(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		max uint64
		// Named input parameters for target function.
		val     uint64
		wantadd bool
		wanthas bool
	}{
		// TODO: Add test cases.
		{"未初始化能添加", 0, 1, true, true},
		{"未初始化默认容量值", 0, DefaultCap, true, true},
		{"未初始化超出默认容量值", 0, DefaultCap + 1, true, true},
		{"正常", 100, 1, true, true},
		{"正常", 100, 99, true, true},
		{"超出cap", 100, 101, false, false},
		{"超出cap", 100, 1010, false, false},
		{"边界容量值", 100, 100, true, true},
		{"0值", 100, 0, true, true},
		{"重复添加", 100, 1, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSet()
			if tt.max > 0 {
				s.Init(tt.max)
			}
			got := s.Add(tt.val)
			got1 := s.Has(tt.val)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.wantadd {
				t.Errorf("Add(%v) = %v, want %v", tt.val, got, tt.wantadd)
			}
			if got1 != tt.wanthas {
				t.Errorf("Has(%v) = %v, want %v", tt.val, got1, tt.wanthas)
			}
		})
	}
}

func TestMuxSet_Remove(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		max uint64
		add uint64
		// Named input parameters for target function.
		val     uint64
		wantadd bool
		wantdel bool
	}{
		// TODO: Add test cases.
		{"未初始化能添加", 0, 1, 1, true, true},
		{"未初始化默认容量值", 0, DefaultCap, DefaultCap, true, true},
		{"未初始化超出默认容量值", 0, DefaultCap + 1, DefaultCap + 1, true, true},
		{"正常", 100, 1, 1, true, true},
		{"正常", 100, 99, 99, true, true},
		{"超出cap", 100, 101, 101, false, false},
		{"超出cap", 100, 1010, 1010, false, false},
		{"边界容量值", 100, 100, 100, true, true},
		{"0值", 100, 0, 0, true, true},
		{"删除不存在", 100, 1, 2, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSet()
			if tt.max > 0 {
				s.Init(tt.max)
			}
			got := s.Add(tt.add)
			got1 := s.Remove(tt.val)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.wantadd {
				t.Errorf("Add(%v) = %v, want %v", tt.add, got, tt.wantadd)
			}
			if got1 != tt.wantdel {
				t.Errorf("Remove(%v) = %v, want %v", tt.val, got1, tt.wantdel)
			}
			// 重复删除
			got2 := s.Remove(tt.val)
			if got2 != false {
				t.Errorf("reRemove(%v) = %v, want %v", tt.val, got2, false)
			}
		})
	}
}

func TestMuxSet_Min(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		max    uint64
		addVal []uint64
		want   uint64
		want2  bool
	}{
		// TODO: Add test cases.
		{"未初始化未添加", 0, []uint64{}, 0, false},
		{"未初始化添加", 0, []uint64{5}, 5, true},
		{"未初始化添加多个", 0, []uint64{1, 2, 5, 6}, 1, true},
		{"添加多个", 10, []uint64{1, 2, 5, 6}, 1, true},
		{"添加包含超出容量", 10, []uint64{2, 5, 6, 15, 16, 18, 35}, 2, true},
		{"添加超出容量", 5, []uint64{15, 16, 18, 21, 35}, 0, false},
		{"添加包含0值", 10, []uint64{0, 1, 2, 5, 6, 10}, 0, true},
		{"大数字", 1 << 10, []uint64{1 << 8, 1<<9 - 1, 1 << 9, 1 << 10, 1 << 11}, 1 << 8, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSet()
			if tt.max > 0 {
				s.Init(tt.max)
			}
			for _, v := range tt.addVal {
				s.Add(v)
			}
			got, got2 := s.Min()
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("Min() = %v, want %v", got, tt.want)
			}
			if got2 != tt.want2 {
				t.Errorf("Min() = %v, want %v", got2, tt.want2)
			}
		})
	}
}

func TestMuxSet_Max(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		max    uint64
		addVal []uint64
		want   uint64
		want2  bool
	}{
		// TODO: Add test cases.
		{"未初始化未添加", 0, []uint64{}, 0, false},
		{"未初始化添加", 0, []uint64{5}, 5, true},
		{"未初始化添加多个", 0, []uint64{1, 2, 5, 6}, 6, true},
		{"添加多个", 10, []uint64{1, 2, 5, 6}, 6, true},
		{"添加包含超出容量", 10, []uint64{2, 5, 6, 10, 11, 15, 16, 18, 35}, 10, true},
		{"添加超出容量", 5, []uint64{6, 15, 16, 18, 21, 35}, 0, false},
		{"大数字", 1 << 10, []uint64{1 << 8, 1<<9 - 1, 1 << 9, 1 << 10, 1<<10 + 1, 1 << 11}, 1 << 10, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSet()
			if tt.max > 0 {
				s.Init(tt.max)
			}
			for _, v := range tt.addVal {
				s.Add(v)
			}
			got, got2 := s.Max()
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("Min() = %v, want %v", got, tt.want)
			}
			if got2 != tt.want2 {
				t.Errorf("Min() = %v, want %v", got2, tt.want2)
			}
		})
	}
}

func TestMuxSet_TakeMin(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		max    uint64
		addVal []uint64
		want   uint64
		want2  bool
	}{
		// TODO: Add test cases.
		{"未初始化未添加", 0, []uint64{}, 0, false},
		{"未初始化添加", 0, []uint64{5}, 5, true},
		{"未初始化添加多个", 0, []uint64{1, 2, 5, 6}, 1, true},
		{"添加多个", 10, []uint64{1, 2, 5, 6, 10}, 1, true},
		{"添加包含0值", 10, []uint64{0, 1, 2, 5, 6, 10}, 0, true},
		{"添加包含超出容量", 10, []uint64{2, 5, 6, 10, 11, 15, 16, 18, 35}, 2, true},
		{"添加超出容量", 5, []uint64{6, 15, 16, 18, 21, 35}, 0, false},
		{"大数字", 1 << 10, []uint64{1 << 8, 1<<9 - 1, 1 << 9, 1 << 10, 1 << 11}, 1 << 8, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSet()
			if tt.max > 0 {
				s.Init(tt.max)
			}
			for _, v := range tt.addVal {
				s.Add(v)
			}
			got, got2 := s.TakeMin()
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("Min() = %v, want %v", got, tt.want)
			}
			if got2 != tt.want2 {
				t.Errorf("Min() = %v, want %v", got2, tt.want2)
			}
			got5, got6 := s.TakeMin()
			if got6 {
				if got5 == got {
					t.Errorf("ReTakeMin() = %v, not delete.", got5)
				}
			}
		})
	}
}

func TestMuxSet_TakeMax(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		max    uint64
		addVal []uint64
		want   uint64
		want2  bool
	}{
		// TODO: Add test cases.
		{"未初始化未添加", 0, []uint64{}, 0, false},
		{"未初始化添加", 0, []uint64{5}, 5, true},
		{"未初始化添加多个", 0, []uint64{1, 2, 5, 6}, 6, true},
		{"添加多个", 10, []uint64{1, 2, 5, 6, 10}, 10, true},
		{"添加包含0值", 10, []uint64{0, 1, 2, 5, 6, 10}, 10, true},
		{"添加包含超出容量", 10, []uint64{2, 5, 6, 10, 11, 15, 16, 18, 35}, 10, true},
		{"添加超出容量", 5, []uint64{6, 15, 16, 18, 21, 35}, 0, false},
		{"大数字", 1 << 10, []uint64{1 << 8, 1<<9 - 1, 1 << 9, 1 << 10, 1<<10 + 1, 1 << 11}, 1 << 10, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSet()
			if tt.max > 0 {
				s.Init(tt.max)
			}
			for _, v := range tt.addVal {
				s.Add(v)
			}
			got, got2 := s.TakeMax()
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("Min() = %v, want %v", got, tt.want)
			}
			if got2 != tt.want2 {
				t.Errorf("Min() = %v, want %v", got2, tt.want2)
			}
			got5, got6 := s.TakeMax()
			if got6 {
				if got5 == got {
					t.Errorf("ReTakeMax() = %v, not delete.", got5)
				}
			}
		})
	}
}

func TestMuxSet_Slice(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		max    uint64
		addVal []uint64
		want   []uint64
	}{
		// TODO: Add test cases.
		{"未初始化未添加", 0, []uint64{}, []uint64{}},
		{"未初始化添加", 0, []uint64{3}, []uint64{3}},
		{"添加多个", 10, []uint64{0, 1, 2, 5, 6, 10}, []uint64{0, 1, 2, 5, 6, 10}},
		{"添加包含超出容量", 10, []uint64{2, 5, 6, 10, 11, 15, 16, 18, 35}, []uint64{2, 5, 6, 10}},
		{"添加超出容量", 1 << 8, []uint64{6, 15, 16, 18, 21, 1 << 7, 1 << 8, 1<<8 + 1, 1 << 10}, []uint64{6, 15, 16, 18, 21, 1 << 7, 1 << 8}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSet()
			if tt.max > 0 {
				s.Init(tt.max)
			}
			for _, v := range tt.addVal {
				s.Add(v)
			}
			got := s.Slice()
			// TODO: update the condition below to compare got with tt.want.
			if len(got) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v", len(got), len(tt.want))
			}
			for i, v := range got {
				if v != tt.want[i] {
					t.Errorf("Slice() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestMuxSet_Equal(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want bool
	}{
		// TODO: Add test cases.
		{"空集与空集-相等", 0, 0, []uint64{}, []uint64{}, true},
		{"空集与非空集-不相等", 0, 10, []uint64{}, []uint64{1, 2, 5, 6, 10}, false},
		{"非空集与空集-不相等", 10, 0, []uint64{1, 2, 5, 6, 10}, []uint64{}, false},
		{"非空集相等-相等", 10, 10, []uint64{1, 2, 5, 6, 10}, []uint64{1, 2, 5, 6, 10}, true},
		{"非空集与非空集-不相等", 10, 10, []uint64{5, 6, 10}, []uint64{1, 2, 5, 6, 7, 10}, false},
		{"子集-不相等", 10, 10, []uint64{1, 2, 5, 6, 10}, []uint64{1, 2, 6}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := newSet(), newSet()
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := a.Equal(b)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Logf("slice1:%v", a.Slice())
				t.Logf("slice2:%v", b.Slice())
				t.Errorf("Equal() = %v, want %v", got, tt.want)
			}
		})
	}
	a := newSet()
	a.Init(10)
	a.Add(1)
	if !a.Equal(a) {
		t.Fatalf("Equal() s not equal s.")
	}
	if a.Equal(nil) {
		t.Fatalf("Equal() s equal nil.")
	}
	// 测试克隆
	if !a.Equal(a.Clone()) {
		t.Fatalf("Equal() s not equal clone.")
	}
}

func TestMuxSet_IsSubset(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want bool
	}{
		// TODO: Add test cases.
		{"空集是空集-子集", 0, 0, []uint64{}, []uint64{}, true},
		{"空集是非空集-子集", 0, 10, []uint64{}, []uint64{1, 2, 3, 10}, true},
		{"非空集是空集-非子集", 10, 0, []uint64{1, 2, 3, 10}, []uint64{}, false},
		{"非空集相等-子集", 10, 10, []uint64{1, 2, 3, 10}, []uint64{1, 2, 3, 10}, true},
		{"非空集与非空集-非子集", 10, 10, []uint64{1, 2, 3, 10}, []uint64{1, 2}, false},
		{"非空集与非空集-子集", 10, 10, []uint64{1, 2}, []uint64{1, 2, 3, 10}, true},
		{"不同容量-子集", 65, 10, []uint64{1, 2, 3}, []uint64{1, 2, 3, 10}, true},
		{"不同容量-非子集", 65, 10, []uint64{1, 2, 3, 10}, []uint64{1, 2, 3}, false},
		{"不同容量-子集", 10, 65, []uint64{1, 2, 3, 10}, []uint64{1, 2, 3, 10, 65}, true},
		{"不同容量-非子集", 10, 65, []uint64{1, 2, 3, 10}, []uint64{1, 2, 3, 55}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := newSet(), newSet()
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := a.IsSubset(b)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Logf("slice1:%v", a.Slice())
				t.Logf("slice2:%v", b.Slice())
				t.Errorf("IsSubset() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMuxSet_IsSuperset(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want bool
	}{
		// TODO: Add test cases.
		{"空集是空集-超集", 0, 0, []uint64{}, []uint64{}, true},
		{"空集是非空集-非超集", 0, 10, []uint64{}, []uint64{1, 2, 3, 10}, false},
		{"非空集是空集-超集", 10, 0, []uint64{1, 2, 3, 10}, []uint64{}, true},
		{"非空集相等-超集", 10, 10, []uint64{1, 2, 3, 10}, []uint64{1, 2, 3, 10}, true},
		{"非空集与非空集-非超集", 10, 10, []uint64{1, 2, 3, 10}, []uint64{1, 2, 5}, false},
		{"非空集与非空集-超集", 10, 10, []uint64{1, 2, 3, 10}, []uint64{1, 2}, true},
		{"不同容量-超集", 65, 10, []uint64{1, 2, 3, 10}, []uint64{1, 2, 3}, true},
		{"不同容量-非超集", 65, 10, []uint64{1, 2, 10}, []uint64{1, 3}, false},
		{"不同容量-超集", 10, 65, []uint64{1, 2, 3, 10}, []uint64{1, 2, 10}, true},
		{"不同容量-非超集", 10, 65, []uint64{1, 2, 3, 10}, []uint64{1, 2, 3, 55}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := newSet(), newSet()
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := a.IsSuperset(b)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Logf("slice1:%v", a.Slice())
				t.Logf("slice2:%v", b.Slice())
				t.Errorf("IsSuperset() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMuxSet_Union(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want []uint64
	}{
		// TODO: Add test cases.
		{"空集对空集进行并集,返回空集", 0, 0, []uint64{}, []uint64{}, []uint64{}},
		{"非空对空集进行并集,返回非空", 5, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行并集,返回非空", 0, 5, []uint64{}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"非空对非空集进行并集,返回并集", 10, 10, []uint64{1, 2, 3, 5, 8}, []uint64{4, 6, 7, 9}, []uint64{1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"只有一个元素", 1, 1, []uint64{1}, []uint64{1}, []uint64{1}},
		{"对自己进行并集,返回自己", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"不容容量进行并集,返回并集", 100, 200, []uint64{2, 22, 52, 72, 82, 92},
			[]uint64{22, 33, 52, 82, 102, 111, 122, 192}, []uint64{2, 22, 33, 52, 72, 82, 92, 102, 111, 122, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := newSet(), newSet()
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := a.Union(b)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Logf("slice1:%v", a.Slice())
				t.Logf("slice2:%v", b.Slice())
				t.Errorf("Slice len err got= %v, want %v,slice:%v", len(gotSlice), len(tt.want), gotSlice)
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", a.Slice())
					t.Logf("slice2:%v", b.Slice())
					t.Errorf("Union() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	a := newSet()
	a.Init(10)
	a.Add(1)
	// s对s进行并集，返回s
	if !a.Union(a).Has(1) {
		t.Fatalf("Union(s) s not equal s.")
	}
	a = newSet()
	a.Init(10)
	a.Add(1)
	// s对nil进行并集，返回s
	if !a.Union(nil).Has(1) {
		t.Fatalf("Union(nil) not equal s.")
	}
	// 未初始化对非空集进行并集，返回非空集
	a = newSet()
	a.Init(10)
	a.Add(1)
	b := newSet()
	if !b.Union(a).Has(1) {
		t.Fatalf("not init Union(b) not equal s.")
	}
	// 单元素并集
	a = newSet()
	a.Init(10)
	a.Add(1)
	b = newSet()
	b.Init(10)
	b.Add(1)
	if !a.Union(b).Has(1) {
		t.Fatalf("Union(b) not equal s.")
	}
	// min,max
	m, ok := a.Min()
	if !ok {
		t.Fatalf("Union(1) min not ok")
	}
	if m != 1 {
		t.Fatalf("m != 1 got%v,want 1", m)
	}
}

func TestMuxSet_Intersection(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want []uint64
	}{
		// TODO: Add test cases.
		{"空集对空集进行交集,返回空集", 0, 0, []uint64{}, []uint64{}, []uint64{}},
		{"非空对空集进行交集,返回空集", 5, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{}},
		{"空集对非空集进行交集,返回空集", 0, 5, []uint64{}, []uint64{1, 2, 3}, []uint64{}},
		{"非空对非空集进行交集,返回交集", 5, 5, []uint64{1, 2, 3, 4}, []uint64{1, 2, 3, 5}, []uint64{1, 2, 3}},
		{"对自己进行交集,返回自己", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"不同容量进行交集,返回交集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{22, 52, 82, 102, 122, 192}, []uint64{22, 52, 82}},

		// 没有交集
		{"不同容量-非超集", 1000, 2000, []uint64{1, 2, 500}, []uint64{600, 601, 1000}, []uint64{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := newSet(), newSet()
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := a.Intersection(b)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Logf("slice1:%v", a.Slice())
				t.Logf("slice2:%v", b.Slice())
				t.Errorf("Slice len err got= %v, want %v,slice:%v", len(gotSlice), len(tt.want), gotSlice)
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", a.Slice())
					t.Logf("slice2:%v", b.Slice())
					t.Errorf("Intersect() = %v, want %v,%v", gotSlice, tt.want, gotSlice)
				}
			}
		})
	}
	a := newSet()
	a.Init(10)
	a.Add(1)
	// s对s进行交集，返回s
	if !a.Intersection(a).Has(1) {
		t.Fatalf("Intersect(s) s not equal s.")
	}
	a = newSet()
	a.Init(10)
	a.Add(1)
	// s对nil进行交集，返回空集
	if a.Intersection(nil).Has(1) {
		t.Fatalf("Intersect(nil) not equal empty.")
	}
	// 未初始化对非空集进行交集，返回空集
	a = newSet()
	a.Init(10)
	a.Add(1)
	b := newSet()
	if b.Intersection(a).Has(1) {
		t.Fatalf("not init Intersect(b) not equal empty.")
	}
}

func TestMuxSet_Difference(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want []uint64
	}{
		// TODO: Add test cases.
		{"空集对空集进行差集,返回空集", 0, 0, []uint64{}, []uint64{}, []uint64{}},
		{"非空对空集进行差集,返回非空集", 5, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行差集,返回空集", 0, 5, []uint64{}, []uint64{1, 2, 3}, []uint64{}},
		{"非空对非空集进行差集,返回差集", 10, 10, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3, 8, 9}, []uint64{5, 6}},
		{"对自己进行差集,返回空集", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{}},
		{"不同容量进行交集,返回交集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{22, 52, 82, 102, 122, 192}, []uint64{2, 72, 92}},
		{"不同容量进行交集,返回交集", 200, 100, []uint64{1, 22, 52, 82, 102, 122, 192}, []uint64{2, 22, 52, 72, 82, 92}, []uint64{1, 102, 122, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := newSet(), newSet()
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := a.Difference(b)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Logf("slice1:%v", a.Slice())
				t.Logf("slice2:%v", b.Slice())
				t.Errorf("Slice len err got= %v, want %v,slice:%v", len(gotSlice), len(tt.want), gotSlice)
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", a.Slice())
					t.Logf("slice2:%v", b.Slice())
					t.Errorf("Difference() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	a := newSet()
	a.Init(10)
	a.Add(1)
	// s对s进行差集，返回空集
	if a.Difference(a).Has(1) {
		t.Fatalf("Difference(s) s not equal empty.")
	}
	a = newSet()
	a.Init(10)
	a.Add(1)
	// s对空集进行差集，返回s
	if !a.Difference(nil).Has(1) {
		t.Fatalf("Difference(nil) not equal s.")
	}
	// 未初始化对非空集进行差集，返回空集
	a = newSet()
	a.Init(10)
	a.Add(1)
	b := newSet()
	if b.Difference(a).Has(1) {
		t.Fatalf("not init Difference(b) not equal empty.")
	}
}

func TestMuxSet_Complement(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want []uint64
	}{
		// TODO: Add test cases.
		{"空集对空集进行对称差集,返回空集", 0, 0, []uint64{}, []uint64{}, []uint64{}},
		{"非空对空集进行对称差集,返回非空集", 5, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行对称差集,返回非空集", 0, 5, []uint64{}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"非空对非空集进行对称差集,返回对称差集", 10, 10, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3, 8, 9}, []uint64{5, 6, 8, 9}},
		{"对自己进行对称差集,返回空集", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{}},
		{"不同容量进行对称差集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{1, 22, 52, 82, 102, 192}, []uint64{1, 2, 72, 92, 102, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := newSet(), newSet()
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := a.Complement(b)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Logf("slice1:%v", a.Slice())
				t.Logf("slice2:%v", b.Slice())
				t.Errorf("Slice len err got= %v, want %v,slice:%v", len(gotSlice), len(tt.want), gotSlice)
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", a.Slice())
					t.Logf("slice2:%v", b.Slice())
					t.Errorf("DiffNot() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	a := newSet()
	a.Init(10)
	a.Add(1)
	// s对s进行对称差集，返回空集
	if a.Complement(a).Has(1) {
		t.Fatalf("DiffNot(s) s not equal empty.")
	}
	a = newSet()
	a.Init(10)
	a.Add(1)
	// s对空集进行对称差集，返回s
	if !a.Complement(nil).Has(1) {
		t.Fatalf("DiffNot(nil) not equal s.")
	}
	// 未初始化对非空集进行对称差集，返回非空集
	a = newSet()
	a.Init(10)
	a.Add(1)
	b := newSet()
	if !b.Complement(a).Has(1) {
		t.Fatalf("not init DiffNot(b) not equal b.")
	}
}

// ================== 并发安全测试 ==================

func TestConcurrentAddDelete_Mux(t *testing.T) {
	s := NewMuxSet(10000)
	var wg sync.WaitGroup

	// 并发添加 0 ~ 999
	for i := uint64(0); i < 1000; i++ {
		wg.Add(1)
		go func(val uint64) {
			defer wg.Done()
			s.Add(val)
		}(i)
	}
	wg.Wait()

	// 并发删除偶数，同时并发读取
	for i := uint64(0); i < 1000; i++ {
		wg.Add(1)
		go func(val uint64) {
			defer wg.Done()
			if val%2 == 0 {
				s.Remove(val)
			} else {
				_ = s.Has(val)
			}
		}(i)
	}
	wg.Wait()

	// 验证只剩下奇数
	for i := uint64(0); i < 1000; i++ {
		if i%2 == 0 && s.Has(i) {
			t.Errorf("Concurrent delete failed for %d", i)
		}
		if i%2 != 0 && !s.Has(i) {
			t.Errorf("Concurrent read/delete affected odd number %d", i)
		}
	}
}

func TestUnion(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want []uint64
	}{
		// TODO: Add test cases.
		{"空集对空集进行并集,返回空集", 0, 0, []uint64{}, []uint64{}, []uint64{}},
		{"非空对空集进行并集,返回非空", 5, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行并集,返回非空", 0, 5, []uint64{}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"非空对非空集进行并集,返回并集", 10, 10, []uint64{1, 2, 3, 5, 8}, []uint64{4, 6, 7, 9}, []uint64{1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"只有一个元素", 0, 0, []uint64{1}, []uint64{1}, []uint64{1}},
		{"对自己进行并集,返回自己", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"不容容量进行并集,返回并集", 100, 200, []uint64{2, 22, 52, 72, 82, 92},
			[]uint64{22, 33, 52, 82, 102, 111, 122, 192}, []uint64{2, 22, 33, 52, 72, 82, 92, 102, 111, 122, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a, b MuxSet
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := Union(&a, &b)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v,num:%v", len(gotSlice), len(tt.want), a.Len())
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Errorf("Union() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
}

func TestInsertion(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want []uint64
	}{
		// TODO: Add test cases.
		{"空集对空集进行交集,返回空集", 0, 0, []uint64{}, []uint64{}, []uint64{}},
		{"非空对空集进行交集,返回空集", 5, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{}},
		{"空集对非空集进行交集,返回空集", 0, 5, []uint64{}, []uint64{1, 2, 3}, []uint64{}},
		{"非空对非空集进行交集,返回交集", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"对自己进行交集,返回自己", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"不同容量进行交集,返回交集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{22, 52, 82, 102, 122, 192}, []uint64{22, 52, 82}},
		{"不同容量进行交集,返回交集", 200, 100, []uint64{10, 20, 100, 150, 200}, []uint64{10, 20, 30, 50, 100}, []uint64{10, 20, 100}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a, b MuxSet
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := Intersection(&a, &b)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v,num:%v", len(gotSlice), len(tt.want), a.Len())
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", a.Slice())
					t.Logf("slice2:%v", b.Slice())
					t.Errorf("Intersect() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	a := newSet()
	a.Init(10)
	a.Add(1)
	// s对s进行交集，返回s
	if !a.Intersection(a).Has(1) {
		t.Fatalf("Intersect(s) s not equal s.")
	}
	a = newSet()
	a.Init(10)
	a.Add(1)
	// s对nil进行交集，返回空集
	if a.Intersection(nil).Has(1) {
		t.Fatalf("Intersect(nil) not equal empty.")
	}
	// 未初始化对非空集进行交集，返回空集
	a = newSet()
	a.Init(10)
	a.Add(1)
	b := newSet()
	if b.Intersection(a).Has(1) {
		t.Fatalf("not init Intersect(b) not equal empty.")
	}
}
func TestDifference(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want []uint64
	}{
		// TODO: Add test cases.
		{"空集对空集进行差集,返回空集", 5, 5, []uint64{}, []uint64{}, []uint64{}},
		{"非空对空集进行差集,返回非空集", 5, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行差集,返回空集", 0, 5, []uint64{}, []uint64{1, 2, 3}, []uint64{}},
		{"非空对非空集进行差集,返回差集", 10, 10, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3, 8, 9}, []uint64{5, 6}},
		{"对自己进行差集,返回空集", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{}},
		{"不同容量进行交集,返回交集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{22, 52, 82, 102, 122, 192}, []uint64{2, 72, 92}},
		{"不同容量进行交集,返回交集", 200, 100, []uint64{1, 22, 52, 82, 102, 122, 192}, []uint64{2, 22, 52, 72, 82, 92}, []uint64{1, 102, 122, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a, b MuxSet
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := Difference(&a, &b)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v,num:%v", len(gotSlice), len(tt.want), a.Len())
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", a.Slice())
					t.Logf("slice2:%v", b.Slice())
					t.Errorf("Difference() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	a := newSet()
	a.Init(10)
	a.Add(1)
	// s对s进行差集，返回空集
	if a.Difference(a).Has(1) {
		t.Fatalf("Difference(s) s not equal empty.")
	}
	a = newSet()
	a.Init(10)
	a.Add(1)
	// s对空集进行差集，返回s
	if !a.Difference(nil).Has(1) {
		t.Fatalf("Difference(nil) not equal s.")
	}
	// 未初始化对非空集进行差集，返回空集
	a = newSet()
	a.Init(10)
	a.Add(1)
	b := newSet()
	if b.Difference(a).Has(1) {
		t.Fatalf("not init Difference(b) not equal empty.")
	}
}

func TestComplement(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap1    uint64
		cap2    uint64
		addVal1 []uint64
		addVal2 []uint64
		// Named input parameters for target function.
		want []uint64
	}{
		// TODO: Add test cases.
		{"空集对空集进行对称差集,返回空集", 0, 0, []uint64{}, []uint64{}, []uint64{}},
		{"非空对空集进行对称差集,返回非空集", 5, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行对称差集,返回非空集", 0, 5, []uint64{}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"非空对非空集进行对称差集,返回对称差集", 10, 10, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3, 7, 8, 9}, []uint64{5, 6, 7, 8, 9}},
		{"对自己进行对称差集,返回空集", 5, 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{}},
		{"不同容量进行对称差集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{1, 22, 52, 82, 102, 192}, []uint64{1, 2, 72, 92, 102, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a, b MuxSet
			if tt.cap1 > 0 {
				a.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				b.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				a.Add(v)
			}
			for _, v := range tt.addVal2 {
				b.Add(v)
			}
			got := Complement(&a, &b)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v,num:%v", len(gotSlice), len(tt.want), a.Len())
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", a.Slice())
					t.Logf("slice2:%v", b.Slice())
					t.Errorf("DiffNot() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	a := newSet()
	a.Init(10)
	a.Add(1)
	// s对s进行对称差集，返回空集
	if a.Complement(a).Has(1) {
		t.Fatalf("DiffNot(s) s not equal empty.")
	}
	a = newSet()
	a.Init(10)
	a.Add(1)
	// s对空集进行对称差集，返回s
	if !a.Complement(nil).Has(1) {
		t.Fatalf("DiffNot(nil) not equal s.")
	}
	// 未初始化对非空集进行对称差集，返回非空集
	a = newSet()
	a.Init(10)
	a.Add(1)
	b := newSet()
	if !b.Complement(a).Has(1) {
		t.Fatalf("not init DiffNot(b) not equal b.")
	}
}

func TestMuxSet_BatchAdd(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap uint64
		// Named input parameters for target function.
		addVal1 []uint64
		addVal2 []uint64
		result  []uint64
		want    int
	}{
		// TODO: Add test cases.
		{"空集添加空集,返回0", 0, []uint64{}, []uint64{}, []uint64{}, 0},
		{"空集添加非空集,返回非空集长度", 5, []uint64{}, []uint64{1, 2, 3}, []uint64{1, 2, 3}, 3},
		{"非空集添加空集,返回0", 5, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}, 0},
		{"添加部分重复的元素,返回添加的元素个数", 10, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3, 7, 8, 9}, []uint64{1, 2, 3, 5, 6, 7, 8, 9}, 6},
		{"添加全部重复元素,返回成功个数", 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}, 3},
		{"添加全不同元素,返回成功个数", 5, []uint64{1, 2, 3, 4}, []uint64{4, 5, 6, 7, 8, 9}, []uint64{1, 2, 3, 4, 5}, 2},
		{"添加部分超容量的元素，返回成功个数", 5, []uint64{1, 2, 3}, []uint64{4, 5, 6, 7, 8, 9}, []uint64{1, 2, 3, 4, 5}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMuxSet(tt.cap)
			for _, v := range tt.addVal1 {
				s.Add(v)
			}
			got := s.BatchAdd(tt.addVal2...)
			slice := s.Slice()
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("BatchAdd() = %v, want %v,%v", got, tt.want, slice)
			}
			if len(slice) != len(tt.result) {
				t.Errorf("BatchAdd() = %v, want %v,%v", got, tt.want, slice)
			}
			for i, v := range slice {
				if v != tt.result[i] {
					t.Errorf("BatchAdd() = %v, want %v,%v", got, tt.want, slice)
				}
			}
		})
	}
	// 扩容测试
	var a MuxSet
	a.Expand(true)
	a.Init(2)
	a.BatchAdd(100, 101, 102, 103, 104, 105, 106, 107, 108, 109)
	if a.Len() != 10 {
		t.Fatalf("BatchAdd() = %v, want %v", a.Len(), 10)
	}
	slice := a.Slice()
	if len(slice) != 10 {
		t.Fatalf("BatchAdd() = %v, want %v", len(slice), 10)
	}
	for i, v := range slice {
		if v != uint64(i+100) {
			t.Fatalf("BatchAdd() = %v, want %v", slice, []uint64{100, 101, 102, 103, 104, 105, 106, 107, 108, 109})
		}
	}
}

func TestMuxSet_BatchRemove(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap uint64
		// Named input parameters for target function.
		addVal1 []uint64
		delVal1 []uint64
		result  []uint64
		want    int
	}{
		// TODO: Add test cases.
		{"空集删除空集,返回0", 0, []uint64{}, []uint64{}, []uint64{}, 0},
		{"空集删除非空集,返回0", 5, []uint64{}, []uint64{1, 2, 3}, []uint64{}, 0},
		{"非空集删除空集,返回0", 5, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}, 0},
		{"删除部分存在的元素,返回删除的元素个数", 10, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3, 7, 8, 9}, []uint64{5, 6}, 3},
		{"删除全部存在的元素,返回删除的元素个数", 5, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{}, 3},
		{"删除全部不存在的元素,返回删除的元素个数", 5, []uint64{1, 2, 3}, []uint64{4, 5, 6, 7, 8, 9}, []uint64{1, 2, 3}, 0},
		{"删除部分超容量的元素，返回删除的元素个数", 5, []uint64{1, 2, 3}, []uint64{4, 5, 6, 7, 8, 9}, []uint64{1, 2, 3}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMuxSet(tt.cap)
			for _, v := range tt.addVal1 {
				s.Add(v)
			}
			got := s.BatchRemove(tt.delVal1...)
			slice := s.Slice()
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("BatchRemove() = %v, want %v,%v", got, tt.want, slice)
			}
			if len(slice) != len(tt.result) {
				t.Errorf("BatchRemove() = %v, want %v,%v", got, tt.want, slice)
			}
			for i, v := range slice {
				if v != tt.result[i] {
					t.Errorf("BatchRemove() = %v, want %v,%v", got, tt.want, slice)
				}
			}
		})
	}
}

func TestMuxSet_Contains(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cap uint64
		// Named input parameters for target function.
		addVal1 []uint64
		wantval []uint64
		want    bool
	}{
		// TODO: Add test cases.
		{"空集查找空集,返回false", 0, []uint64{}, []uint64{}, true},
		{"空集查找非空集,返回false", 5, []uint64{}, []uint64{1, 2, 3}, false},
		{"非空集查找空集,返回false", 5, []uint64{1, 2, 3}, []uint64{}, true},
		{"查找存在的元素,返回true", 10, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3}, true},
		{"查找不存在的元素,返回false", 10, []uint64{1, 2, 3}, []uint64{3, 5, 6}, false},
		{"查找部分超容量的元素,返回false", 5, []uint64{1, 2, 3}, []uint64{6, 7, 8, 9}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMuxSet(tt.cap)
			for _, v := range tt.addVal1 {
				s.Add(v)
			}
			got := s.Contains(tt.wantval...)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("Contains() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMuxSet_DiffCap_Equal(t *testing.T) {
	var a, b MuxSet
	a.Init(1 << 8)
	b.Init(1 << 10)
	for i := 1 << 4; i < 1<<8; i++ {
		a.Add(uint64(i))
		b.Add(uint64(i))
	}
	if !a.Equal(&b) {
		t.Errorf("Equal() = %v, want %v", false, true)
	}
	a.BatchRemove(1<<5, 1<<6)
	if a.Equal(&b) {
		t.Errorf("Equal() = %v, want %v", true, false)
	}
	b.BatchRemove(1<<5, 1<<6)
	if !b.Equal(&a) {
		t.Errorf("Equal() = %v, want %v", false, true)
	}
}
