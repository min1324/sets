package sets

// // ================== 基础功能测试 ==================

// func TestAddHasDelete_Mux(t *testing.T) {
// 	s := NewMuxSet(1000)

// 	// 测试添加和查找
// 	s.Add(1)
// 	s.Add(64)
// 	s.Add(1000) // 边界值

// 	if !s.Has(1) || !s.Has(64) || !s.Has(1000) {
// 		t.Error("Add/Has failed for valid values")
// 	}
// 	if s.Has(2) {
// 		t.Error("Has returned true for non-existent value")
// 	}
// 	if s.Has(1001) {
// 		t.Error("Has returned true for out-of-bounds value")
// 	}
// 	s.Del(1000)
// 	// 测试删除
// 	s.Del(64)
// 	if s.Has(64) {
// 		t.Error("Delete failed")
// 	}
// 	s.Del(64) // 重复删除不应报错
// 	s.Del(1)

// 	for i := 0; i < 1000; i++ {
// 		s.Add(uint64(i))
// 	}
// 	for i := 999; i >= 0; i-- {
// 		if !s.Del(uint64(i)) {
// 			t.Errorf("Delete failed for %d", i)
// 		}
// 	}
// }

// func TestNotInitFunc_Mux(t *testing.T) {
// 	var s MuxSet
// 	s.Difference(nil)
// 	s.DiffNot(nil)
// 	s.Union(nil)
// 	s.Intersect(nil)

// 	s.TakeMax()
// 	s.TakeMin()
// 	s.Max()
// 	s.Min()
// 	s.Clean()
// 	s.Copy()
// 	s.Has(1)
// 	s.Del(1)
// }

// // func TestPublicNotInitFunc(t *testing.T) {
// // 	Union(nil, nil)
// // 	Intersect(nil, nil)
// // 	Difference(nil, nil)
// // 	DiffNot(nil, nil)
// // 	IsSubset(nil, nil)
// // 	IsSuperset(nil, nil)
// // 	Equal(nil, nil)
// // }

// func TestMinMax_Mux(t *testing.T) {
// 	s := NewMuxSet(1000)
// 	s.Add(500)
// 	s.Add(1)
// 	s.Add(999)

// 	if m, ok := s.Min(); m != 1 || !ok {
// 		t.Errorf("Min() = %d,%v want 1", m, ok)
// 	}
// 	if m, ok := s.Max(); m != 999 || !ok {
// 		t.Errorf("Max() = %d,%v want 999", m, ok)
// 	}

// 	// 测试空集合
// 	emptySet := NewMuxSet(100)
// 	if m, ok := emptySet.Min(); m != 0 || ok {
// 		t.Error("Empty set Min/Max should be 0")
// 	}
// 	if m, ok := emptySet.Max(); m != 0 || ok {
// 		t.Error("Empty set Min/Max should be 0")
// 	}
// }

// func TestTakeMinMax_Mux(t *testing.T) {
// 	s := NewMuxSet(1000)
// 	s.Add(10)
// 	s.Add(14)
// 	s.Add(15)
// 	s.Add(20)

// 	// TakeMin
// 	val, ok := s.TakeMin()
// 	if !ok || val != 10 {
// 		t.Errorf("TakeMin() = (%d, %v), want (10, true)", val, ok)
// 	}
// 	if s.Has(10) {
// 		t.Error("TakeMin did not delete element")
// 	}

// 	// TakeMax
// 	val, ok = s.TakeMax()
// 	if !ok || val != 20 {
// 		t.Errorf("TakeMax() = (%d, %v), want (20, true)", val, ok)
// 	}
// 	if s.Has(20) {
// 		t.Error("TakeMax did not delete element")
// 	}
// 	s.TakeMax()
// 	s.TakeMax()

// 	// 空集合 Take
// 	val, ok = s.TakeMin()
// 	if ok || val != 0 {
// 		t.Errorf("TakeMin() on empty set = (%d, %v), want (0, false)", val, ok)
// 	}
// }

// func TestKfifo_mux(t *testing.T) {
// 	for _, v := range []uint64{31, 32, 63, 64, 65, 127, 128, 129} {
// 		t.Logf("%v>>muxShift+1:%v", v, v>>muxShift+1)
// 	}
// 	for _, item := range []uint32{1 << 5, 1 << 25, 1 << 31, 1<<32 - 1} {
// 		t.Logf("LeadingZeros32(%v):%v,mod:%v", item, bits.LeadingZeros32(item), 31-bits.LeadingZeros32(item))
// 	}

