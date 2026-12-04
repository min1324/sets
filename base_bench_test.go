package sets_test

import (
	"sets"
	"testing"
)

// ================================================== mux ==================================================

func newSet() *sets.Scope[uint64] {
	var s sets.Scope[uint64]
	return &s
}

func BenchmarkHas_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	for i := 0; i < cap>>1; i++ {
		s.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		var i uint64
		for pb.Next() {
			_ = s.Has(i)
			i++
		}
	})
}

func BenchmarkAdd_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		var i uint64
		for pb.Next() {
			_ = s.Add(i)
			i++
		}
	})
}

func BenchmarkRemove_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	for i := 0; i < cap; i++ {
		s.Add(uint64(i & cap))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		var i uint64
		for pb.Next() {
			_ = s.Remove(i)
			i++
		}
	})
}

func BenchmarkMin_Empty_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	s.Add(1)
	s.Remove(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Min()
		}
	})
}

func BenchmarkMin_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	s.Add(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Min()
		}
	})
}

func BenchmarkMax_Empty_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	s.Add(1)
	s.Remove(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Max()
		}
	})
}

func BenchmarkMax_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	s.Add(cap - 1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Max()
		}
	})
}

func BenchmarkTakeMin_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	for i := 0; i < cap; i++ {
		s.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.TakeMin()
			s.Add(cap >> 1)
		}
	})
}

func BenchmarkTakeMin_Worse_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	s.Add(cap - 3)
	s.Add(cap - 2)
	s.Add(cap - 1)
	s.Add(cap)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			min, _ := s.TakeMin()
			s.Add(min)
		}
	})
}

func BenchmarkTakeMax_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	for i := 0; i < cap; i++ {
		s.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.TakeMax()
			s.Add(cap >> 1)
		}
	})
}

func BenchmarkClone_Scope(b *testing.B) {
	s := newSet()
	s.Init(shortCap)
	for i := 0; i < shortCap; i++ {
		s.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			a := s.Clone()
			_ = a
		}
	})
}

func BenchmarkSlice_Scope(b *testing.B) {
	s := newSet()
	s.Init(shortCap)
	for i := 0; i < shortCap; i++ {
		s.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = s.Slice()
		}
	})
}

func BenchmarkClean_Scope(b *testing.B) {
	s := newSet()
	s.Init(cap)
	for i := 0; i < cap; i++ {
		s.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			s.Clear()
		}
	})
}

// =======================================================================

func newFactorScope() (a, b *sets.Scope[uint64]) {
	var s, t sets.Scope[uint64]
	s.InitRange(0, 1<<12)
	t.InitRange(1<<8, 1<<14)
	for i := 0; i < 1<<10; i++ {
		s.Add(uint64(i))
	}
	for i := 1 << 8; i < 1<<12; i++ {
		t.Add(uint64(i))
	}

	return &s, &t
}

func BenchmarkUnion_Scope(b *testing.B) {
	s, t := newFactorScope()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sets.UnionScope(s, t)
		}
	})
}

func BenchmarkIntersect_Scope(b *testing.B) {
	s, t := newFactorScope()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sets.IntersectionScope(s, t)
		}
	})
}

func BenchmarkDifference_Scope(b *testing.B) {
	s, t := newFactorScope()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sets.DifferenceScope(s, t)
		}
	})
}

func BenchmarkComplement_Scope(b *testing.B) {
	s, t := newFactorScope()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sets.ComplementScope(s, t)
		}
	})
}

func BenchmarkEqual_Scope(b *testing.B) {
	var s, t sets.Scope[uint64]
	s.Init(shortCap)
	t.Init(shortCap)
	for i := 0; i < shortCap; i++ {
		s.Add(uint64(i))
		t.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = s.Equal(&t)
		}
	})
}

func BenchmarkIsSubSet_Scope(b *testing.B) {
	var s, t sets.Scope[uint64]
	s.Init(shortCap)
	t.Init(shortCap)
	for i := 0; i < shortCap; i++ {
		s.Add(uint64(i))
		t.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = s.IsSubset(&t)
		}
	})
}
