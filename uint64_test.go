package sets

import (
	"math/bits"
	"sync"
	"testing"
)

// ================== 核心位运算测试 ==================

func TestPackUnpackItem(t *testing.T) {
	testCases := []struct {
		ver  uint64
		data uint64
	}{
		{0x00000000, 0x00000000},
		{0xFFFFFFFF, 0x00000000},
		{0x00000000, 0x7FFFFFFF}, // verMark 是 31 位
		{0x12345678, 0x9ABCDEF},
		{0xFFFFFFFF, 0x7FFFFFFF},
	}

	for _, tc := range testCases {
		packed := packItem(tc.data, tc.ver)
		d, v := unpackItem(packed)
		if d != tc.data {
			t.Errorf("data mismatch: got %X, want %X", d, tc.data)
		}
		if v != tc.ver {
			t.Errorf("ver mismatch: got %X, want %X", v, tc.ver)
		}
	}
}

func TestEncodeDecodeValue(t *testing.T) {
	testCases := []struct {
		idx uint64
		mod uint64
	}{
		{0, 0},
		{0, 31},
		{1, 0},
		{100, 31},
		{0xFFFFFFFF, 31},
	}

	for _, tc := range testCases {
		encoded := encodeVal(tc.idx, tc.mod)
		idx, mod := decodeVal(encoded)
		if idx != tc.idx {
			t.Errorf("idx mismatch: got %d, want %d", idx, tc.idx)
		}
		if mod != tc.mod {
			t.Errorf("mod mismatch: got %d, want %d", mod, tc.mod)
		}
	}
}

func TestKfifo(t *testing.T) {
	var num uint64 = 1 << 5
	t.Logf("len:%v,%v", num, 1<<bits.Len64(num))
	t.Fail()
	if kfifo(1) != 0 {
		t.Fatalf("kfifo(1)=%v,want 0", kfifo(1))
	}
	if kfifo(2) != 1 {
		t.Fatalf("kfifo(2)=%v,want 1", kfifo(2))
	}
	if kfifo(3) != 3 {
		t.Fatalf("kfifo(3)=%v,want 3", kfifo(3))
	}
	if kfifo(4) != 3 {
		t.Fatalf("kfifo(4)=%v,want 3", kfifo(4))
	}
	if kfifo(5) != 7 {
		t.Fatalf("kfifo(5)=%v,want 7", kfifo(5))
	}
	if kfifo(7) != 7 {
		t.Fatalf("kfifo(7)=%v,want 7", kfifo(7))
	}
	if kfifo(8) != 7 {
		t.Fatalf("kfifo(8)=%v,want 7", kfifo(8))
	}
	if kfifo(9) != 15 {
		t.Fatalf("kfifo(9)=%v,want 15", kfifo(9))
	}

}

func TestNotInitFunc(t *testing.T) {
	var s BitSet
	s.Difference(nil)
	s.DiffNot(nil)
	s.Union(nil)
	s.Intersect(nil)

	s.TakeMax()
	s.TakeMin()
	s.Max()
	s.Min()
	s.Clean()
	s.Copy()
	s.Has(1)
	s.Del(1)
}

func TestGrow(t *testing.T) {
	s := NewSet(10)

	// s.Add(13)
	// t.Fatalf("s.max %v", s.maxCap)

	var maxVal = 1 << 12
	for i := 0; i < maxVal; i++ {
		s.Add(uint64(i))
	}
	for i := 0; i < maxVal; i++ {
		if !s.Has(uint64(i)) {
			t.Errorf("Grow failed at %d", i)
		}
	}
}

// // ================== 集合运算测试 (函数版本) ==================

func setupSets() (*BitSet, *BitSet) {
	a := NewSet(100)
	b := NewSet(100)
	// A = {1, 2, 3, 4}
	a.Add(1)
	a.Add(2)
	a.Add(3)
	a.Add(4)
	// B = {3, 4, 5, 6}
	b.Add(3)
	b.Add(4)
	b.Add(5)
	b.Add(6)
	return a, b
}

func TestFuncUnion(t *testing.T) {
	a, b := setupSets()
	s := Union(a, b)
	expected := []uint64{1, 2, 3, 4, 5, 6}
	for _, v := range expected {
		if !s.Has(v) {
			t.Errorf("Union missing %d", v)
		}
	}
}

