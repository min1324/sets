package sets

import (
	"sync"
	"testing"
)

// func newSet() *Scope[uint64] {
// 	var s Scope[uint64]
// 	return &s
// }

func newSet() *MuxSet {
	var s MuxSet
	return &s
}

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
		{"未初始化添加", 0, []uint64{3, 5, 8, 10, 11, 15, 16}, []uint64{3, 5, 8, 10, 11, 15, 16}},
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
			src, dst := newSet(), newSet()
			if tt.cap1 > 0 {
				src.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				dst.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.Equal(dst)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Logf("slice1:%v", src.Slice())
				t.Logf("slice2:%v", dst.Slice())
				t.Errorf("Equal() = %v, want %v", got, tt.want)
			}
		})
	}
	src := newSet()
	src.Init(10)
	src.Add(1)
	if !src.Equal(src) {
		t.Fatalf("Equal() s not equal s.")
	}
	if src.Equal(nil) {
		t.Fatalf("Equal() s equal nil.")
	}
	// 测试克隆
	if !src.Equal(src.Clone()) {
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
			src, dst := newSet(), newSet()
			if tt.cap1 > 0 {
				src.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				dst.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.IsSubset(dst)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Logf("slice1:%v", src.Slice())
				t.Logf("slice2:%v", dst.Slice())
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
			src, dst := newSet(), newSet()
			if tt.cap1 > 0 {
				src.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				dst.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.IsSuperset(dst)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Logf("slice1:%v", src.Slice())
				t.Logf("slice2:%v", dst.Slice())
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
		{"非空对空集进行并集,返回非空", 0, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行并集,返回非空", 0, 0, []uint64{}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"非空对非空集进行并集,返回并集", 0, 0, []uint64{1, 2, 3, 5, 8}, []uint64{4, 6, 7, 9}, []uint64{1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"对自己进行并集,返回自己", 0, 0, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"不容容量进行并集,返回并集", 100, 200, []uint64{2, 22, 52, 72, 82, 92},
			[]uint64{22, 33, 52, 82, 102, 111, 122, 192}, []uint64{2, 22, 33, 52, 72, 82, 92, 102, 111, 122, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, dst := newSet(), newSet()
			if tt.cap1 > 0 {
				src.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				dst.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.Union(dst)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v", len(gotSlice), len(tt.want))
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", src.Slice())
					t.Logf("slice2:%v", dst.Slice())
					t.Errorf("Union() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	src := newSet()
	src.Init(10)
	src.Add(1)
	// s对s进行并集，返回s
	if !src.Union(src).Has(1) {
		t.Fatalf("Union(s) s not equal s.")
	}
	src = newSet()
	src.Init(10)
	src.Add(1)
	// s对nil进行并集，返回s
	if !src.Union(nil).Has(1) {
		t.Fatalf("Union(nil) not equal s.")
	}
	// 未初始化对非空集进行并集，返回非空集
	src = newSet()
	src.Init(10)
	src.Add(1)
	dst := newSet()
	if !dst.Union(src).Has(1) {
		t.Fatalf("not init Union(dst) not equal s.")
	}
}

func TestMuxSet_Intersect(t *testing.T) {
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
		{"非空对空集进行交集,返回空集", 0, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{}},
		{"空集对非空集进行交集,返回空集", 0, 0, []uint64{}, []uint64{1, 2, 3}, []uint64{}},
		{"非空对非空集进行交集,返回交集", 0, 0, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"对自己进行交集,返回自己", 0, 0, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"不同容量进行交集,返回交集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{22, 52, 82, 102, 122, 192}, []uint64{22, 52, 82}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, dst := newSet(), newSet()
			if tt.cap1 > 0 {
				src.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				dst.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.Intersection(dst)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v,num:%v", len(gotSlice), len(tt.want), src.Len())
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", src.Slice())
					t.Logf("slice2:%v", dst.Slice())
					t.Errorf("Intersect() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	src := newSet()
	src.Init(10)
	src.Add(1)
	// s对s进行交集，返回s
	if !src.Intersection(src).Has(1) {
		t.Fatalf("Intersect(s) s not equal s.")
	}
	src = newSet()
	src.Init(10)
	src.Add(1)
	// s对nil进行交集，返回空集
	if src.Intersection(nil).Has(1) {
		t.Fatalf("Intersect(nil) not equal empty.")
	}
	// 未初始化对非空集进行交集，返回空集
	src = newSet()
	src.Init(10)
	src.Add(1)
	dst := newSet()
	if dst.Intersection(src).Has(1) {
		t.Fatalf("not init Intersect(dst) not equal empty.")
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
		{"非空对空集进行差集,返回非空集", 0, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行差集,返回空集", 0, 0, []uint64{}, []uint64{1, 2, 3}, []uint64{}},
		{"非空对非空集进行差集,返回差集", 0, 0, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3, 8, 9}, []uint64{5, 6}},
		{"对自己进行差集,返回空集", 0, 0, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{}},
		{"不同容量进行交集,返回交集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{22, 52, 82, 102, 122, 192}, []uint64{2, 72, 92}},
		{"不同容量进行交集,返回交集", 200, 100, []uint64{1, 22, 52, 82, 102, 122, 192}, []uint64{2, 22, 52, 72, 82, 92}, []uint64{1, 102, 122, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, dst := newSet(), newSet()
			if tt.cap1 > 0 {
				src.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				dst.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.Difference(dst)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v,num:%v", len(gotSlice), len(tt.want), src.Len())
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", src.Slice())
					t.Logf("slice2:%v", dst.Slice())
					t.Errorf("Difference() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	src := newSet()
	src.Init(10)
	src.Add(1)
	// s对s进行差集，返回空集
	if src.Difference(src).Has(1) {
		t.Fatalf("Difference(s) s not equal empty.")
	}
	src = newSet()
	src.Init(10)
	src.Add(1)
	// s对空集进行差集，返回s
	if !src.Difference(nil).Has(1) {
		t.Fatalf("Difference(nil) not equal s.")
	}
	// 未初始化对非空集进行差集，返回空集
	src = newSet()
	src.Init(10)
	src.Add(1)
	dst := newSet()
	if dst.Difference(src).Has(1) {
		t.Fatalf("not init Difference(dst) not equal empty.")
	}
}

func TestMuxSet_DiffNot(t *testing.T) {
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
		{"非空对空集进行对称差集,返回非空集", 0, 0, []uint64{1, 2, 3}, []uint64{}, []uint64{1, 2, 3}},
		{"空集对非空集进行对称差集,返回非空集", 0, 0, []uint64{}, []uint64{1, 2, 3}, []uint64{1, 2, 3}},
		{"非空对非空集进行对称差集,返回对称差集", 0, 0, []uint64{1, 2, 3, 5, 6}, []uint64{1, 2, 3, 8, 9}, []uint64{5, 6, 8, 9}},
		{"对自己进行对称差集,返回空集", 0, 0, []uint64{1, 2, 3}, []uint64{1, 2, 3}, []uint64{}},
		{"不同容量进行对称差集", 100, 200, []uint64{2, 22, 52, 72, 82, 92}, []uint64{1, 22, 52, 82, 102, 192}, []uint64{1, 2, 72, 92, 102, 192}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, dst := newSet(), newSet()
			if tt.cap1 > 0 {
				src.Init(tt.cap1)
			}
			if tt.cap2 > 0 {
				dst.Init(tt.cap2)
			}
			for _, v := range tt.addVal1 {
				src.Add(v)
			}
			for _, v := range tt.addVal2 {
				dst.Add(v)
			}
			got := src.Complement(dst)
			gotSlice := got.Slice()
			if len(gotSlice) != len(tt.want) {
				t.Errorf("Slice len err got= %v, want %v,num:%v", len(gotSlice), len(tt.want), src.Len())
			}
			// TODO: update the condition below to compare got with tt.want.
			for i, v := range gotSlice {
				if v != tt.want[i] {
					t.Logf("slice1:%v", src.Slice())
					t.Logf("slice2:%v", dst.Slice())
					t.Errorf("DiffNot() = %v, want %v", gotSlice, tt.want)
				}
			}
		})
	}
	src := newSet()
	src.Init(10)
	src.Add(1)
	// s对s进行对称差集，返回空集
	if src.Complement(src).Has(1) {
		t.Fatalf("DiffNot(s) s not equal empty.")
	}
	src = newSet()
	src.Init(10)
	src.Add(1)
	// s对空集进行对称差集，返回s
	if !src.Complement(nil).Has(1) {
		t.Fatalf("DiffNot(nil) not equal s.")
	}
	// 未初始化对非空集进行对称差集，返回非空集
	src = newSet()
	src.Init(10)
	src.Add(1)
	dst := newSet()
	if !dst.Complement(src).Has(1) {
		t.Fatalf("not init DiffNot(dst) not equal dst.")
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
