package sets_test

import (
	"sets"
	"testing"
)

// // ================================================== mux ==================================================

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
			_ = s.Has(i & cap)
			i++
		}
	})
}

func BenchmarkAdd_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(shortCap)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		var i uint64
		for pb.Next() {
			_ = s.Add(i & cap)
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
			_ = s.Remove(i & cap)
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

func BenchmarkMin_Best_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Min()
			s.Add(1)
		}
	})
}

func BenchmarkMin_Mid_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(cap >> 1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Min()
			s.Add(cap >> 1)
		}
	})
}

func BenchmarkMin_Worse_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(cap - 1)
	s.Add(cap - 2)
	s.Add(cap - 3)
	s.Add(cap - 4)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Min()
			s.Add(cap - 4)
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

func BenchmarkMax_Best_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(cap - 1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Max()
			s.Add(cap - 1)
		}
	})
}

func BenchmarkMax_Mid_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(cap >> 1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Max()
			s.Add(cap >> 1)
		}
	})
}

func BenchmarkMax_Worse_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Max()
			s.Add(1)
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
		}
	})
}

func BenchmarkTakeMin_Best_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.TakeMin()
			s.Add(1)
		}
	})
}

func BenchmarkTakeMin_Worse_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(cap)
	s.Add(cap - 1)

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
		}
	})
}

func BenchmarkCopy_MuxSet(b *testing.B) {
	var s sets.MuxSet
	s.Init(shortCap)
	for i := 0; i < shortCap; i++ {
		s.Add(uint64(i))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = s.Copy()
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
			s.Clean()
		}
	})
}