func TestFuncIntersect(t *testing.T) {
	a, b := setupSets()
	s := Intersect(a, b)
	expected := []uint64{3, 4}
	for _, v := range expected {
		if !s.Has(v) {
			t.Errorf("Intersect missing %d", v)
		}
	}
}

func TestFuncDifference(t *testing.T) {
	a, b := setupSets()
	s := Difference(a, b)
	expected := []uint64{1, 2}
	for _, v := range expected {
		if !s.Has(v) {
			t.Errorf("Difference missing %d", v)
		}
	}
	if s.Has(3) || s.Has(4) {
		t.Error("Difference contains elements from B")
	}
}

func TestFuncSymmetricDifference(t *testing.T) {
	a, b := setupSets()
	s := DiffNot(a, b)
	expected := []uint64{1, 2, 5, 6}
	for _, v := range expected {
		if !s.Has(v) {
			t.Errorf("DiffNot missing %d", v)
		}
	}
	if s.Has(3) || s.Has(4) {
		t.Error("DiffNot contains common elements")
	}
}

// ================== 集合运算测试 (方法版本/原地操作) ==================

func TestMethodUnion(t *testing.T) {
	a, b := setupSets()
	a.Union(b)
	expected := []uint64{1, 2, 3, 4, 5, 6}
	for _, v := range expected {
		if !a.Has(v) {
			t.Errorf("Method Union missing %d", v)
		}
	}
}

func TestMethodIntersect(t *testing.T) {
	a, b := setupSets()
	a.Intersect(b)
	if !a.Has(3) || !a.Has(4) {
		t.Error("Method Intersect missing common elements")
	}
	if a.Has(1) || a.Has(2) || a.Has(5) || a.Has(6) {
		t.Error("Method Intersect retained non-common elements")
	}
}

func TestMethodDifference(t *testing.T) {
	a, b := setupSets()
	a.Difference(b)
	if !a.Has(1) || !a.Has(2) {
		t.Error("Method Difference missing A-only elements")
	}
	if a.Has(3) || a.Has(4) {
		t.Error("Method Difference retained common elements")
	}
}

func TestMethodSymmetricDifference(t *testing.T) {
	a, b := setupSets()
	a.DiffNot(b)
	expected := []uint64{1, 2, 5, 6}
	for _, v := range expected {
		if !a.Has(v) {
			t.Errorf("Method SymmetricDifference missing %d", v)
		}
	}
}

// ================== 集合关系测试 ==================

func TestIsSubset(t *testing.T) {
	a := NewSet(200)
	b := NewSet(100)
	c := NewSet(10)

	a.Add(1)
	a.Add(2)

	b.Add(1)
	b.Add(2)
	b.Add(3)

	c.Add(1)
	c.Add(4)

	if !IsSubset(a, b) {
		t.Error("a should be subset of b")
	}
	if IsSubset(b, a) {
		t.Error("b should not be subset of a")
	}
	if IsSubset(a, c) {
		t.Error("a should not be subset of c")
	}
	if Equal(a, c) {
		t.Error("a should not be Equal of c")
	}
}

func TestIsSuperset(t *testing.T) {
	a := NewSet(100)
	b := NewSet(100)

	a.Add(1)
	a.Add(2)
	b.Add(1)

	if !IsSuperset(a, b) {
		t.Error("a should be superset of b")
	}
}

func TestEqual(t *testing.T) {
	a := NewSet(100)
	b := NewSet(100)
	c := NewSet(100)

	a.Add(1)
	a.Add(2)
	b.Add(1)
	b.Add(2)
	c.Add(1)

	if !Equal(a, b) {
		t.Error("a and b should be equal")
	}
	if Equal(a, c) {
		t.Error("a and c should not be equal")
	}
}

// ================== 并发安全测试 ==================

func TestConcurrentAddDelete(t *testing.T) {
	s := NewSet(10000)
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

	// if s.ReCount() != 1000 {
	// 	t.Errorf("After concurrent add, count = %d, want 1000", s.ReCount())
	// }

	// 并发删除偶数，同时并发读取
	for i := uint64(0); i < 1000; i++ {
		wg.Add(1)
		go func(val uint64) {
			defer wg.Done()
			if val%2 == 0 {
				s.Del(val)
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
