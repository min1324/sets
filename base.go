package sets

import (
	"math/bits"
	"sync"
	"unsafe"

	"golang.org/x/exp/constraints"
)

const (
	scopeCap = 1 << 6
)

// Scope 是一个给定范围内的整数集合，它使用MuxSet来存储数据。
//
// 集合取值范围是初始化时的[min,max]，如果max==min，则max=DefaultCap+min。
// 如果未初始化，则Add方法会自动初始化，范围为：[0,max(1 << bits.Len64(val),DefaultCap)]
type Scope[T constraints.Integer] struct {
	_     *[0]T
	once  sync.Once // 用于初始化
	left  T         // min最小值
	right T         // max最大值
	base  T         // base为小于等于min的最小64倍数
	set   MuxSet    // 存储数据
}

func caculateBase[T constraints.Integer](val T) T {
	// 向下取整到最近的64倍数。
	return val &^ 63
}

// val - base，结果存入set中
func (s *Scope[T]) subBase(val T) (sv uint64) {
	return uint64(val - s.base)
}

// sv + base, sv是set中的值
func (s *Scope[T]) addBase(v uint64) (val T) {
	return (T)(v) + s.base
}

// NewScope 创建一个给定范围内的整数集合。
// 范围为：[min,max]
func NewScope[T constraints.Integer](min, max T) *Scope[T] {
	var s Scope[T]
	s.InitRange(min, max)
	return &s
}

// InitRange 初始化一个给定范围内的整数集合。
// 范围为：[min,max]
func (s *Scope[T]) InitRange(min, max T) {
	s.once.Do(func() {
		if min >= max {
			max, min = min, max
		}
		if max == min {
			max = scopeCap + min
		}
		s.left = min
		s.right = max
		s.base = (caculateBase(min))
		s.set.Init(uint64(max - s.base))
	})
}

// Init 初始化一个给定范围内的整数集合。
// 范围为：[0,cap]
func (s *Scope[T]) Init(cap T) {
	s.InitRange(0, cap)
}

// Add 向集合中添加一个值。如果值是否在范围内。
// 如果未初始化，自动初始化，范围为：[0,max(1 << bits.Len64(val),DefaultCap)]
func (s *Scope[T]) Add(val T) bool {
	if s.right == 0 {
		s.Init((T)(max(val, scopeCap)))
	}
	return s.set.Add(s.subBase(val))
}

// BatchAdd 向集合中添加多个值。
// 如果未初始化，自动初始化，范围为：[0,max(1 << bits.Len64(val),DefaultCap)]
// 返回成功添加的值数量，如果已经在集合内也算添加成功。
func (s *Scope[T]) BatchAdd(vals ...T) int {
	if len(vals) == 0 {
		return 0
	}
	var args = make([]uint64, 0, len(vals))
	if s.right == 0 {
		var maxVal uint64
		for i := range vals {
			v := s.subBase(vals[i])
			args = append(args, v)
			if v > maxVal {
				maxVal = v
			}
		}
		s.Init((T)(maxVal))
	} else {
		actual := 0
		for i := range vals {
			if vals[i] > s.right {
				continue
			}
			v := s.subBase(vals[i])
			args = append(args, v)
			actual++
		}
		args = args[:actual]
	}
	return s.set.BatchAdd(args...)
}

// BatchRemove 从集合中移除多个值。
// 返回成功移除的值数量，如果不在集合内也算移除成功。
func (s *Scope[T]) BatchRemove(vals ...T) int {
	if len(vals) == 0 || s.Empty() {
		return 0
	}
	actual := 0
	var args = make([]uint64, 0, len(vals))
	min, max := s.left, s.right
	for i := range vals {
		if vals[i] < min || vals[i] > max {
			continue
		}
		v := s.subBase(vals[i])
		args = append(args, v)
		actual++
	}
	if actual == 0 {
		return 0
	}
	args = args[:actual]
	return s.set.BatchRemove(args...)
}

// Contains 判断集合中是否包含给定的值。
// 只要有一个不是在范围内，则返回false
func (s *Scope[T]) Contains(vals ...T) bool {
	if len(vals) == 0 {
		return true
	}
	if s.Empty() {
		return false
	}
	var args = make([]uint64, 0, len(vals))
	for i := range vals {
		if vals[i] > s.right || vals[i] < s.left {
			return false
		}
		v := s.subBase(vals[i])
		args = append(args, v)
	}
	return s.set.Contains(args...)
}

