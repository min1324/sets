package sets

import (
	"math/bits"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

func NewUint64Set(max uint64) *Uint64Set {
	var s Uint64Set
	s.Init(max)
	return &s
}

// Uint64Set 数字集合
type Uint64Set struct {
	once sync.Once

	max uint64 // max value
	// 最高1位位标记位，
	// 高31位是版本位，
	// 低32位有效位
	data []uint64 // cap(data) = (max+32)/32
}

const (
	bitShift = 5
	mask     = 1<<bitShift - 1
)

const (
	sysBit   = 64
	flagBit  = 1
	verBit   = sysBit - dataBit - flagBit
	dataBit  = 32
	verShift = dataBit
	// |flag|ver|data|
	// |63||62|...|32|31|30|...|0|
	verMark  = (1<<verBit - 1) //0x7fffffff
	dataMask = 1<<dataBit - 1
	flagMask = 1 << 63 // 直接mask不用移位
)

func isGrowing(item uint64) bool {
	return item&flagMask != 0
}

func unpackItem(item uint64) (data, ver uint64) {
	data = item & dataMask
	ver = (item >> verShift) & verMark
	return
}

func packItem(data, ver uint64) (item uint64) {
	return ((ver & verMark) << verShift) | (data & dataMask)
}

func encodeValue(idx uint64, mod uint64) uint64 {
	return (idx << bitShift) | mod
}

// decodeValue 解包,返回 idx, mod
// num = idx*32 +mod
//
// idx: data索引, idx = num/32 <=> num>>5
// mod: data[idx]中存储的值
func decodeValue(num uint64) (idx uint64, mod uint64) {
	return num >> bitShift, num & mask
}

func (s *Uint64Set) Init(max uint64) {
	s.once.Do(func() {
		s.max = max
		idx := max >> bitShift
		s.data = make([]uint64, idx+1)
		// atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&s.data)),
		// 	unsafe.Pointer(&data))
		// runtime.KeepAlive(data)
	})
}

func (s *Uint64Set) Has(val uint64) bool {
	if s.data == nil {
		return false
	}
	if val > s.max {
		return false
	}
	idx, mod := decodeValue(val)
	valBit := uint64(1) << mod
	item := atomic.LoadUint64(&s.data[idx]) & dataMask
	return item&valBit != 0
}

func (s *Uint64Set) Add(val uint64) bool {
	if val > s.max {
		return false
	}
	if s.data == nil {
		s.Init(val)
	}
	idx, mod := decodeValue(val)
	valBit := uint64(1) << mod
	for {
		item := atomic.LoadUint64(&s.data[idx])
		data, ver := unpackItem(item)
		if data&valBit != 0 {
			return true
		}
		if isGrowing(item) {
			runtime.Gosched()
			continue
		}
		newItem := packItem(data|valBit, ver+1)
		if atomic.CompareAndSwapUint64(&s.data[idx], item, newItem) {
			return true
		}
	}
}

func (s *Uint64Set) Delete(val uint64) {
	if val > s.max {
		return
	}
	if s.data == nil {
		return
	}
	idx, mod := decodeValue(val)
	valBit := uint64(1) << mod
	for {
		item := atomic.LoadUint64(&s.data[idx])
		data, ver := unpackItem(item)
		if data&valBit == 0 {
			return
		}
		if isGrowing(item) {
			runtime.Gosched()
			continue
		}
		newItem := packItem(data&^valBit, ver+1)
		if atomic.CompareAndSwapUint64(&s.data[idx], item, newItem) {
			return
		}
	}
}

func (s *Uint64Set) Range(f func(uint64) bool) {
	catrue := make([]uint64, len(s.data))
	for i := 0; i < len(s.data); i++ {
		catrue[i] = atomic.LoadUint64(&s.data[i])
	}
	for i := 0; i < len(catrue); i++ {
		item := catrue[i] & dataMask
		for item != 0 {
			lowBit := item & -item
			mod := uint64(bits.TrailingZeros64(lowBit))
			num := encodeValue(uint64(i), mod)
			if !f(num) {
				return
			}
			item &= item - 1
		}
	}
}

func (s *Uint64Set) Slice() []uint64 {
	var result []uint64
	s.Range(func(num uint64) bool {
		result = append(result, num)
		return true
	})
	return result
}

func (s *Uint64Set) Min() uint64 {
	if s.data == nil {
		return 0
	}
	for i := 0; i < len(s.data); i++ {
		item := atomic.LoadUint64(&s.data[i]) & dataMask
		if item != 0 {
			// lowbit: 最低位1
			mod := uint64(bits.TrailingZeros64(item))
			num := encodeValue(uint64(i), mod)
			return num
		}
	}
	return 0
}

func (s *Uint64Set) Max() uint64 {
	if s.data == nil {
		return 0
	}
	for i := len(s.data) - 1; i >= 0; i-- {
		item := atomic.LoadUint64(&s.data[i]) & dataMask
		if item != 0 {
			mod := uint64(63 - bits.LeadingZeros64(item))
			num := encodeValue(uint64(i), mod)
			return num
		}

	}
	return 0
}

func (s *Uint64Set) TakeMin() (uint64, bool) {
	i := 0
	spin := 1
	for i < len(s.data) {
		item := atomic.LoadUint64(&s.data[i])
		data, ver := unpackItem(item)
		if data == 0 {
			i++
			continue
		}
		if isGrowing(item) {
			runtime.Gosched()
			continue
		}
		mod := uint64(bits.TrailingZeros64(data))
		newItem := packItem(data&^(1<<mod), ver+1)
		if !atomic.CompareAndSwapUint64(&s.data[i], item, newItem) {
			// i = 0 // 重新开始，如果不需要，注释这行
			time.Sleep(time.Nanosecond * time.Duration(spin))
			spin <<= 1
			if spin > 1000 {
				spin = 1
			}
			continue
		}
		num := encodeValue(uint64(i), mod)
		return num, true
	}
	return 0, false
}

func (s *Uint64Set) TakeMax() (uint64, bool) {
	i := len(s.data) - 1
	spin := 1
	for i >= 0 {
		item := atomic.LoadUint64(&s.data[i])
		data, ver := unpackItem(item)
		if data == 0 {
			i--
			continue
		}

		// mod := uint64(bits.Len64(data) - 1)
		mod := uint64(63 - bits.LeadingZeros64(data))
		newItem := packItem(data&^(1<<mod), ver+1)
		if isGrowing(item) {
			runtime.Gosched()
			continue
		}
		if !atomic.CompareAndSwapUint64(&s.data[i], item, newItem) {
			// i = len(s.data) - 1 // 重新开始，如果不需要，注释这行
			time.Sleep(time.Nanosecond * time.Duration(spin))
			spin <<= 1
			if spin > 1000 {
				spin = 1
			}
			continue
		}
		num := encodeValue(uint64(i), mod)
		return num, true
	}
	return 0, false
}

func (s *Uint64Set) Clear() {
	data := make([]uint64, s.max>>bitShift+1)
	s.data = data
	// atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&s.data)),
	// 	unsafe.Pointer(&data))
}

func (s *Uint64Set) Copy() *Uint64Set {
	var copy Uint64Set
	copy.Init(s.max)
	for i := 0; i < len(s.data); i++ {
		copy.data[i] = atomic.LoadUint64(&s.data[i])
		// for {
		// 	src := atomic.LoadUint64(&s.data[i])
		// 	if atomic.CompareAndSwapUint64(&copy.data[i], 0, src) {
		// 		break
		// 	}
		// }
	}
	return &copy
}

func (s *Uint64Set) ReCount() int {
	var count = 0
	for i := 0; i < len(s.data); i++ {
		item := atomic.LoadUint64(&s.data[i]) & dataMask
		count += bits.OnesCount64(item)
	}
	return count
}

// 将other并入s, other为空则忽略
// 如果other比s大，则s会扩容
// 扩容并发访问值可能丢掉
func (s *Uint64Set) Union(other *Uint64Set) *Uint64Set {
	lens := len(s.data)
	leno := len(other.data)
	if leno == 0 {
		return s
	}
	if lens < leno {
		newData := make([]uint64, leno)
		for i := 0; i < lens; i++ {
			otherItem := atomic.LoadUint64(&other.data[i]) & dataMask
			for {
				item := atomic.LoadUint64(&s.data[i]) & dataMask
				if atomic.CompareAndSwapUint64(&s.data[i], item, item|flagMask) {
					// 旧的冻结，然后用新的替换，所以不用存other在旧里
					newItem := (item | otherItem) &^ flagMask
					atomic.StoreUint64(&newData[i], newItem)
					break
				}
			}
		}
		// 拷贝 other 剩余的
		for i := lens; i < leno; i++ {
			item := atomic.LoadUint64(&other.data[i]) & dataMask
			atomic.StoreUint64(&newData[i], item)
		}
		s.data = newData
		// atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&s.data)), unsafe.Pointer(&newData))
		s.max = other.max
		return s
	}
	// 不需扩容
	for i := 0; i < leno; i++ {
		for {
			aItem := atomic.LoadUint64(&s.data[i])
			bItem := atomic.LoadUint64(&other.data[i]) & dataMask
			if bItem == 0 {
				break
			}
			newItem := (aItem | bItem) & dataMask
			if atomic.CompareAndSwapUint64(&s.data[i], aItem, newItem) {
				break
			}
		}
	}
	return s
}

// 交集 a 和 b 都有
func (s *Uint64Set) Intersect(other *Uint64Set) *Uint64Set {
	minLen := min(len(s.data), len(other.data))
	for i := 0; i < minLen; i++ {
		for {
			aItem := atomic.LoadUint64(&s.data[i])
			bItem := atomic.LoadUint64(&other.data[i])
			newItem := (aItem & bItem) & dataMask
			if atomic.CompareAndSwapUint64(&s.data[i], aItem, newItem) {
				break
			}
		}
	}
	// 清理 s 比 other 多的
	for i := minLen; i < len(s.data); i++ {
		for {
			item := atomic.LoadUint64(&s.data[i])
			data, ver := unpackItem(item)
			if data == 0 {
				break
			}
			newItem := packItem(0, ver+1)
			if atomic.CompareAndSwapUint64(&s.data[i], item, newItem) {
				break
			}
		}
	}
	return s
}

// 在 s 不在 other 中
func (s *Uint64Set) Difference(other *Uint64Set) *Uint64Set {
	minLen := min(len(s.data), len(other.data))
	for i := 0; i < minLen; i++ {
		for {
			sItem := atomic.LoadUint64(&s.data[i])
			oItem := atomic.LoadUint64(&other.data[i])
			newItem := (sItem &^ oItem) & dataMask
			if atomic.CompareAndSwapUint64(&s.data[i], sItem, newItem) {
				break
			}
		}
	}
	return s
}

// 对称差集 a 或 b 有，但不同时都有
func (s *Uint64Set) SymmetricDifference(other *Uint64Set) *Uint64Set {
	lens := len(s.data)
	leno := len(other.data)
	if lens < leno {
		// 扩容
		newData := make([]uint64, leno)
		for i := 0; i < lens; i++ {
			othData := atomic.LoadUint64(&other.data[i]) & dataMask
			for {
				item := atomic.LoadUint64(&s.data[i]) & dataMask
				if atomic.CompareAndSwapUint64(&s.data[i], item, item|flagMask) {
					// 旧的冻结，然后用新的替换，所以不用存other在旧里
					data, ver := unpackItem(item)
					atomic.StoreUint64(&newData[i], packItem(data^othData, ver+1))
					break
				}
			}
		}
		for i := lens; i < leno; i++ {
			othData := atomic.LoadUint64(&other.data[i]) & dataMask
			atomic.StoreUint64(&newData[i], packItem(othData, 0))
		}
		// TODO 并发访问值可能丢掉
		s.data = newData
		// atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&s.data)), unsafe.Pointer(&newData))
		s.max = other.max
		return s
	}

	// lens >= leno,不需扩容
	for i := 0; i < leno; i++ {
		for {
			aItem := atomic.LoadUint64(&s.data[i])
			bItem := atomic.LoadUint64(&other.data[i]) & dataMask
			newItem := (aItem ^ bItem)
			if atomic.CompareAndSwapUint64(&s.data[i], aItem, newItem) {
				break
			}
		}
	}
	return s
}
func maxmin(x, y int) (max, min int) {
	if x > y {
		return x, y
	}
	return y, x
}

// 并集 a 或 b 有
func Union(a, b *Uint64Set) *Uint64Set {
	var s Uint64Set
	maxValue := max(a.max, b.max)
	maxLen, minLen := maxmin(len(a.data), len(b.data))
	s.Init(maxValue)
	for i := 0; i < minLen; i++ {
		aItem := atomic.LoadUint64(&a.data[i]) & dataMask
		bItem := atomic.LoadUint64(&b.data[i]) & dataMask
		atomic.StoreUint64(&s.data[i], packItem(aItem|bItem, 0))
	}
	if len(a.data) < len(b.data) {
		for i := minLen; i < maxLen; i++ {
			bItem := atomic.LoadUint64(&b.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(bItem, 0))
		}
	} else {
		for i := minLen; i < maxLen; i++ {
			aItem := atomic.LoadUint64(&a.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(aItem, 0))
		}
	}
	return &s
}

// 交集 a 和 b 都有
func Intersect(a, b *Uint64Set) *Uint64Set {
	var s Uint64Set
	maxValue := max(a.max, b.max)
	minLen := min(len(a.data), len(b.data))
	s.Init(maxValue)
	for i := 0; i < minLen; i++ {
		aItem := atomic.LoadUint64(&a.data[i]) & dataMask
		bItem := atomic.LoadUint64(&b.data[i]) & dataMask
		atomic.StoreUint64(&s.data[i], packItem(aItem&bItem, 0))
	}
	return &s
}

// 差集 在 a 中不在 b 中
func Difference(a, b *Uint64Set) *Uint64Set {
	var s Uint64Set
	maxValue := max(a.max, b.max)
	maxLen, minLen := maxmin(len(a.data), len(b.data))
	s.Init(maxValue)
	for i := 0; i < minLen; i++ {
		aItem := atomic.LoadUint64(&a.data[i]) & dataMask
		bItem := atomic.LoadUint64(&b.data[i]) & dataMask
		atomic.StoreUint64(&s.data[i], packItem(aItem&^bItem, 0))
	}
	if len(a.data) > len(b.data) {
		for i := minLen; i < maxLen; i++ {
			atomic.StoreUint64(&s.data[i], atomic.LoadUint64(&a.data[i]))
		}
	}
	return &s
}

// 对称差集 a 或 b 有，但不同时都有
func SymmetricDifference(a, b *Uint64Set) *Uint64Set {
	var s Uint64Set
	maxValue := max(a.max, b.max)
	maxLen, minLen := maxmin(len(a.data), len(b.data))
	s.Init(maxValue)
	for i := 0; i < minLen; i++ {
		aItem := atomic.LoadUint64(&a.data[i]) & dataMask
		bItem := atomic.LoadUint64(&b.data[i]) & dataMask
		atomic.StoreUint64(&s.data[i], packItem(aItem^bItem, 0))
	}
	if len(a.data) < len(b.data) {
		for i := minLen; i < maxLen; i++ {
			bItem := atomic.LoadUint64(&b.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(bItem, 0))
		}
	} else {
		for i := minLen; i < maxLen; i++ {
			aItem := atomic.LoadUint64(&a.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(aItem, 0))
		}
	}
	return &s
}

// 判断 a 是否是 b 的子集
func IsSubset(a, b *Uint64Set) bool {
	la := len(a.data)
	lb := len(b.data)
	if la > lb {
		// a 的长度大于 b，如果超出部分有元素
		// 那么一定不是子集
		for i := lb; i < la; i++ {
			if atomic.LoadUint64(&a.data[i])&dataMask != 0 {
				return false
			}
		}
	}
	minlen := min(len(a.data), len(b.data))
	for i := 0; i < minlen; i++ {
		itemA := atomic.LoadUint64(&a.data[i]) & dataMask
		itemB := atomic.LoadUint64(&b.data[i]) & dataMask
		if itemA&itemB != itemA {
			return false
		}
	}
	return true
}

// 判断 a 是否是 b 的超集
// 即 b 是否是 a 的子集
func IsSuperset(a, b *Uint64Set) bool {
	return IsSubset(b, a)
}

// 判断 a 和 b 是否相等
func Equal(a, b *Uint64Set) bool {
	lenA, lenB := len(a.data), len(b.data)
	maxLen := max(lenA, lenB)
	for i := 0; i < maxLen; i++ {
		var itemA, itemB uint64
		if i < lenA {
			itemA = atomic.LoadUint64(&a.data[i]) & dataMask
		}
		if i < lenB {
			itemB = atomic.LoadUint64(&b.data[i]) & dataMask
		}
		if itemA != itemB {
			return false
		}
	}
	return true
}
