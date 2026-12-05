package sets

import (
	"container/list"
	"math/bits"
	"sync"
	"sync/atomic"

	"golang.org/x/exp/constraints"
)

// kfifo 返回 2^n-1，其中 2^n >= u，用于环形缓冲区的取模计算。
// 此位操作技术将值向上取整到下一个2的幂次减1，
// 使得可以通过按位与运算代替除法来实现高效的取模操作。
// kfifo(128) =127, kfifo(129) = 255。
// 如果 u 为 0 则返回 0，以避免下溢。
// 另见：Linux 内核 kfifo 实现。
func kfifo(u uint64) uint64 {
	if u == 0 {
		return 0
	}
	u -= 1 // 调整0值：确保最小结果
	u |= u >> 1
	u |= u >> 2
	u |= u >> 4
	u |= u >> 8
	u |= u >> 16
	u |= u >> 32 // 处理64位类型的高32位
	return u
}

// Bucket 存储一组 MuxSet，每个 MuxSet 存储 bukCap 个数字。
// 对于范围很大，但是数量不多的情况，可以显著减少内存占用。
// 可以在初始化时设置每个 MuxSet 的容量，最小1<<6。
// 容量是2的幂次，以避免除法操作。
type Bucket[T constraints.Integer] struct {
	once     sync.Once
	init     bool
	bukCap   uint64 // 1<<bukShift 每个MuxSet的容量
	bukMark  uint64 // bukCap-1
	bukShift uint64

	maxIdx uint64 // MuxSet 的最大索引[0,maxIdx]

	// map[idx]MuxSet,每个MuxSet存储 bukCap 个数字
	// map中存入的idx是uint64类型，如果读取其他类型的值会读取不到。
	// 需要统一使用uint64类型来存储和读取。
	data sync.Map
	// TODO: 用有序数组或者链表存储idx，减少遍历次数
	// 在 getSet 中更新
	// idxSlice []uint64
}

func (b *Bucket[T]) decodeBucketIdxMod(val T) (idx, mod uint64) {
	return uint64(val) >> b.bukShift, uint64(val) & b.bukMark
}

func (b *Bucket[T]) encodeBucketIdxMod(idx, mod uint64) (val T) {
	return T(idx<<b.bukShift | mod)
}

func (b *Bucket[T]) isNotInit() bool {
	return b.init == false
}

func (b *Bucket[T]) Init() {
	b.InitCap(scopeCap)
}

func (b *Bucket[T]) InitCap(eachCap uint64) {
	b.once.Do(func() {
		if eachCap < scopeCap {
			eachCap = scopeCap
		}
		mark := kfifo(eachCap)
		b.bukShift = uint64(bits.TrailingZeros64(mark + 1))
		b.bukMark = mark
		b.bukCap = mark + 1
		b.init = true
	})
}

// 获取 idx 对应的 MuxSet ，如果不存在则创建
func (b *Bucket[T]) getSet(idx uint64) *MuxSet {
	// TODO init or grow
	val, loaded := b.data.Load(idx)
	if !loaded {
		var set MuxSet
		set.Init(b.bukCap)
		val, loaded = b.data.LoadOrStore(idx, &set)
		if !loaded {
			// 存入成功，更新 maxIdx 等。
			maxIdx := atomic.LoadUint64(&b.maxIdx)
			if idx > maxIdx {
				// maxIdx 只增不减
				for idx > atomic.LoadUint64(&b.maxIdx) {
					idx = atomic.SwapUint64(&b.maxIdx, max(idx, maxIdx))
				}
				// for idx > maxIdx {
				// 	if atomic.CompareAndSwapUint64(&b.maxIdx, maxIdx, idx) {
				// 		break
				// 	}
				// 	maxIdx = atomic.LoadUint64(&b.maxIdx)
				// }
			}
		}
	}
	return val.(*MuxSet)
}

// 读取 idx 对应的 MuxSet ，如果不存在则返回 nil
func (b *Bucket[T]) loadSet(idx uint64) (s *MuxSet, loaded bool) {
	m, ok := b.data.Load(idx)
	if !ok {
		return nil, false
	}
	return m.(*MuxSet), true
}