func (s *Scope[T]) Has(val T) bool {
	return s.set.Has(s.subBase(val))
}

// Remove 从集合中移除给定的值。
func (s *Scope[T]) Remove(val T) bool {
	return s.set.Remove(s.subBase(val))
}

// Min 返回集合的最小值。
// 如果集合为空，则返回false。val是s.base，是小于初始化时的min值。
func (s *Scope[T]) Min() (val T, loaded bool) {
	min, loaded := s.set.Min()
	return s.addBase(min), loaded
}

// Max 返回集合的最大值。
// 如果集合为空，则返回false。val是s.base，是大于初始化时的max值。
func (s *Scope[T]) Max() (val T, loaded bool) {
	max, loaded := s.set.Max()
	return s.addBase(max), loaded
}

// TakeMin 返回集合的最小值，并从集合中移除它。
// 如果集合为空，则返回false。val是s.base，是小于初始化时的min值。
func (s *Scope[T]) TakeMin() (val T, loaded bool) {
	min, loaded := s.set.TakeMin()
	return s.addBase(min), loaded
}

// TakeMax 返回集合的最大值，并从集合中移除它。
// 如果集合为空，则返回false。val是s.base，是大于初始化时的max值。
func (s *Scope[T]) TakeMax() (val T, loaded bool) {
	max, loaded := s.set.TakeMax()
	return s.addBase(max), loaded
}

// Range 返回集合的范围[min,max]。
func (s *Scope[T]) RangeLeft() (min T) {
	return T(s.left)
}

// Range 返回集合的范围[min,max]。
func (s *Scope[T]) RangeRight() (max T) {
	return T(s.right)
}

// Range 返回集合[left, right]。
func (s *Scope[T]) Range(left, right T) []T {
	if left > right || left > s.right || right < s.left {
		// 超出范围
		return nil
	}
	if left < s.left {
		left = s.left
	}
	if right > s.right {
		right = s.right
	}
	// val是经过subBase才存入set中,这里需要减去base才能得到正确的idx值
	leftIdx, _ := decodeIdxMod(s.subBase(left))
	rightIdx, _ := decodeIdxMod(s.subBase(right))
	s.set.mu.Lock()
	defer s.set.mu.Unlock()
	var result = make([]T, 0, right-left+1)

	for i := leftIdx; i <= rightIdx; i++ {
		item := s.set.data[i]
		for item != 0 {
			lowBit := item & (^(item - 1))
			mod := uint64(bits.TrailingZeros64(lowBit))
			// 需要addBase，才能得到正确的值
			num := s.addBase(encodeIdxMod(i, mod))
			item &= (item - 1)
			if num < left {
				continue
			}
			if num > right {
				break
			}
			result = append(result, num)
		}
	}
	return result
}

// Len 获取集合元素个数
func (s *Scope[T]) Len() int {
	return s.set.Len()
}

// Cap 获取集合容量大小,max-min
func (s *Scope[T]) Cap() int {
	return int(s.right - s.left)
}

// Empty 判断是否为空
func (s *Scope[T]) Empty() bool {
	return s.set.Empty()
}

// Clone 返回集合的副本
func (s *Scope[T]) Clone() *Scope[T] {
	var c Scope[T]
	c.InitRange(s.left, s.right)
	c.set.Union(&s.set)
	return &c
}

// Slice 返回集合的切片
func (s *Scope[T]) Slice() []T {
	arr := s.set.Slice()
	var result = make([]T, len(arr))
	for i := range arr {
		result[i] = s.addBase(arr[i])
	}
	return result
}

// Clear 清空集合
func (s *Scope[T]) Clear() {
	s.set.Clear()
}