// 	// t.Fail()
// }

// func TestGrow_Mux(t *testing.T) {
// 	s := NewMuxSet(10)
// 	s.Expand(true)

// 	// s.Add(13)
// 	// t.Fatalf("s.max %v", s.maxCap)

// 	var maxVal = 1 << 7
// 	for i := 0; i < maxVal; i++ {
// 		s.Add(uint64(i))
// 	}
// 	for i := 0; i < maxVal; i++ {
// 		if !s.Has(uint64(i)) {
// 			t.Errorf("Grow failed at %d,cap:%v,len:%v", i, s.maxCap, s.lenData)
// 		}
// 	}
// }

// func TestConcurrentAccess_Mux(t *testing.T) {
// 	s := NewMuxSet(2000)
// 	var wg sync.WaitGroup
// 	for i := 0; i < 1000; i++ {
// 		wg.Add(1)
// 		go func(i int) {
// 			defer wg.Done()
// 			s.Add(uint64(i))
// 		}(i)
// 	}
// 	wg.Wait()

// }

// func TestClearAndCopy_Mux(t *testing.T) {
// 	s := NewMuxSet(100)
// 	s.Add(1)
// 	s.Add(2)

// 	cp := s.Copy()
// 	if !cp.Has(1) || !cp.Has(2) {
// 		t.Fatal("Copy failed to copy elements")
// 	}

// 	s.Clean()
// 	if s.Has(1) || s.Has(2) {
// 		t.Fatal("Clear failed")
// 	}
// 	t.Logf("clean:%v", s)
// 	if v, ok := s.TakeMin(); v != 0 || ok {
// 		t.Fatalf("Clear did not reset take min=%v,%v", v, ok)
// 	}

// 	// 确保副本不受影响
// 	if !cp.Has(1) || !cp.Has(2) {
// 		t.Fatal("Copy was affected by original's Clear")
// 	}
// }

// // // ================== 集合运算测试 (函数版本) ==================

// func setupSets_Mux() (*MuxSet, *MuxSet) {
// 	a := NewMuxSet(100)
// 	b := NewMuxSet(100)
// 	// A = {1, 2, 3, 4}
// 	a.Add(1)
// 	a.Add(2)
// 	a.Add(3)
// 	a.Add(4)
// 	// B = {3, 4, 5, 6}
// 	b.Add(3)
// 	b.Add(4)
// 	b.Add(5)
// 	b.Add(6)
// 	return a, b
// }

// // func TestFuncUnion_Mux(t *testing.T) {
// // 	a, b := setupSets_Mux()
// // 	s := Union(a, b)
// // 	expected := []uint64{1, 2, 3, 4, 5, 6}
// // 	for _, v := range expected {
// // 		if !s.Has(v) {
// // 			t.Errorf("Union missing %d", v)
// // 		}
// // 	}
// // }

// // func TestFuncIntersect_Mux(t *testing.T) {
// // 	a, b := setupSets_Mux()
// // 	s := Intersect(a, b)
// // 	expected := []uint64{3, 4}
// // 	for _, v := range expected {
// // 		if !s.Has(v) {
// // 			t.Errorf("Intersect missing %d", v)
// // 		}
// // 	}
// // }

// // func TestFuncDifference_Mux(t *testing.T) {
// // 	a, b := setupSets_Mux()
// // 	s := Difference(a, b)
// // 	expected := []uint64{1, 2}
// // 	for _, v := range expected {
// // 		if !s.Has(v) {
// // 			t.Errorf("Difference missing %d", v)
// // 		}
// // 	}
// // 	if s.Has(3) || s.Has(4) {
// // 		t.Error("Difference contains elements from B")
// // 	}
// // }

// // func TestFuncSymmetricDifference_Mux(t *testing.T) {
// // 	a, b := setupSets_Mux()
// // 	s := DiffNot(a, b)
// // 	expected := []uint64{1, 2, 5, 6}
// // 	for _, v := range expected {
// // 		if !s.Has(v) {
// // 			t.Errorf("DiffNot missing %d", v)
// // 		}
// // 	}
// // 	if s.Has(3) || s.Has(4) {
// // 		t.Error("DiffNot contains common elements")
// // 	}
// // }

// // ================== 集合运算测试 (方法版本/原地操作) ==================

// func TestMethodUnion_Mux(t *testing.T) {
// 	a, b := setupSets_Mux()
// 	a.Union(b)
// 	expected := []uint64{1, 2, 3, 4, 5, 6}
// 	for _, v := range expected {
// 		if !a.Has(v) {
// 			t.Errorf("Method Union missing %d", v)
// 		}
// 	}
// }

