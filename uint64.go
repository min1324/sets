package sets

import (
	"math/bits"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

func nextPowerOfTwo(length int) uint {
	shift := uint(bits.Len(uint(length)))
	return uint(1 << shift)
}

func NewUint64Set(max uint64) *BitSet {
	var s BitSet
	s.Init(max)
	return &s
}

// BitSet 数字集合
type BitSet struct {
	once sync.Once

	done atomic.Uint32 // done = 1表示已经完成初始化

	max uint64 // max value
	// 最高1位位标记位，
	// 高31位是版本位，
	// 低32位有效位
	data []uint64 // cap(data) = (max+32)/32
}

const (
	bitShift = 5
	mask     = 1<<bitShift - 1
	maxCap   = 1 << 32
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
// mod: data[idx]中存储的位，如果mod=5,则存在右往左数五位
func decodeValue(num uint64) (idx uint64, mod uint64) {
	return num >> bitShift, num & mask
}

func (s *BitSet) Init(maxVal uint64) {
	s.lazyInit(maxVal)
}

// may concurrent with clean
func (s *BitSet) lazyInit(maxVal uint64) {
	s.once.Do(func() {
		if maxVal < 1 || maxVal > maxCap {
			maxVal = maxCap
		}
		s.max = maxVal
		s.data = make([]uint64, (maxVal>>bitShift)+1)
		s.done.Store(1)
	})
}

func (s *BitSet) isInit() bool {
	return s.done.Load() == 1
}

func (s *BitSet) Has(val uint64) bool {
	if val > s.max && s.isInit() {
		return false
	}
	idx, mod := decodeValue(val)
	valBit := uint64(1) << mod
	item := atomic.LoadUint64(&s.data[idx]) & dataMask
	return item&valBit != 0
}

func (s *BitSet) Add(val uint64) bool {
	if val > s.max && s.isInit() {
		return false
	}
	s.lazyInit(val)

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

func (s *BitSet) Delete(val uint64) {
	if val > s.max && s.isInit() {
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

func (s *BitSet) Range(f func(uint64) bool) {
	if !s.isInit() {
		return
	}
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

func (s *BitSet) Slice() []uint64 {
	if !s.isInit() {
		return nil
	}
	var result []uint64
	s.Range(func(num uint64) bool {
		result = append(result, num)
		return true
	})
	return result
}

func (s *BitSet) Min() uint64 {
	if s.isInit() {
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

func (s *BitSet) Max() uint64 {
	if s.isInit() {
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

func (s *BitSet) TakeMin() (uint64, bool) {
	if s.isInit() {
		return 0, false
	}
	spin := 1
	for i := 0; i < len(s.data); {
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

func (s *BitSet) TakeMax() (uint64, bool) {
	if s.isInit() {
		return 0, false
	}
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

func (s *BitSet) Clean() {
	if s.isInit() {
		return
	}
	s.done.Store(0)
	for i := 0; i < len(s.data); i++ {
		s.data[i] = 0
	}
	s.done.Store(1)
}

func (s *BitSet) Copy() *BitSet {
	if s.isInit() {
		var copy BitSet
		return &copy
	}
	var copy BitSet
	copy.Init(s.max)
	for i := 0; i < len(s.data); i++ {
		copy.data[i] = atomic.LoadUint64(&s.data[i])
	}
	return &copy
}

func (s *BitSet) ReCount() int {
	var count = 0
	for i := 0; i < len(s.data); i++ {
		item := atomic.LoadUint64(&s.data[i]) & dataMask
		count += bits.OnesCount64(item)
	}
	return count
}

func (s *BitSet) growWork(delta uint64) {
	leno := len(s.data) + int(delta)
	lens := len(s.data)
	newData := make([]uint64, leno)
	for i := 0; i < lens; i++ {
		for {
			item := atomic.LoadUint64(&s.data[i]) & dataMask
			if atomic.CompareAndSwapUint64(&s.data[i], item, item|flagMask) {
				// 旧的冻结，然后用新的替换，所以不用存other在旧里
				newItem := (item) &^ flagMask
				atomic.StoreUint64(&newData[i], newItem)
				break
			}
		}
	}
	// 扩容会数据竞争
	s.data = newData
}

// 将other并入s, other为空则忽略
// 如果other比s大，则s会扩容
// 扩容并发访问值可能丢掉
func (s *BitSet) Union(other *BitSet) *BitSet {
	if other == nil {
		return s
	}
	if !s.isInit() {
		s.Init(other.max)
	}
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
		// 扩容会数据竞争
		s.data = newData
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
func (s *BitSet) Intersect(other *BitSet) *BitSet {
	if other == nil {
		s.Clean()
		return s
	}
	if !s.isInit() {
		return s
	}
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
func (s *BitSet) Difference(other *BitSet) *BitSet {
	if other == nil {
		return s
	}
	if !s.isInit() {
		return s
	}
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
func (s *BitSet) SymmetricDifference(other *BitSet) *BitSet {
	if other == nil {
		return s
	}
	if !s.isInit() {
		s.Init(other.max)
	}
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
					// 旧的冻结，然后用新的替换，所以不用将other存在旧里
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
