package sets

import (
	"sync"
	"testing"
)

// ================== 核心位运算测试 ==================

func TestPackUnpackItem(t *testing.T) {
	testCases := []struct {
		data uint64
		ver  uint64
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
		encoded := encodeValue(tc.idx, tc.mod)
		idx, mod := decodeValue(encoded)
		if idx != tc.idx {
			t.Errorf("idx mismatch: got %d, want %d", idx, tc.idx)
		}
		if mod != tc.mod {
			t.Errorf("mod mismatch: got %d, want %d", mod, tc.mod)
		}
	}
}

// ================== 基础功能测试 ==================

func TestAddHasDelete(t *testing.T) {
	s := NewUint64Set(1000)

	// 测试添加和查找
	s.Add(1)
	s.Add(64)
	s.Add(1000) // 边界值

	if !s.Has(1) || !s.Has(64) || !s.Has(1000) {
		t.Error("Add/Has failed for valid values")
	}
	if s.Has(2) {
		t.Error("Has returned true for non-existent value")
	}
	if s.Has(1001) {
		t.Error("Has returned true for out-of-bounds value")
	}

	// 测试重复添加
	s.Add(1)
	if s.ReCount() != 3 {
		t.Errorf("Expected len 3 after duplicate add, got %d", s.ReCount())
	}

	// 测试删除
	s.Delete(64)
	if s.Has(64) {
		t.Error("Delete failed")
	}
	s.Delete(64) // 重复删除不应报错
}

func TestMinMax(t *testing.T) {
	s := NewUint64Set(1000)
	s.Add(500)
	s.Add(1)
	s.Add(999)

	if s.Min() != 1 {
		t.Errorf("Min() = %d, want 1", s.Min())
	}
	if s.Max() != 999 {
		t.Errorf("Max() = %d, want 999", s.Max())
	}

	// 测试空集合
	emptySet := NewUint64Set(100)
	if emptySet.Min() != 0 || emptySet.Max() != 0 {
		t.Error("Empty set Min/Max should be 0")
	}
}

func TestTakeMinMax(t *testing.T) {
	s := NewUint64Set(1000)
	s.Add(10)
	s.Add(20)

	// TakeMin
	val, ok := s.TakeMin()
	if !ok || val != 10 {
		t.Errorf("TakeMin() = (%d, %v), want (10, true)", val, ok)
	}
	if s.Has(10) {
		t.Error("TakeMin did not delete element")
	}

	// TakeMax
	val, ok = s.TakeMax()
	if !ok || val != 20 {
		t.Errorf("TakeMax() = (%d, %v), want (20, true)", val, ok)
	}
	if s.Has(20) {
		t.Error("TakeMax did not delete element")
	}

	// 空集合 Take
	val, ok = s.TakeMin()
	if ok || val != 0 {
		t.Errorf("TakeMin() on empty set = (%d, %v), want (0, false)", val, ok)
	}
}

func TestRangeAndSlice(t *testing.T) {
	s := NewUint64Set(100)
	expected := []uint64{5, 10, 15, 20}
	for _, v := range expected {
		s.Add(v)
	}

	var got []uint64
	s.Range(func(val uint64) bool {
		got = append(got, val)
		return true
	})

	if len(got) != len(expected) {
		t.Fatalf("Range len mismatch: got %d, want %d", len(got), len(expected))
	}

	// 由于 Range 是顺序的，可以直接比较
	for i := 0; i < len(expected); i++ {
		if got[i] != expected[i] {
			t.Errorf("Range item %d mismatch: got %d, want %d", i, got[i], expected[i])
		}
	}

	// 测试提前终止
	count := 0
	s.Range(func(val uint64) bool {
		count++
		return false // 立即终止
	})
	if count != 1 {
		t.Errorf("Range did not terminate early, count = %d", count)
	}
}

func TestClearAndCopy(t *testing.T) {
	s := NewUint64Set(100)
	s.Add(1)
	s.Add(2)

	cp := s.Copy()
	if !cp.Has(1) || !cp.Has(2) {
		t.Fatal("Copy failed to copy elements")
	}

	s.Clean()
	if s.Has(1) || s.Has(2) {
		t.Fatal("Clear failed")
	}
	t.Logf("clean:%v", s)
	if s.ReCount() != 0 {
		t.Fatalf("Clear did not reset count,%v", s.ReCount())
	}

	// 确保副本不受影响
	if !cp.Has(1) || !cp.Has(2) {
		t.Fatal("Copy was affected by original's Clear")
	}
}

// ================== 集合运算测试 (函数版本) ==================

func setupSets() (*BitSet, *BitSet) {
	a := NewUint64Set(100)
	b := NewUint64Set(100)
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
	if s.ReCount() != len(expected) {
		t.Errorf("Union count mismatch: got %d, want %d", s.ReCount(), len(expected))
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
	if s.ReCount() != len(expected) {
		t.Errorf("Intersect count mismatch: got %d, want %d", s.ReCount(), len(expected))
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
	s := SymmetricDifference(a, b)
	expected := []uint64{1, 2, 5, 6}
	for _, v := range expected {
		if !s.Has(v) {
			t.Errorf("SymmetricDifference missing %d", v)
		}
	}
	if s.Has(3) || s.Has(4) {
		t.Error("SymmetricDifference contains common elements")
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
	a.SymmetricDifference(b)
	expected := []uint64{1, 2, 5, 6}
	for _, v := range expected {
		if !a.Has(v) {
			t.Errorf("Method SymmetricDifference missing %d", v)
		}
	}
}

// ================== 集合关系测试 ==================

func TestIsSubset(t *testing.T) {
	a := NewUint64Set(200)
	b := NewUint64Set(100)
	c := NewUint64Set(10)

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
	a := NewUint64Set(100)
	b := NewUint64Set(100)

	a.Add(1)
	a.Add(2)
	b.Add(1)

	if !IsSuperset(a, b) {
		t.Error("a should be superset of b")
	}
}

func TestEqual(t *testing.T) {
	a := NewUint64Set(100)
	b := NewUint64Set(100)
	c := NewUint64Set(100)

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
	s := NewUint64Set(10000)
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

	if s.ReCount() != 1000 {
		t.Errorf("After concurrent add, count = %d, want 1000", s.ReCount())
	}

	// 并发删除偶数，同时并发读取
	for i := uint64(0); i < 1000; i++ {
		wg.Add(1)
		go func(val uint64) {
			defer wg.Done()
			if val%2 == 0 {
				s.Delete(val)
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