// Equal 判断两个集合是否相等
func (s *Scope[T]) Equal(dst *Scope[T]) bool {
	if dst == nil || dst.Empty() || dst == s {
		// ohter 为空集,或者 s 和 dst 是同一个集合
		if s.Empty() || dst == s {
			// s也为空集，或者 s 和 dst 是同一个集合,则相等
			return true
		}
		// s不为空集，则不相等
		return false
	}
	// other不为空集，s为空集，则不相等
	if s.Empty() {
		return false
	}
	if s.Len() != dst.Len() {
		return false
	}
	// s和other不为空集，快速判断，如果最大值和最小值不相等，则不相等
	if s.addBase(s.set.getMax()) != dst.addBase(dst.set.getMax()) ||
		s.addBase(s.set.getMin()) != dst.addBase(dst.set.getMin()) {
		return false
	}
	if s.base == dst.base {
		// 如果基数相同，则直接判断
		return s.set.Equal(&dst.set)
	}

	// 如果基数不同，只需逐个比较
	var a, b = s, dst
	if a.base > b.base {
		a, b = b, a
	}
	unlock := lockBothScope(a, b)
	defer unlock()
	if s.Len() != dst.Len() {
		return false
	}
	// s和other不为空集，快速判断，如果最大值和最小值不相等，则不相等
	if s.addBase(s.set.getMax()) != dst.addBase(dst.set.getMax()) ||
		s.addBase(s.set.getMin()) != dst.addBase(dst.set.getMin()) {
		return false
	}
	// a 和 b 最大值，最小值都相同。
	shift := uint64((b.base - a.base) >> muxShift)
	idxmin, _ := decodeIdxMod(a.set.getMin())
	idxmax, _ := decodeIdxMod(a.set.getMax())
	for i := idxmin; i <= idxmax; i++ {
		if a.set.data[i] != b.set.data[i-shift] {
			return false
		}
	}
	return true

}

// IsSubset 判断 src 是 dst 的子集
func (s *Scope[T]) IsSubset(dst *Scope[T]) bool {
	return dst.IsSuperset(s)
}

// IsSuperset 判断 src 是 dst 的超集
func (s *Scope[T]) IsSuperset(dst *Scope[T]) bool {
	if dst == nil || dst.Empty() || dst == s {
		// 空集是任何集合的子集，自身也是自身的子集
		return true
	}
	if s.Empty() {
		// s集为空，other不为空，则s不是other的超集
		//
		// 前面已经判断过，可以不用再判断了
		// if dst.Empty() {
		// 	return true
		// }
		return false
	}
	// s 最大值小于 dst,或者 s 最小值大于 dst,则 s 不是 dst 的超集
	if s.addBase(s.set.getMax()) < dst.addBase(dst.set.getMax()) ||
		s.addBase(s.set.getMin()) > dst.addBase(dst.set.getMin()) {
		return false
	}
	// s 的数量小于 dst 的数量，则 s 不是 dst 的超集
	if s.Len() < dst.Len() {
		return false
	}
	if s.base == dst.base {
		return s.set.IsSuperset(&dst.set)
	}
	// 如果基数不同，则转成相同基数
	var m = make(map[T]struct{})
	s.set.Range(func(u uint64) bool {
		m[s.addBase(u)] = struct{}{}
		return true
	})
	var allExists bool = true
	dst.set.Range(func(u uint64) bool {
		if _, ok := m[dst.addBase(u)]; !ok {
			allExists = false
			return false
		}
		return true
	})
	return allExists
}

// 如果修改了基数，并发访问会出错，所以只能进行同基数操作

// Union 并集,s集并dst集返回s集
func (s *Scope[T]) Union(dst *Scope[T]) *Scope[T] {
	if dst == nil || dst.Empty() || dst == s {
		// s集并空集，或者并自身，则直接返回
		return s
	}
	// 同基数集合并
	if s.base != dst.base {
		panic("Scope[T] Union: base is not equal")
	}
	s.set.Union(&dst.set)
	s.right = max(s.right, dst.right)
	s.left = min(s.left, dst.left)
	return s
}

// Intersection 交集,s集与dst集求交集返回s集
func (s *Scope[T]) Intersection(dst *Scope[T]) *Scope[T] {
	if dst == nil || dst.Empty() {
		// s集与空集求交集，则直接清空s集
		s.Clear()
		return s
	}
	if dst == s || s.Empty() {
		// s集与自身求交集，或者s集是空集，则直接返回
		return s
	}
	// 快速判断a和b是否有交集,如果没有，则直接返回空集
	if s.addBase(s.set.getMax()) < dst.addBase(dst.set.getMin()) ||
		s.addBase(s.set.getMin()) > dst.addBase(dst.set.getMax()) {
		var c Scope[T]
		c.InitRange(s.left, s.right)
		return &c
	}
	if s.base != dst.base {
		panic("Scope[T] Intersection: base is not equal")
	}
	s.set.Intersection(&dst.set)
	return s
}