// func TestMethodIntersect_Mux(t *testing.T) {
// 	a, b := setupSets_Mux()
// 	a.Intersect(b)
// 	if !a.Has(3) || !a.Has(4) {
// 		t.Error("Method Intersect missing common elements")
// 	}
// 	if a.Has(1) || a.Has(2) || a.Has(5) || a.Has(6) {
// 		t.Error("Method Intersect retained non-common elements")
// 	}
// }

// func TestMethodDifference_Mux(t *testing.T) {
// 	a, b := setupSets_Mux()
// 	a.Difference(b)
// 	if !a.Has(1) || !a.Has(2) {
// 		t.Error("Method Difference missing A-only elements")
// 	}
// 	if a.Has(3) || a.Has(4) {
// 		t.Error("Method Difference retained common elements")
// 	}
// }

// func TestMethodSymmetricDifference_Mux(t *testing.T) {
// 	a, b := setupSets_Mux()
// 	a.DiffNot(b)
// 	expected := []uint64{1, 2, 5, 6}
// 	for _, v := range expected {
// 		if !a.Has(v) {
// 			t.Errorf("Method SymmetricDifference missing %d", v)
// 		}
// 	}
// }

// // // ================== 集合关系测试 ==================

// // func TestIsSubset_Mux(t *testing.T) {
// // 	a := NewMuxSet(200)
// // 	b := NewMuxSet(100)
// // 	c := NewMuxSet(10)

// // 	a.Add(1)
// // 	a.Add(2)

// // 	b.Add(1)
// // 	b.Add(2)
// // 	b.Add(3)

// // 	c.Add(1)
// // 	c.Add(4)

// // 	if !IsSubset(a, b) {
// // 		t.Error("a should be subset of b")
// // 	}
// // 	if IsSubset(b, a) {
// // 		t.Error("b should not be subset of a")
// // 	}
// // 	if IsSubset(a, c) {
// // 		t.Error("a should not be subset of c")
// // 	}
// // 	if Equal(a, c) {
// // 		t.Error("a should not be Equal of c")
// // 	}
// // }

// // func TestIsSuperset_Mux(t *testing.T) {
// // 	a := NewMuxSet(100)
// // 	b := NewMuxSet(100)

// // 	a.Add(1)
// // 	a.Add(2)
// // 	b.Add(1)

// // 	if !IsSuperset(a, b) {
// // 		t.Error("a should be superset of b")
// // 	}
// // }

// // func TestEqual_Mux(t *testing.T) {
// // 	a := NewMuxSet(100)
// // 	b := NewMuxSet(100)
// // 	c := NewMuxSet(100)

// // 	a.Add(1)
// // 	a.Add(2)
// // 	b.Add(1)
// // 	b.Add(2)
// // 	c.Add(1)

// // 	if !Equal(a, b) {
// // 		t.Error("a and b should be equal")
// // 	}
// // 	if Equal(a, c) {
// // 		t.Error("a and c should not be equal")
// // 	}
// // }

// // ================== 并发安全测试 ==================

// func TestConcurrentAddDelete_Mux(t *testing.T) {
// 	s := NewMuxSet(10000)
// 	var wg sync.WaitGroup

// 	// 并发添加 0 ~ 999
// 	for i := uint64(0); i < 1000; i++ {
// 		wg.Add(1)
// 		go func(val uint64) {
// 			defer wg.Done()
// 			s.Add(val)
// 		}(i)
// 	}
// 	wg.Wait()

// 	// if s.ReCount() != 1000 {
// 	// 	t.Errorf("After concurrent add, count = %d, want 1000", s.ReCount())
// 	// }

// 	// 并发删除偶数，同时并发读取
// 	for i := uint64(0); i < 1000; i++ {
// 		wg.Add(1)
// 		go func(val uint64) {
// 			defer wg.Done()
// 			if val%2 == 0 {
// 				s.Del(val)
// 			} else {
// 				_ = s.Has(val)
// 			}
// 		}(i)
// 	}
// 	wg.Wait()

// 	// 验证只剩下奇数
// 	for i := uint64(0); i < 1000; i++ {
// 		if i%2 == 0 && s.Has(i) {
// 			t.Errorf("Concurrent delete failed for %d", i)
// 		}
// 		if i%2 != 0 && !s.Has(i) {
// 			t.Errorf("Concurrent read/delete affected odd number %d", i)
// 		}
// 	}
// }
