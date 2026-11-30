package sets

import (
	"sync/atomic"
)

func maxmin(x, y int) (max, min int) {
	if x > y {
		return x, y
	}
	return y, x
}

// 并集 a 或 b 有
func Union(a, b *BitSet) *BitSet {
	var s BitSet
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
func Intersect(a, b *BitSet) *BitSet {
	var s BitSet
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
func Difference(a, b *BitSet) *BitSet {
	var s BitSet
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
func SymmetricDifference(a, b *BitSet) *BitSet {
	var s BitSet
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
func IsSubset(a, b *BitSet) bool {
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
func IsSuperset(a, b *BitSet) bool {
	return IsSubset(b, a)
}

// 判断 a 和 b 是否相等
func Equal(a, b *BitSet) bool {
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