// Difference 差集,s集减去dst集返回s集
func (s *Scope[T]) Difference(dst *Scope[T]) *Scope[T] {
	if dst == nil || dst.Empty() || s.Empty() {
		// s集与空集求差集，或者s集是空集，直接返回
		return s
	}
	if dst == s {
		// s集与自身求差集，则直接清空s集
		s.Clear()
		return s
	}
	// 快速判断a和b是否有交集
	if s.addBase(s.set.getMax()) < dst.addBase(dst.set.getMin()) ||
		s.addBase(s.set.getMin()) > dst.addBase(dst.set.getMax()) {
		return s
	}
	// 同基数集直接求差集
	if s.base != dst.base {
		panic("Scope[T] Difference: base is not equal")
	}
	s.set.Difference(&dst.set)
	return s
}

// Complement 补集,s集与dst集求补集返回s集
func (s *Scope[T]) Complement(dst *Scope[T]) *Scope[T] {
	if dst == nil || dst.Empty() {
		// s集与空集求补集，则直接返回
		return s
	}
	if dst == s {
		// s集与自身求补集，则直接清空s集
		s.Clear()
		return s
	}
	if s.base != dst.base {
		panic("Scope[T] Complement: base is not equal")
	}
	s.set.Complement(&dst.set)
	s.right = max(s.right, dst.right)
	s.left = min(s.left, dst.left)
	return s
}

// UnionScope 并集, a 并 b ，返回新集合 c 集
// 返回值 c 集的取值范围为[min(a.min,b.min),max(a.max,b.max)]
func UnionScope[T constraints.Integer](a, b *Scope[T]) *Scope[T] {
	if b == nil || b.Empty() || b == a {
		// a集并空集，或者并自身，则直接返回
		if a == nil || a.Empty() {
			// a==b==nil，则返回空集
			var c Scope[T]
			if a != nil {
				c.InitRange(a.left, a.right)
			}
			return &c
		}
		return a.Clone()
	}
	if a == nil || a.Empty() {
		// a集为空，则直接返回b集
		return b.Clone()
	}
	if a.base == b.base {
		return a.Clone().Union(b)
	}

	// 按指针地址顺序加锁，小的先加锁防止死锁
	unlock := lockBothScope(a, b)
	defer unlock()

	// 基数不同，以最小的为基数
	amin, amax := a.left, a.right
	bmin, bmax := b.left, b.right
	var c Scope[T]
	c.InitRange(min(amin, bmin), max(amax, bmax))

	// set中val是通过位运算 val>>6 得到索引的，
	// 所以需要计算a和b的偏移量
	// 由于base是64的倍数，所以直接右移6位即可
	ashift := int((a.base - c.base) >> muxShift)
	bshift := int((b.base - c.base) >> muxShift)
	for i := range a.set.data {
		c.set.data[i+ashift] = a.set.data[i]
	}
	for i := range b.set.data {
		c.set.data[i+bshift] |= b.set.data[i]
	}

	c.set.recount()
	c.set.updateMinMax()
	return &c
}

// IntersectionScope 交集, a 交 b ，返回新集合 c 集
// 返回值 c 集的取值范围为 a 的取值范围
func IntersectionScope[T constraints.Integer](a, b *Scope[T]) *Scope[T] {
	if b == nil || b.Empty() {
		// a集与空集求交集，则直接返回空集
		var c Scope[T]
		if a != nil {
			c.InitRange(a.left, a.right)
		}
		return &c
	}
	if b == a || a.Empty() {
		// a集与自身求交集返回自身a，或者a集是空集直接返回a空集
		// TODO: 返回C集的取值范围是否需要修改成[min(a.min,b.min),max(a.max,b.max)]
		return a.Clone()
	}
	if a.base == b.base {
		return a.Clone().Intersection(b)
	}

	// 快速判断a和b是否有交集
	if a.addBase(a.set.getMax()) < b.addBase(b.set.getMin()) ||
		a.addBase(a.set.getMin()) > b.addBase(b.set.getMax()) {
		var c Scope[T]
		c.InitRange(a.left, a.right)
		return &c
	}

	// 基数不同，以a为基数
	unlock := lockBothScope(a, b)
	defer unlock()
	var c Scope[T]
	c.InitRange(a.left, a.right)
	// 不能copy,交集是a和b都有才能有，所以只需a&b即可
	// 如果复制了，需要清理掉交集以外的部分
	if c.base > b.base {
		shift := (c.base - b.base) >> muxShift
		for i := shift; i < (T)(b.set.lenData); i++ {
			c.set.data[i-shift] = a.set.data[i-shift] & b.set.data[i]
		}
	} else {
		shift := (b.base - c.base) >> muxShift
		for i := shift; i < (T)(c.set.lenData); i++ {
			c.set.data[i] = a.set.data[i] & b.set.data[i-shift]
		}
	}

	c.set.recount()
	c.set.updateMinMax()
	return &c
}

