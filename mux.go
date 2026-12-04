package sets

import (
	"math/bits"
	"sync"
	"sync/atomic"
	"unsafe"
)

const (
	muxShift = 6
	muxMask  = 1<<muxShift - 1

	DefaultCap = 1 << 8  // 默认容量
	MaxCap     = 1 << 32 // 最大容量
)

func decodeIdxMod(val uint64) (idx, mod uint64) {
	return val >> muxShift, val & muxMask
}

func encodeIdxMod(idx, mod uint64) (val uint64) {
	return (idx << muxShift) | mod
}

// MuxSet is a set based on bit array
// safe for concurrent use by multiple goroutines
type MuxSet struct {
	mu      sync.RWMutex
	initTag atomic.Bool   // 初始化标志
	expand  atomic.Bool   // 是否扩容标志
	maxCap  uint64        // 最大容量
	maxVal  atomic.Uint64 // 最大值,初始化时赋值 0
	minVal  atomic.Uint64 // 最小值,初始化时赋值 maxCap
	lenData uint64        // len(data)，用于计算idx是否溢出
	num     atomic.Uint32 // 元素个数
	data    []uint64
}

// Expand 设置是否自动扩容，默认不自动扩容
func (s *MuxSet) Expand(b bool) {
	s.expand.Store(b)
}

// NewSet 创建一个MuxSet
func NewSet(cap uint64) *MuxSet {
	var s MuxSet
	s.Init(cap)
	return &s
}

// Init 初始化,cap为最大容量，如果cap<1,则默认为:DefaultCap
func (s *MuxSet) Init(cap uint64) {
	if !s.isNotInit() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.initInLock(cap)
}

func (s *MuxSet) isNotInit() bool {
	return s.initTag.Load() == false
}

func (s *MuxSet) initInLock(cap uint64) {
	if cap < 1 {
		cap = DefaultCap
	}
	if cap > MaxCap {
		cap = MaxCap
	}
	lenData := cap>>muxShift + 1
	s.num.Store(0)
	s.minVal.Store(cap) //最小值存入cap，只需按大小比较即可
	s.maxVal.Store(0)   //最大值存入0，后面再更新
	s.data = make([]uint64, lenData)
	s.lenData = lenData
	s.maxCap = cap
	s.initTag.Store(true)
}

