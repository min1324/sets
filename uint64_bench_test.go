package sets_test

import (
	"sets"
	"testing"
)

const (
	cap      = 1<<16 - 1
	shortCap = 1<<8 - 1
)

func BenchmarkHas_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkAdd_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkRemove_BitSet(b *testing.B) {
	var s sets.BitSet
	s.Init(cap)
	for i := 0; i < cap; i++ {
		s.Add(uint64(i & cap))
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		var i uint64
		for pb.Next() {
			_ = s.Del(i & cap)
			i++
		}
	})
}

func BenchmarkMin_Empty_BitSet(b *testing.B) {
	var s sets.BitSet
	s.Init(cap)
	s.Add(1)
	s.Del(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Min()
		}
	})
}

func BenchmarkMin_Best_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkMin_Mid_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkMin_Worse_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkMax_Empty_BitSet(b *testing.B) {
	var s sets.BitSet
	s.Init(cap)
	s.Add(1)
	s.Del(1)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = s.Max()
		}
	})
}

func BenchmarkMax_Best_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkMax_Mid_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkMax_Worse_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkTakeMin_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkTakeMin_Best_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkTakeMin_Worse_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkTakeMax_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkCopy_BitSet(b *testing.B) {
	var s sets.BitSet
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

func BenchmarkClean_BitSet(b *testing.B) {
	var s sets.BitSet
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