// 升序遍历每个 MuxSet，执行 f 函数
func (b *Bucket[T]) rangeIncSet(f func(s *MuxSet, idx uint64) (stop bool)) {
	maxIdx := atomic.LoadUint64(&b.maxIdx)
	// TODO: 用有序数组或者链表存储idx，减少遍历次数
	for i := 0; i < int(maxIdx+1); i++ {
		set, loaded := b.loadSet(uint64(i))
		if !loaded {
			continue
		}
		if f(set, uint64(i)) {
			break
		}
	}
}

// 降序遍历每个 MuxSet，执行 f 函数
func (b *Bucket[T]) rangeDecSet(f func(s *MuxSet, idx uint64) (stop bool)) {
	maxIdx := atomic.LoadUint64(&b.maxIdx)
	// TODO: 用有序数组或者链表存储idx，减少遍历次数
	for i := int(maxIdx); i >= 0; i-- {
		set, loaded := b.loadSet(uint64(i))
		if !loaded {
			continue
		}
		if f(set, uint64(i)) {
			break
		}
	}
}

func (b *Bucket[T]) Add(v T) bool {
	if b.isNotInit() {
		b.Init()
	}
	idx, mod := b.decodeBucketIdxMod(v)
	set := b.getSet(idx)
	return set.Add(mod)
}

func (b *Bucket[T]) Remove(v T) bool {
	idx, mod := b.decodeBucketIdxMod(v)
	set, loaded := b.loadSet(idx)
	if !loaded {
		return false
	}
	return set.Remove(mod)
}

func (b *Bucket[T]) Has(v T) bool {
	idx, mod := b.decodeBucketIdxMod(v)
	set, loaded := b.loadSet(idx)
	if !loaded {
		return false
	}
	return set.Has(mod)
}

func (b *Bucket[T]) Min() (val T, loaded bool) {
	var minval, minidx uint64
	b.rangeIncSet(func(s *MuxSet, idx uint64) (stop bool) {
		val, ok := s.Min()
		if !ok {
			return false
		}
		minval, minidx = val, idx
		loaded = true
		return true
	})
	return b.encodeBucketIdxMod(minidx, minval), loaded
}

func (b *Bucket[T]) Max() (val T, loaded bool) {
	var maxval, maxidx uint64
	b.rangeDecSet(func(s *MuxSet, idx uint64) (stop bool) {
		val, ok := s.Max()
		if !ok {
			return false
		}
		maxval, maxidx = val, idx
		loaded = true
		return true
	})
	return b.encodeBucketIdxMod(maxidx, maxval), loaded
}

func (b *Bucket[T]) TakeMin() (val T, loaded bool) {
	var minval, minidx uint64
	b.rangeIncSet(func(s *MuxSet, idx uint64) (stop bool) {
		val, ok := s.TakeMin()
		if !ok {
			return false
		}
		minval, minidx = val, idx
		loaded = true
		return true
	})
	return b.encodeBucketIdxMod(minidx, minval), loaded
}

func (b *Bucket[T]) TakeMax() (val T, loaded bool) {
	var maxval, maxidx uint64
	b.rangeDecSet(func(s *MuxSet, idx uint64) (stop bool) {
		val, ok := s.TakeMax()
		if !ok {
			return false
		}
		maxval, maxidx = val, idx
		loaded = true
		return true
	})
	return b.encodeBucketIdxMod(maxidx, maxval), loaded
}

func (b *Bucket[T]) Clear() {
	b.rangeIncSet(func(s *MuxSet, idx uint64) (stop bool) {
		s.Clear()
		return false
	})
}

func (b *Bucket[T]) Empty() bool {
	return b.Len() == 0
}

func (b *Bucket[T]) Len() int {
	var sum = 0
	b.rangeIncSet(func(s *MuxSet, idx uint64) (stop bool) {
		sum += s.Len()
		return false
	})
	return sum
}

// Slice 返回集合的切片
func (b *Bucket[T]) Slice() []T {
	type enpty struct {
		idx uint64
		d   []uint64
	}
	sliceList := list.New()
	num := 0
	b.rangeIncSet(func(s *MuxSet, idx uint64) (stop bool) {
		sl := s.Slice()
		if len(sl) == 0 {
			return false
		}
		num += len(sl)
		sliceList.PushBack(&enpty{idx, sl})
		return false
	})
	result := make([]T, 0, num)
	e := sliceList.Front()
	for e != nil {
		val := e.Value.(*enpty)
		for _, v := range val.d {
			result = append(result, b.encodeBucketIdxMod(val.idx, v))
		}
		e = e.Next()
		// need free list?
	}
	return result
}