// Has 判断 val 是否存在
func (s *MuxSet) Has(val uint64) bool {
	if s.Empty() {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.Empty() {
		return false
	}
	idx, mod := decodeIdxMod(val)
	if s.idxOverFlow(idx) {
		return false
	}
	return s.data[idx]&(1<<mod) != 0
}

// Contains 判断 vals 是否全部存在
// 如果 vals 为空，则返回 true.
// 空集是任何集合的子集。
func (s *MuxSet) Contains(vals ...uint64) bool {
	if len(vals) == 0 {
		return true
	}
	if s.Empty() {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.Empty() {
		return false
	}
	for _, val := range vals {
		idx, mod := decodeIdxMod(val)
		if s.idxOverFlow(idx) {
			return false
		}
		if s.data[idx]&(1<<mod) == 0 {
			return false
		}
	}
	return true
}

func (s *MuxSet) idxOverFlow(idx uint64) bool {
	return idx >= s.lenData
}

func (s *MuxSet) getMin() (val uint64) {
	return s.minVal.Load()
}

func (s *MuxSet) getMax() (val uint64) {
	return s.maxVal.Load()
}

// Add 添加元素,返回是否添加成功
// 如果未初始化，则自动初始化，cap=max(val, DefaultCap)
func (s *MuxSet) Add(val uint64) bool {
	if s.isNotInit() {
		s.Init(max(val, DefaultCap))
	}
	if val > s.maxCap && !s.expand.Load() {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if val > s.maxCap {
		// 可能并发修改 expand,需要重新判断
		if !s.expand.Load() {
			return false
		}
		s.expandInLock(val)
	}

	idx, mod := decodeIdxMod(val)
	if s.data[idx]&(1<<mod) != 0 {
		return true
	}

	// 添加 val
	s.data[idx] |= 1 << mod

	// 更新最小最大值
	if val > s.getMax() {
		s.maxVal.Store(val)
	}
	if val < s.getMin() {
		s.minVal.Store(val)
	}
	// 增加数量
	s.num.Add(1)
	return true
}

// BatchAdd 批量添加元素,返回添加成功的数量
// 如果未初始化，则自动初始化，cap=max(val, DefaultCap)
func (s *MuxSet) BatchAdd(vals ...uint64) int {
	if len(vals) == 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	maxVal := s.maxCap
	// 扩容检测
	if s.expand.Load() || s.isNotInit() {
		for _, v := range vals {
			if v > maxVal {
				maxVal = v
			}
		}
		if s.isNotInit() {
			s.initInLock(maxVal)
		}
		if s.expand.Load() && maxVal > s.maxCap {
			s.expandInLock(maxVal)
		}
	}

	addNum, newNum := 0, 0
	for _, val := range vals {
		if val > maxVal {
			// 超范围不添加
			continue
		}
		idx, mod := decodeIdxMod(val)
		if s.idxOverFlow(idx) {
			continue
		}
		addNum++
		if s.data[idx]&(1<<mod) != 0 {
			continue
		}
		s.data[idx] |= 1 << mod
		newNum++

		// 更新最小最大值
		if val > s.getMax() {
			s.maxVal.Store(val)
		}
		if val < s.getMin() {
			s.minVal.Store(val)
		}
	}

	// 增加数量
	s.num.Add(uint32(newNum))
	return addNum
}

func (s *MuxSet) expandInLock(val uint64) {
	if val <= s.maxCap {
		return
	}
	// expand
	idx, _ := decodeIdxMod(val)
	if s.idxOverFlow(idx) {
		oldData := s.data
		s.data = make([]uint64, idx+1)
		s.lenData = idx + 1
		if s.num.Load() > 0 { // 防止空数组拷贝
			copy(s.data, oldData)
		}
	}
	s.maxCap = val
}

// Remove 删除元素,返回是否删除成功
func (s *MuxSet) Remove(val uint64) (loaded bool) {
	if s.Empty() {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() || s.data == nil {
		return false
	}
	idx, mod := decodeIdxMod(val)
	if s.idxOverFlow(idx) {
		return false
	}
	if s.data[idx]&(1<<mod) == 0 {
		return false
	}
	// 减少数量,再删除
	s.num.Add(^uint32(0))
	s.data[idx] &^= 1 << mod
	if s.Empty() {
		// 将最小最大值重置
		s.resetMinMax()
		return true
	}

	// 更新最小最大值
	if val == s.getMax() {
		s.updateMax(int(idx))
	}
	if val == s.getMin() {
		s.updateMin(int(idx))
	}
	return true
}

// BatchRemove 批量删除元素,返回删除成功的数量
func (s *MuxSet) BatchRemove(vals ...uint64) (delNum int) {
	if s.Empty() || len(vals) == 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() {
		return 0
	}
	delNum = 0
	for _, val := range vals {
		idx, mod := decodeIdxMod(val)
		if s.idxOverFlow(idx) {
			continue
		}
		if s.data[idx]&(1<<mod) == 0 {
			continue
		}
		delNum++
		s.data[idx] &^= 1 << mod
	}
	if s.num.Add(uint32(delNum)) == 0 {
		s.resetMinMax()
		return delNum
	}
	s.updateMin(0)
	s.updateMax(int(s.lenData) - 1)
	return delNum
}

// NOTIC: s.minVal.Store(s.maxCap)
// 调用该函数前必须保证s.maxCap不等于0
func (s *MuxSet) resetMinMax() {
	s.maxVal.Store(0)
	s.minVal.Store(s.maxCap)
}

// 同时更新最小最大值
func (s *MuxSet) updateMinMax() {
	if s.num.Load() == 0 && s.maxCap != 0 {
		s.resetMinMax()
		return
	}
	// num!=0,表示data中至少有一个元素
	minIdx := 0
	for i := 0; i < int(s.lenData); i++ {
		v := s.data[i]
		if v != 0 {
			s.minVal.Store(encodeIdxMod(uint64(i), uint64(bits.TrailingZeros64(v))))
			minIdx = i
			break
		}
	}
	// 只有一个元素，最大最小值都是该元素
	if s.num.Load() == 1 {
		s.maxVal.Store(s.minVal.Load())
		return
	}
	for i := int(s.lenData) - 1; i >= minIdx; i-- {
		v := s.data[i]
		if v != 0 {
			s.maxVal.Store(encodeIdxMod(uint64(i), uint64(63-bits.LeadingZeros64(v))))
			return
		}
	}
	// if not found,do nothing
	// s.maxVal.Store(0)
	// s.minVal.Store(s.maxCap)
}

// 从 s.data[begin] 开始更新最小值,返回最后一个非0元素的下标
func (s *MuxSet) updateMin(begin int) (last int) {
	for i := begin; i < int(s.lenData); i++ {
		v := s.data[i]
		if v != 0 {
			s.minVal.Store(encodeIdxMod(uint64(i), uint64(bits.TrailingZeros64(v))))
			return i
		}
	}
	// if not found
	s.minVal.Store(s.maxCap)
	return int(s.lenData) - 1
}

// 从 s.data[begin] 开始更新最大值,返回最后一个非0元素的下标
func (s *MuxSet) updateMax(begin int) (last int) {
	// notice: union等操作直接修改了data,data可能只剩1个元素，
	// 但是该元素不知道是否是最大值，所以需要重新计算
	for i := begin; i >= 0; i-- {
		v := s.data[i]
		if v != 0 {
			s.maxVal.Store(encodeIdxMod(uint64(i), uint64(63-bits.LeadingZeros64(v))))
			return i
		}
	}
	// if not found
	s.maxVal.Store(0)
	return 0
}

// Min 获取最小值
func (s *MuxSet) Min() (val uint64, loaded bool) {
	if s.Empty() {
		return 0, false
	}
	return s.getMin(), true
}

// Max 获取最大值
func (s *MuxSet) Max() (val uint64, loaded bool) {
	if s.Empty() {
		return 0, false
	}
	return s.getMax(), true
}

// TakeMin 获取并删除最小值
func (s *MuxSet) TakeMin() (val uint64, loaded bool) {
	if s.Empty() {
		return 0, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() || s.data == nil {
		return 0, false
	}
	s.num.Add(^uint32(0))
	val = s.getMin()
	idx, mod := decodeIdxMod(val)
	s.data[idx] &^= (1 << mod)
	if s.Empty() {
		// 将最小最大值重置
		s.resetMinMax()
		return val, true
	}

	// 更新最小值
	s.updateMin(int(idx))
	return val, true
}

// TakeMax 获取并删除最大值
func (s *MuxSet) TakeMax() (val uint64, loaded bool) {
	if s.Empty() {
		return 0, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() || s.data == nil {
		return 0, false
	}
	// 先减少数量,提高Empty并发性能
	s.num.Add(^uint32(0))
	val = s.getMax()
	idx, mod := decodeIdxMod(val)
	s.data[idx] &^= (1 << mod)
	if s.Empty() {
		// 将最小最大值重置
		s.resetMinMax()
		return val, true
	}

	// 更新最大值
	s.updateMax(int(idx))
	return val, true
}

// Len 获取元素数量
func (s *MuxSet) Len() int {
	return int(s.num.Load())
}

// Cap 获取集合容量
func (s *MuxSet) Cap() int {
	return int(s.maxCap)
}

// Empty 判断是否为空
func (s *MuxSet) Empty() bool {
	return s.num.Load() == 0
}

// Clone 返回一个副本
func (s *MuxSet) Clone() *MuxSet {
	if s.Empty() {
		var cp MuxSet
		cp.Init(s.maxCap)
		return &cp
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var cp MuxSet
	cp.Init(s.maxCap)
	copy(cp.data, s.data)
	cp.maxCap = s.maxCap
	cp.minVal.Store(s.getMin())
	cp.maxVal.Store(s.getMax())
	cp.num.Store(s.num.Load())
	return &cp
}

// Range 遍历集合,返回 false 则停止遍历
// 该函数在锁内进行，请勿在遍历过程中使用锁
func (s *MuxSet) Range(f func(uint64) bool) {
	if s.Empty() {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.Empty() || s.data == nil {
		return
	}
	for i, item := range s.data {
		for item != 0 {
			lowBit := item & (^(item - 1))
			mod := uint64(bits.TrailingZeros64(lowBit))
			num := encodeIdxMod(uint64(i), mod)
			if !f(num) {
				return
			}
			item &= (item - 1)
		}
	}
}

// Slice 返回集合的切片
func (s *MuxSet) Slice() []uint64 {
	if s.Empty() {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.Empty() {
		return nil
	}
	res := make([]uint64, 0, s.num.Load())
	for i, item := range s.data {
		for item != 0 {
			lowBit := item & (^(item - 1))
			mod := uint64(bits.TrailingZeros64(lowBit))
			num := encodeIdxMod(uint64(i), mod)
			res = append(res, num)
			item &= (item - 1)
		}
	}
	return res
}

// Clear 清空集合
func (s *MuxSet) Clear() {
	if s.Empty() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() {
		return
	}
	s.initInLock(s.maxCap)
}

// Union 并集
// 将 other 合并到 set 中,返回 set.
func (s *MuxSet) Union(other *MuxSet) *MuxSet {
	if other == nil || other.Empty() || other == s {
		// s集并空集，或者并自身，则直接返回
		return s
	}
	unlock := lockBoth(s, other)
	defer unlock()

	if s.data == nil {
		s.initInLock(other.maxCap)
	}

	if s.lenData < other.lenData {
		s.expandInLock(other.maxCap)
	}
	for i, v := range other.data {
		s.data[i] |= v
	}

	// 重新计算count
	s.recount()
	s.maxVal.Store(max(s.getMax(), other.getMax()))
	s.minVal.Store(min(s.getMin(), other.getMin()))

	return s
}

// Intersection 交集
// 将 set 和 other 共有的元素存到 set 中,返回 set.
func (s *MuxSet) Intersection(other *MuxSet) *MuxSet {
	if other == nil || other.Empty() {
		// s集与空集求交集，则直接清空s集
		s.Clear()
		return s
	}
	if other == s || s.Empty() {
		// s集与自身求交集，或者s集是空集，则直接返回
		return s
	}
	// 如果 s 与 other 没有交集，则直接清空 s
	if s.getMax() < other.getMin() ||
		s.getMin() > other.getMax() {
		s.Clear()
		return s
	}
	unlock := lockBoth(s, other)
	defer unlock()

	// 如果 other 为 nil，则清空当前集合
	if other.Empty() {
		s.initInLock(s.maxCap)
		return s
	}

	sLen := len(s.data)
	oLen := len(other.data)
	minLen := min(sLen, oLen)
	for i := 0; i < minLen; i++ {
		s.data[i] &= other.data[i]
	}

	// 清理多出的部分
	if sLen > oLen {
		for i := oLen; i < sLen; i++ {
			s.data[i] = 0
		}
	}
	s.recount()
	// 更新最大最小值
	s.updateMinMax()
	return s
}

// Difference 差集
// 从 set 中删除包含 other 中有的元素,返回 set.
func (s *MuxSet) Difference(other *MuxSet) *MuxSet {
	if other == nil || other.Empty() || s.Empty() {
		// s集与空集求差集，或者s集是空集，直接返回
		return s
	}
	if other == s {
		// s集与自身求差集，则直接清空s集
		s.Clear()
		return s
	}
	// 如果 s 与 other 没有交集，则直接返回
	if s.getMax() < other.getMin() || s.getMin() > other.getMax() {
		return s
	}
	unlock := lockBoth(s, other)
	defer unlock()

	minlen := min(len(s.data), len(other.data))
	for i := 0; i < minlen; i++ {
		s.data[i] &^= other.data[i]
	}

	s.recount()

	// 更新最大最小值
	s.updateMinMax()
	return s
}

// Complement 补集
// set 与 other 的补集，将other并入set中,同时删除共有部分
func (s *MuxSet) Complement(other *MuxSet) *MuxSet {
	if other == nil || other.Empty() {
		// s集与空集求补集，则直接返回
		return s
	}
	if other == s {
		// s集与自身求补集，则直接清空s集
		s.Clear()
		return s
	}
	unlock := lockBoth(s, other)
	defer unlock()

	if s.data == nil {
		s.initInLock(other.maxCap)
	}

	if s.lenData < other.lenData {
		s.expandInLock(other.maxCap)
	}
	for i, v := range other.data {
		s.data[i] ^= v
	}

	// 重新计算count
	s.recount()
	// 更新最大最小值
	s.updateMinMax()
	return s
}

func (s *MuxSet) recount() {
	count := 0
	for _, v := range s.data {
		if v == 0 {
			continue
		}
		count += bits.OnesCount64(v)

	}
	s.num.Store(uint32(count))
}

// IsSubset 判断 set 是否是 other 的子集
func (s *MuxSet) IsSubset(other *MuxSet) bool {
	// a是b的超集，则b是a的子集
	return other.IsSuperset(s)
}

// IsSuperset 判断 set 是 other 的超集
func (s *MuxSet) IsSuperset(other *MuxSet) bool {
	// set 是 other 的超集，则 other 是 set 的子集
	if other == nil || other.Empty() || other == s {
		// 空集是任何集合的子集，自身也是自身的子集
		return true
	}
	if s.Empty() {
		// s集为空，other不为空，则set不是other的超集
		//
		// 前面已经判断过other为空集，可以不用再判断了
		// if other.Empty() {
		// 	return true
		// }
		return false
	}
	if s.getMax() < other.getMax() ||
		s.getMin() > other.getMin() {
		return false
	}
	// 按指针地址顺序加锁，小的先加锁防止死锁
	unlock := lockBoth(s, other)
	defer unlock()

	if s.getMax() < other.getMax() ||
		s.getMin() > other.getMin() {
		return false
	}
	// 处理超出部分,other超出部分如果有元素，则不是子集
	if s.lenData < other.lenData {
		for i := s.lenData; i < other.lenData; i++ {
			if other.data[i] != 0 {
				return false
			}
		}
	}
	minLen := min(s.lenData, other.lenData)
	for i := 0; i < int(minLen); i++ {
		aa := s.data[i]
		bb := other.data[i]
		if bb != (aa & bb) {
			return false
		}
	}
	return true
}

// Equal 判断两个集合是否相等
func (s *MuxSet) Equal(other *MuxSet) bool {
	// if other == nil || other.Empty() || other == s {
	// 	// ohter 为空集,或者 s 和 other 是同一个集合
	// 	if s.Empty() || other == s {
	// 		// s也为空集，或者 s 和 other 是同一个集合,则相等
	// 		return true
	// 	}
	// 	// s不为空集，则不相等
	// 	return false
	// }
	// // other不为空集，s为空集，则不相等
	// if s.Empty() {
	// 	return false
	// }
	sEmpty := s.Empty()
	oEmpty := (other == nil) || other.Empty()
	if sEmpty && oEmpty {
		// 两者为空
		return true
	}
	if sEmpty || oEmpty {
		// 一个为空，一个不为空，则不相等
		return false
	}
	if s == other {
		// 同一个对象，则相等
		return true
	}

	// s和other不为空集，快速判断，如果最大值和最小值不相等，则不相等
	if s.getMax() != other.getMax() ||
		s.getMin() != other.getMin() {
		return false
	}

	// 按指针地址顺序加锁，小的先加锁防止死锁
	unlock := lockBoth(s, other)
	defer unlock()

	// dobul check
	if s.Empty() != other.Empty() {
		return false
	}
	if s.getMax() != other.getMax() ||
		s.getMin() != other.getMin() {
		return false
	}

	if s.lenData > other.lenData {
		// s 超出部分如果有元素，则不等
		for i := other.lenData; i < s.lenData; i++ {
			if s.data[i] != 0 {
				return false
			}
		}
	}

	if s.lenData < other.lenData {
		// other 超出部分如果有元素，则不等
		for i := s.lenData; i < other.lenData; i++ {
			if other.data[i] != 0 {
				return false
			}
		}
	}

	minLen := min(s.lenData, other.lenData)
	for i := uint64(0); i < minLen; i++ {
		if s.data[i] != other.data[i] {
			return false
		}
	}
	return true
}

func Union(a, b *MuxSet) *MuxSet {
	if b == nil || b.Empty() || b == a {
		// a集并空集，或者并自身，则直接返回
		return a.Clone()
	}
	if a == nil || a.Empty() {
		// a集为空，b不为空，则直接返回b
		return b.Clone()
	}
	return a.Clone().Union(b)
}

func Intersection(a, b *MuxSet) *MuxSet {
	if b == nil || b.Empty() {
		// a集与空集求交集，则直接返回空集
		var c MuxSet
		if a != nil {
			c.Init(a.maxCap)
		}
		return &c
	}
	if b == a || a.Empty() {
		// a集与自身求交集返回自身a，或者a集是空集直接返回a空集
		return a.Clone()
	}
	// 快速判断，如果最大值和最小值不相交，则交集为空集
	if a.getMax() < b.getMin() ||
		a.getMin() > b.getMax() {
		var c MuxSet
		c.Init(a.maxCap)
		return &c
	}
	return a.Clone().Intersection(b)
}

func Difference(a, b *MuxSet) *MuxSet {
	if b == nil || b.Empty() || a.Empty() {
		// a集与空集求差集，或者b集是空集，直接返回a集
		if a == nil || a.Empty() {
			var c MuxSet
			if a != nil {
				c.Init(a.maxCap)
			}
			return &c
		}
		return a.Clone()
	}
	if b == a {
		// a集与自身求差集，则直接返回空集
		var c MuxSet
		c.Init(a.maxCap)
		return &c
	}
	// 快速判断，如果没有交集,直接返回a集
	if a.getMax() < b.getMin() ||
		a.getMin() > b.getMax() {
		return a.Clone()
	}
	return a.Clone().Difference(b)
}

func Complement(a, b *MuxSet) *MuxSet {
	if b == nil || b.Empty() {
		// a集与空集求补集，则直接返回a集
		if a == nil || a.Empty() {
			var c MuxSet
			if a != nil {
				c.Init(a.maxCap)
			}
			return &c
		}
		return a.Clone()
	}
	if b == a {
		// a集与自身求补集，则直接返回空集
		var c MuxSet
		c.Init(a.maxCap)
		return &c
	}
	return a.Clone().Complement(b)
}

func lockBoth(a, b *MuxSet) (unlock func()) {
	ptra := uintptr(unsafe.Pointer(&a.mu))
	ptrb := uintptr(unsafe.Pointer(&b.mu))
	if ptra < ptrb {
		a.mu.Lock()
		b.mu.Lock()
		return func() {
			b.mu.Unlock()
			a.mu.Unlock()
		}
	}
	b.mu.Lock()
	a.mu.Lock()
	return func() {
		a.mu.Unlock()
		b.mu.Unlock()
	}
}

// // 分块处理 a和b 公共部分元素，如果有一个不满足条件，则返回false
// func chunkFunk(a, b *MuxSet, f func(a, b uint64) bool) bool {
// 	const chunkSize = 1 << 12
// 	chunkA := make([]uint64, chunkSize)
// 	chunkB := make([]uint64, chunkSize)
// 	minLen := min(a.lenData, b.lenData)
// 	for i := uint64(0); i < minLen; i += chunkSize {
// 		// 当前块实际长度
// 		curChunkSize := uint64(chunkSize)
// 		if i+curChunkSize > minLen {
// 			curChunkSize = minLen - i
// 		}

// 		a.mu.RLock()
// 		b.mu.RLock()
// 		copy(chunkA, a.data[i:i+curChunkSize])
// 		copy(chunkB, b.data[i:i+curChunkSize])
// 		b.mu.RUnlock()
// 		a.mu.RUnlock()

// 		for j := uint64(0); j < curChunkSize; j++ {
// 			if !f(chunkA[j], chunkB[j]) {
// 				return false
// 			}
// 		}
// 	}
// 	// 超出部分
// 	return true
// }