// DifferenceScope 差集, a - b ，返回新集合 c 集
// 返回值 c 集的取值范围为 a 的取值范围
func DifferenceScope[T constraints.Integer](a, b *Scope[T]) *Scope[T] {
	if b == nil || b.Empty() || a.Empty() {
		// b集与空集求差集，或者b集是空集，直接返回a集
		if a == nil || a.Empty() {
			// a==b==nil，则返回空集
			var c Scope[T]
			if a != nil {
				c.InitRange(a.left, a.right)
			}
			return &c
		}
		return a.Clone()
	}
	if b == a {
		// a集与自身求差集，则直接清空a集
		var c Scope[T]
		c.InitRange(a.left, a.right)
		return &c
	}
	// 同基数集直接求差集
	if a.base == b.base {
		return a.Clone().Difference(b)
	}
	// 快速判断，如果没有交集,直接返回a集
	if a.addBase(a.set.getMax()) < b.addBase(b.set.getMin()) ||
		a.addBase(a.set.getMin()) > b.addBase(b.set.getMax()) {
		return a.Clone()
	}

	// 基数不同，以a为基数
	unlock := lockBothScope(a, b)
	defer unlock()

	var c Scope[T]
	c.InitRange(a.left, a.right)
	copy(c.set.data, a.set.data)

	if c.base > b.base {
		shift := (c.base - b.base) >> muxShift
		for i := shift; i < (T)(b.set.lenData); i++ {
			c.set.data[i-shift] &^= b.set.data[i]
		}
	} else {

		shift := (b.base - c.base) >> muxShift
		for i := shift; i < (T)(c.set.lenData); i++ {
			c.set.data[i] &^= b.set.data[i-shift]
		}
	}

	c.set.recount()
	c.set.updateMinMax()
	return &c
}

// ComplementScope 对称差集, a ^ b ，返回新集合 c 集
// 返回值 c 集的取值范围为[min(a,b.min),max(a,b.max)]的取值范围
func ComplementScope[T constraints.Integer](a, b *Scope[T]) *Scope[T] {
	if b == nil || b.Empty() {
		// a集与空集求补集，则直接返回
		if a == nil || a.Empty() {
			// a==b==nil，则返回空集
			var c Scope[T]
			if a != nil {
				c.InitRange(a.left, a.right)
			}
			return &c
		}
		return a.Clone()
	}
	if b == a {
		// a集与自身求补集，则直接返回空集
		var c Scope[T]
		c.InitRange(a.left, a.right)
		return &c
	}
	if a.base == b.base {
		return a.Clone().Complement(b)
	}
	// lock
	unlock := lockBothScope(a, b)
	defer unlock()

	// 基数不同，以最小的为基数
	amin, amax := a.left, a.right
	bmin, bmax := b.left, b.right
	var c Scope[T]
	c.InitRange(min(amin, bmin), max(amax, bmax))

	// set中val是通过位运算 val>>6 得到索引的，
	// 所以需要计算a和b的偏移量
	// 由于base是64的倍数，所以直接右移6位即可
	ashift := int((a.base - c.base) >> muxShift)
	bshift := int((b.base - c.base) >> muxShift)
	for i := range a.set.data {
		c.set.data[i+ashift] = a.set.data[i]
	}
	for i := range b.set.data {
		c.set.data[i+bshift] ^= b.set.data[i]
	}

	c.set.recount()
	c.set.updateMinMax()
	return &c
}

func lockBothScope[T constraints.Integer](a, b *Scope[T]) (unlock func()) {
	ptra := uintptr(unsafe.Pointer(&a.set.mu))
	ptrb := uintptr(unsafe.Pointer(&b.set.mu))
	if ptra < ptrb {
		a.set.mu.Lock()
		b.set.mu.Lock()
		return func() {
			b.set.mu.Unlock()
			a.set.mu.Unlock()
		}
	}
	b.set.mu.Lock()
	a.set.mu.Lock()
	return func() {
		a.set.mu.Unlock()
		b.set.mu.Unlock()
	}
}
