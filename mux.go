package sets

import (
	"math/bits"
	"sync"
	"sync/atomic"
)

const (
	muxShift = 6
	muxMask  = 1<<muxShift - 1
)

func toIdxMod(val uint64) (idx, mod uint64) {
	return val >> muxShift, val & muxMask
}

func toValue(idx, mod uint64) uint64 {
	return (idx << muxShift) | mod
}

// MuxSet is a set based on bit array
// safe for concurrent use by multiple goroutines
type MuxSet struct {
	mu      sync.RWMutex
	initTag atomic.Bool   // 初始化标志
	expand  atomic.Bool   // 扩容标志
	maxCap  uint64        // 最大容量
	maxVal  uint64        // maximum最大值,初始化时赋值 0
	minVal  uint64        // minimum最小值,初始化时赋值 MaxCap
	lenData uint64        // len(data)
	num     atomic.Uint32 // 元素个数
	data    []uint64
}

// Expand 设置是否自动扩容，默认不自动扩容
func (s *MuxSet) Expand(b bool) {
	s.expand.Store(b)
}

func NewMuxSet(max uint64) *MuxSet {
	var s MuxSet
	s.Init(max)
	return &s
}

// Init 初始化,cap为最大值，默认为DefaultCap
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
		cap = muxMask + 1
	}
	lenData := cap>>muxShift + 1
	s.num.Store(0)
	s.maxVal = 0
	s.minVal = MaxCap
	s.data = make([]uint64, lenData)
	s.lenData = lenData
	s.maxCap = cap
	s.initTag.Store(true)
}

// Has 判断是否存在
func (s *MuxSet) Has(val uint64) bool {
	if s.Empty() {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.Empty() {
		return false
	}
	idx, mod := toIdxMod(val)
	if s.idxOverFlow(idx) {
		return false
	}
	return s.data[idx]&(1<<mod) != 0
}

func (s *MuxSet) idxOverFlow(idx uint64) bool {
	return idx >= s.lenData
}

// Add 添加元素,返回是否添加成功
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
		// expand前面已经检测过一次了,这里可以不用检测
		s.expandInLock(val)
	}

	idx, mod := toIdxMod(val)
	if s.data[idx]&(1<<mod) != 0 {
		return true
	}

	// 添加 val
	s.data[idx] |= 1 << mod

	// 更新最小最大值
	if val > s.maxVal {
		s.maxVal = val
	}
	if val < s.minVal {
		s.minVal = val
	}
	// 增加数量
	s.num.Add(1)
	return true
}

func (s *MuxSet) expandInLock(val uint64) {
	if val <= s.maxCap {
		return
	}
	// expand
	idx, _ := toIdxMod(val)
	if s.idxOverFlow(idx) {
		oldData := s.data
		s.data = make([]uint64, idx+1)
		s.lenData = idx + 1
		copy(s.data, oldData)
	}
	s.maxCap = val
}

// Remove 删除元素,返回是否删除成功
func (s *MuxSet) Remove(val uint64) (loaded bool) {
	if s.Empty() || s.isNotInit() {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() || s.data == nil {
		return false
	}
	idx, mod := toIdxMod(val)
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
		s.updateMax(0)
		return true
	}

	// 更新最小最大值
	if val == s.maxVal {
		s.updateMax(int(idx))
	}
	if val == s.minVal {
		s.updateMin(int(idx))
	}
	return true
}

// 从 s.data[begin] 开始更新最小值
func (s *MuxSet) updateMin(begin int) {
	if s.Empty() {
		s.maxVal = 0
		s.minVal = MaxCap
		return
	}
	found := false
	for i := begin; i < int(s.lenData); i++ {
		v := s.data[i]
		if v != 0 {
			s.minVal = toValue(uint64(i), uint64(bits.TrailingZeros64(v)))
			found = true
			break
		}
	}
	if !found {
		s.minVal = MaxCap
	}
}

