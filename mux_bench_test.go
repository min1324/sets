package sets_test

import (
	"sets"
	"testing"
)

const (
	cap      = 1 << 16
	shortCap = 1 << 8
)

// ================================================== mux ==================================================

func BenchmarkHas_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkAdd_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkAdd_Expand_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(shortCap)
	s.Expand(true)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		var i uint64
		for pb.Next() {
			_ = s.Add(i)
			i++
		}
	})
}

func BenchmarkRemove_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkMin_Empty_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkMin_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Min()
		}
	})
}

func BenchmarkMax_Empty_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkMax_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(cap - 1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Max()
		}
	})
}

func BenchmarkTakeMin_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkTakeMin_Worse_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkTakeMax_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkClone_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkSlice_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

func BenchmarkClean_MuxSet(b *testing.B) {
	var s sets.MuxSet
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

// ================================================== mux ==================================================

func newFactorMux() (a, b *sets.MuxSet) {
	var s, t sets.MuxSet
	s.Init(1 << 10)
	t.Init(1 << 12)
	for i := 0; i < 1<<10; i++ {
		s.Add(uint64(i))
	}
	for i := 1 << 8; i < 1<<12; i++ {
		t.Add(uint64(i))
	}

	return &s, &t
}

func BenchmarkUnion_Mux(b *testing.B) {
	s, t := newFactorMux()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sets.Union(s, t)
		}
	})
}

func BenchmarkIntersect_Mux(b *testing.B) {
	s, t := newFactorMux()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sets.Intersection(s, t)
		}
	})
}

func BenchmarkDifference_Mux(b *testing.B) {
	s, t := newFactorMux()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sets.Difference(s, t)
		}
	})
}

func BenchmarkComplement_Mux(b *testing.B) {
	s, t := newFactorMux()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sets.Complement(s, t)
		}
	})
}

func BenchmarkEqual_Mux(b *testing.B) {
	var s, t sets.MuxSet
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

func BenchmarkIsSubSet_Mux(b *testing.B) {
	var s, t sets.MuxSet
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