// 从 s.data[begin] 开始更新最大值
func (s *MuxSet) updateMax(begin int) {
	if s.Empty() {
		s.maxVal = 0
		s.minVal = MaxCap
		return
	}
	found := false
	for i := begin; i >= 0; i-- {
		v := s.data[i]
		if v != 0 {
			s.maxVal = toValue(uint64(i), uint64(63-bits.LeadingZeros64(v)))
			found = true
			break
		}
	}
	if !found {
		s.maxVal = 0
	}
}

// Min 获取最小值
func (s *MuxSet) Min() (val uint64, loaded bool) {
	if s.Empty() || s.isNotInit() {
		return 0, false
	}
	return atomic.LoadUint64(&s.minVal), true
}

// Max 获取最大值
func (s *MuxSet) Max() (val uint64, loaded bool) {
	if s.Empty() || s.isNotInit() {
		return 0, false
	}
	return atomic.LoadUint64(&s.maxVal), true
}

// TakeMin 获取并删除最小值
func (s *MuxSet) TakeMin() (val uint64, loaded bool) {
	if s.Empty() || s.isNotInit() {
		return 0, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() || s.data == nil {
		return 0, false
	}

	min := s.minVal
	idx, mod := toIdxMod(min)
	newItem := s.data[idx] &^ (1 << mod)
	s.data[idx] = newItem
	s.num.Add(^uint32(0))

	// 更新最小值
	s.updateMin(int(idx))
	return min, true
}

// TakeMax 获取并删除最大值
func (s *MuxSet) TakeMax() (val uint64, loaded bool) {
	if s.Empty() || s.isNotInit() {
		return 0, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() || s.data == nil {
		return 0, false
	}
	// 先减少数量
	s.num.Add(^uint32(0))
	max := s.maxVal
	idx, mod := toIdxMod(max)
	newItem := s.data[idx] &^ (1 << mod)
	s.data[idx] = newItem

	// 更新最大值
	s.updateMax(int(idx))
	return max, true
}

// Num 获取元素数量
func (s *MuxSet) Num() uint32 {
	return s.num.Load()
}

// Empty 判断是否为空
func (s *MuxSet) Empty() bool {
	return s.num.Load() == 0
}

// Copy 返回一个副本
func (s *MuxSet) Copy() *MuxSet {
	if s.Empty() || s.isNotInit() {
		var copy MuxSet
		copy.Init(s.maxCap)
		return &copy
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var cp MuxSet
	cp.Init(s.maxCap)
	if s.data != nil {
		copy(cp.data, s.data)
		cp.maxCap = s.maxCap
		cp.minVal = s.minVal
		cp.maxVal = s.maxVal
		cp.num.Store(s.num.Load())
	}
	return &cp
}

// Range 遍历集合
func (s *MuxSet) Range(f func(uint64) bool) {
	if s.Empty() || s.isNotInit() {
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
			num := toValue(uint64(i), mod)
			if !f(num) {
				return
			}
			item &= (item - 1)
		}
	}
}

// Slice 返回集合的切片
func (s *MuxSet) Slice() []uint64 {
	res := make([]uint64, 0, s.num.Load())
	s.Range(func(val uint64) bool {
		res = append(res, val)
		return true
	})
	return res
}

// Clean 清空集合
func (s *MuxSet) Clean() {
	if s.Empty() || s.isNotInit() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.initInLock(s.maxCap)
}

// Union 并集,将 other 合并到 set 中,返回 set.
func (s *MuxSet) Union(other *MuxSet) *MuxSet {
	if other == nil || other.Empty() || other == s {
		return s
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.initInLock(other.maxCap)
	}

	other.mu.RLock()
	if s.lenData < other.lenData {
		s.expandInLock(other.maxCap)
	}
	for i, v := range other.data {
		s.data[i] |= v
	}
	other.mu.RUnlock() // 先解锁 other

	// 重新计算count
	s.recount()

	// 更新最大最小值
	s.maxVal = max(s.maxVal, other.maxVal)
	s.minVal = min(s.minVal, other.minVal)
	return s
}

// Intersect 交集,将 other 和 set 交集存到 set 中,返回 set.
func (s *MuxSet) Intersect(other *MuxSet) *MuxSet {
	if s.isNotInit() || other == nil || other.Empty() {
		s.Init(DefaultCap)
		return s
	}
	if other == s {
		return s
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// 如果 other 为 nil，则清空当前集合
	if other.Empty() {
		s.initInLock(s.maxCap)
		return s
	}

	other.mu.RLock()
	sLen := len(s.data)
	oLen := len(other.data)
	for i, v := range other.data {
		s.data[i] &= v
	}
	other.mu.RUnlock() // 先解锁 other

	// 清理多出的部分
	if sLen > oLen {
		for i := oLen; i < sLen; i++ {
			s.data[i] = 0
		}
	}
	s.recount()
	// 更新最大最小值
	s.updateMax(int(s.lenData) - 1)
	s.updateMin(0)
	return s
}

// Difference 差集,将 other 从 set 中删除,返回 set.
func (s *MuxSet) Difference(other *MuxSet) *MuxSet {
	if other == nil || other.Empty() || other == s {
		return s
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.initInLock(other.maxCap)
		return s
	}

	other.mu.RLock()
	minlen := min(len(s.data), len(other.data))
	for i := 0; i < minlen; i++ {
		s.data[i] &^= other.data[i]
	}
	other.mu.RUnlock() // 先解锁 other

	s.recount()

	// 更新最大最小值
	s.updateMax(int(s.lenData) - 1)
	s.updateMin(0)
	return s
}

// DiffNot 对称差集,将 other 和 set 中同时有的元素删除,
// 存入 set 中，返回 set.
func (s *MuxSet) DiffNot(other *MuxSet) *MuxSet {
	if other == nil || other.Empty() || other == s {
		return s
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.initInLock(other.maxCap)
	}

	other.mu.RLock()
	if s.lenData < other.lenData {
		s.expandInLock(other.maxCap)
	}
	for i, v := range other.data {
		s.data[i] ^= v
	}
	other.mu.RUnlock() // 先解锁 other

	// 重新计算count
	s.recount()
	// 更新最大最小值
	s.updateMax(int(s.lenData) - 1)
	s.updateMin(0)
	return s
}

func (s *MuxSet) recount() {
	count := 0
	for _, v := range s.data {
		count += bits.OnesCount64(v & dataMask)
	}
	s.num.Store(uint32(count))
}

// IsSubset 判断 other 是否是 set 的子集
func (s *MuxSet) IsSubset(other *MuxSet) bool {
	if other == nil || other.Empty() || other == s {
		return true
	}
	if s.isNotInit() || s.Empty() {
		return false
	}
	if other.maxVal > s.maxVal || other.minVal < s.minVal {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()
	if s.lenData < other.lenData {
		// 超出部分如果有元素，则不是
		for i := s.lenData; i < other.lenData; i++ {
			if other.data[i] != 0 {
				return false
			}
		}
	}
	minLen := min(s.lenData, other.lenData)
	for i := 0; i < int(minLen); i++ {
		a := s.data[i]
		b := other.data[i]
		if b != (a & b) {
			return false
		}
	}
	return true
}

// IsSuperset 判断 other 是否是 set 的超集
func (s *MuxSet) IsSuperset(other *MuxSet) bool {
	return !s.IsSubset(other)
}

// Equal 判断两个集合是否相等
func (s *MuxSet) Equal(other *MuxSet) bool {
	if other == nil || other.Empty() || other == s {
		if s.Empty() || other == s {
			return true
		}
		return false
	}
	if s.maxVal != other.maxVal || s.minVal != other.minVal {
		return false
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	other.mu.RLock()
	defer other.mu.RUnlock()
	minLen := min(s.lenData, other.lenData)
	for i := 0; i < int(minLen); i++ {
		a := s.data[i]
		b := other.data[i]
		if a != b {
			return false
		}
	}
	if s.lenData < other.lenData {
		// 超出部分如果有元素，则不是
		for i := s.lenData; i < other.lenData; i++ {
			if other.data[i] != 0 {
				return false
			}
		}
	}
	if s.lenData > other.lenData {
		// 超出部分如果有元素，则不是
		for i := other.lenData; i < s.lenData; i++ {
			if s.data[i] != 0 {
				return false
			}
		}
	}
	return true
}
