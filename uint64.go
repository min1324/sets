package sets

import (
	"math/bits"
	"sync"
	"sync/atomic"
)

const (
	MaxCap     = 1<<32 - 1 // 最大容量
	DefaultCap = 1 << 16
)

const (
	bitShift = 5
	bitMask  = 1<<bitShift - 1
	maxCap   = 1 << 32
)

// decodeVal 解包,返回 idx, mod
// val = idx*32 + mod
//
// idx: data索引, idx = val/32 <=> val>>5
// mod: 模余数, mod = val%32 <=> val&31
func decodeVal(item uint64) (idx uint64, mod uint64) {
	return item >> bitShift, item & bitMask
}

func encodeVal(idx uint64, mod uint64) (item uint64) {
	return (idx << bitShift) | mod
}

// BitSet uint64位图集合,支持并发
type BitSet struct {
	once   sync.Once
	init   uint32 // init 表示已经初始化
	maxCap uint64 // 当前entry的最大容量

	p atomic.Pointer[entry]
}

func NewSet(max uint64) *BitSet {
	var s BitSet
	s.Init(max)
	return &s
}

func (s *BitSet) Init(max uint64) {
	s.once.Do(func() {
		if max < 1 {
			max = DefaultCap
		}
		var e entry
		e.Init(max)
		s.p.Store(&e)
		s.maxCap = max
		s.init = 1
		// atomic.StoreUint32(&s.init, 1)
	})
}

func (s *BitSet) isNotInit() bool {
	return s.init == 0
}

func (s *BitSet) Add(val uint64) bool {
	if s.isNotInit() {
		s.Init(max(val, DefaultCap))
	}
	idx, mod := decodeVal(val)
	for {
		item := s.p.Load()
		if item == nil {
			continue
		}
		if val > atomic.LoadUint64(&s.maxCap) {
			s.growWork(val)
			continue
		}
		if item.TryStore(idx, mod) {
			return true
		}
	}
}

func (s *BitSet) growWork(cap uint64) bool {
	if cap <= s.maxCap {
		return false
	}
	var old *entry
	old = s.p.Load()
	if old == nil {
		// other grow working
		return false
	}
	// cap > s.maxCap
	if cap <= old.maxCap && cap > s.maxCap {
		s.maxCap = cap
		return true
	}
	if !s.p.CompareAndSwap(old, nil) {
		return false
	}

	var new entry
	new.Init(cap)

	// own the item and growworking
	// TODO freezon data and copy
	// TODO: 优化
	// for i := 0; i < len(old.data); i++ {
	// 	for {
	// 		oldItem := atomic.LoadUint64(&old.data[i])
	// 		if atomic.CompareAndSwapUint64(&old.data[i], oldItem, oldItem|flagMask) {
	// 			ver, data := unpackItem(oldItem)
	// 			newItem := packItem(ver+1, data)
	// 			// 旧的冻结，然后用新的替换
	// 			new.data[i] = newItem &^ flagMask
	// 			break
	// 		}
	// 	}
	// }
	old.frozen()
	for i, v := range old.data {
		new.data[i] = v & dataMask
	}
	s.p.Store(&new)
	// grow success
	s.maxCap = new.maxCap
	return true
}

func (s *BitSet) Del(val uint64) (loaded bool) {
	if s.isNotInit() || val > s.maxCap {
		return false
	}
	idx, mod := decodeVal(val)
	for {
		item := s.p.Load()
		if item == nil {
			continue
		}
		loaded, ok := item.tryDel(idx, mod)
		if ok {
			return loaded
		}
	}
}

func (s *BitSet) getItem() *entry {
	item := s.p.Load()
	if item != nil {
		return item
	}
	for item != nil {
		item = s.p.Load()
	}
	return item
}

func (s *BitSet) Has(val uint64) (loaded bool) {
	if s.isNotInit() || val > s.maxCap {
		return false
	}
	idx, mod := decodeVal(val)
	item := s.getItem()
	return item.Load(idx, mod)
}

func (s *BitSet) Min() (val uint64, loaded bool) {
	if s.isNotInit() {
		return 0, false
	}
	item := s.getItem()
	idx, mod, ok := item.minVal()
	return encodeVal(idx, mod), ok
}

func (s *BitSet) Max() (val uint64, loaded bool) {
	if s.isNotInit() {
		return 0, false
	}
	item := s.getItem()
	idx, mod, ok := item.maxVal()
	return encodeVal(idx, mod), ok
}

func (s *BitSet) TakeMin() (min uint64, loaded bool) {
	if s.isNotInit() {
		return 0, false
	}
	for {
		item := s.p.Load()
		if item == nil {
			continue
		}
		idx, mod, loaded := item.minVal()
		if !loaded {
			// not exist
			return 0, false
		}
		if _, ok := item.tryDel(idx, mod); ok {
			min = encodeVal(idx, mod)
			return min, true
		}
	}
}

func (s *BitSet) TakeMax() (max uint64, loaded bool) {
	if s.isNotInit() {
		return 0, false
	}
	for {
		item := s.p.Load()
		if item == nil {
			continue
		}
		idx, mod, loaded := item.maxVal()
		if !loaded {
			// not exist
			return 0, false
		}
		if _, ok := item.tryDel(idx, mod); ok {
			max = encodeVal(idx, mod)
			return max, true
		}
	}
}

func (s *BitSet) Copy() *BitSet {
	if s.isNotInit() {
		var copy BitSet
		return &copy
	}
	item := s.getItem()
	var copy BitSet
	copy.Init(item.maxCap)
	cItem := copy.p.Load()
	for i := 0; i < len(item.data); i++ {
		curItem := atomic.LoadUint64(&item.data[i]) & dataMask
		if curItem == 0 {
			continue
		}
		cItem.data[i] = curItem
	}
	return &copy

}

func (s *BitSet) Clean() {
	if s.isNotInit() {
		return
	}
	item := s.p.Load()
	for !s.p.CompareAndSwap(item, nil) {
		item = s.p.Load()
	}
	if item == nil {
		return
	}
	// own the item and clean
	var newItem entry
	newItem.Init(item.maxCap)
	s.p.Store(&newItem)
	// TODO: frozen clean item
	item.frozen()
}

func (s *BitSet) Union(other *BitSet) *BitSet {
	if other == nil || other == s {
		return s
	}
	if s.isNotInit() {
		s.Init(other.maxCap)
	}
	// keep other.Cap <= s.Cap
	for other.maxCap > s.maxCap {
		s.growWork(other.maxCap)
	}

	// 获取到最新的entry
	othE := other.getItem()

	for i := 0; i < len(othE.data); i++ {
		othItem := atomic.LoadUint64(&othE.data[i]) & dataMask
		if othItem == 0 {
			// oldItem is empty, no need to copy
			continue
		}
		s.opItem(i, othItem, func(dst, src uint64) uint64 { return dst | src })
	}
	return s
}

func (s *BitSet) Intersect(other *BitSet) *BitSet {
	if other == nil {
		s.Clean()
		return s
	}
	if s == other {
		return s
	}
	if s.isNotInit() {
		s.Init(other.maxCap)
		return s
	}
	// 获取 entry
	dstE := s.getItem()
	othE := other.getItem()

	// 比较长度，如果dstE长度大于other，则截断
	minLen := len(dstE.data)
	needClean := false
	if minLen > len(othE.data) {
		minLen = len(othE.data)
		needClean = true
	}
	for i := 0; i < minLen; i++ {
		othItem := atomic.LoadUint64(&othE.data[i]) & dataMask
		s.opItem(i, othItem, func(dst, src uint64) uint64 { return dst & src })
	}
	if needClean {
		for i := minLen; i < len(dstE.data); i++ {
			s.opItem(i, 0, func(dst, src uint64) uint64 { return dst & src })
		}
	}
	return s
}

// 在 s 不在 other 中
func (s *BitSet) Difference(other *BitSet) *BitSet {
	if other == nil || s == other {
		return s
	}
	if s.isNotInit() {
		s.Init(other.maxCap)
		return s
	}

	// 获取 entry
	dstE := s.getItem()
	othE := other.getItem()

	// 获取最短idx
	minLen := min(len(dstE.data), len(othE.data))
	for i := 0; i < minLen; i++ {
		othItem := atomic.LoadUint64(&othE.data[i]) & dataMask
		if othItem == 0 {
			continue
		}
		s.opItem(i, othItem, func(dst, src uint64) uint64 { return dst &^ src })
	}
	return s
}

// 在 s 中不在 other 中, 在 other 不在 s 中
func (s *BitSet) DiffNot(other *BitSet) *BitSet {
	if other == nil || other == s {
		return s
	}
	if s.isNotInit() {
		s.Init(other.maxCap)
	}
	// 判断是否需要扩容
	for other.maxCap > s.maxCap {
		s.growWork(other.maxCap)
	}
	// 获取 entry
	othE := other.getItem()

	for i := 0; i < len(othE.data); i++ {
		othItem := atomic.LoadUint64(&othE.data[i]) & dataMask
		if othItem == 0 {
			// oldItem is empty, no need to copy
			continue
		}
		s.opItem(i, othItem, func(dst, src uint64) uint64 { return dst ^ src })
	}
	return s
}

func (s *BitSet) opItem(i int, othItem uint64, f func(dst, src uint64) uint64) {
	for {
		dstE := s.p.Load()
		if dstE == nil {
			continue
		}
		// keep verion
		dstItem := atomic.LoadUint64(&dstE.data[i])
		if isFrozen(dstItem) {
			// freezon
			continue
		}
		ver, data := unpackItem(f(dstItem, othItem))
		if atomic.CompareAndSwapUint64(&dstE.data[i], dstItem, packItem(ver+1, data)) {
			break
		}
	}
}

// ===================================== entry ===================================

const (
	sysBit  = 64
	flagBit = 1
	verBit  = sysBit - dataBit - flagBit
	dataBit = 32

	flagMask = 1 << 63 // 直接mask不用移位
	dataMask = 1<<dataBit - 1
	verShift = dataBit
	verMark  = (1<<verBit - 1) //0x7fffffff
)

func unpackItem(item uint64) (ver, data uint64) {
	return (item >> verShift) & verMark, item & dataMask
}

func packItem(ver, data uint64) (item uint64) {
	return ((ver & verMark) << verShift) | (data & dataMask)
}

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

// entry 数字集合
// item 有64位，最高1位为标志位，表示是否已经冻结不能再修改
// 63-33位为版本位，低32位为数据位
type entry struct {
	once sync.Once

	done    atomic.Uint32 // done = 1表示已经完成初始化
	itemLen uint64        // len(item)
	maxCap  uint64        // 数组最大容量，为2^n。超过这个容量需要扩容

	// 最高1位位标记位，高31位是版本位，低32位数据位
	// val = idx*32 + mod,储存在 data[idx]=1<<mod
	// 所以数组 data 长度dlen=(max+32)/32
	data []uint64
}

func (e *entry) isInit() bool {
	return e.done.Load() == 1
}

func (e *entry) Init(cap uint64) {
	e.lazyInit(cap)
}

// may concurrent with clean
func (e *entry) lazyInit(cap uint64) {
	e.once.Do(func() {
		if cap < 1 {
			cap = DefaultCap
		}
		if cap > MaxCap {
			cap = MaxCap
		}
		e.maxCap = kfifo(cap) + 1 // <==> 2^n>=cap
		itemLen := (e.maxCap >> bitShift) + 1
		e.data = make([]uint64, itemLen)
		e.itemLen = itemLen
		e.done.Store(1)
	})
}

func (e *entry) Load(idx, mod uint64) bool {
	if e.overFlow(idx) {
		return false
	}
	item := atomic.LoadUint64(&e.data[idx])
	return item&(1<<mod) != 0
}

func (e *entry) overFlow(idx uint64) bool {
	return idx >= e.itemLen
}

// 返回是否操作成功
func (e *entry) TryStore(idx, mod uint64) (ok bool) {
	if !e.isInit() {
		e.Init(max(DefaultCap, encodeVal(idx, mod)))
	}
	item := atomic.LoadUint64(&e.data[idx])
	if isFrozen(item) {
		return false
	}
	ver, data := unpackItem(item)
	if data&(1<<mod) != 0 {
		// already exist
		return true
	}
	newItem := packItem(ver+1, data|(1<<mod))
	return atomic.CompareAndSwapUint64(&e.data[idx], item, newItem)
}

func isFrozen(item uint64) bool {
	return item&flagMask == 1
}

// 返回是否加载成功和是否操作成功
func (e *entry) tryDel(idx, mod uint64) (loaded, ok bool) {
	if e.overFlow(idx) {
		// over idx mean not exist
		return false, true
	}
	item := atomic.LoadUint64(&e.data[idx])
	if isFrozen(item) {
		// grow working return to wait
		return false, false
	}
	ver, data := unpackItem(item)
	if data&(1<<mod) == 0 {
		// not exist
		return false, true
	}
	// exist and delete
	newItem := packItem(ver+1, data&^(1<<mod))
	return true, atomic.CompareAndSwapUint64(&e.data[idx], item, newItem)
}

func (e *entry) minVal() (idx, mod uint64, loaded bool) {
	for i := uint64(0); i < e.itemLen; i++ {
		item := atomic.LoadUint64(&e.data[i]) & dataMask
		if item == 0 {
			continue
		}
		// lowbit: 最低位1
		mod := uint64(bits.TrailingZeros64(item))
		return i, mod, true
	}
	return 0, 0, false
}

func (e *entry) maxVal() (idx, mod uint64, loaded bool) {
	for i := int(e.itemLen) - 1; i >= 0; i-- {
		item := atomic.LoadUint64(&e.data[i]) & dataMask
		if item == 0 {
			continue
		}
		mod := uint64(63 - bits.LeadingZeros64(item))
		return uint64(i), mod, true
	}
	return 0, 0, false
}

func (e *entry) frozen() {
	for i := 0; i < len(e.data); i++ {
		for {
			item := atomic.LoadUint64(&e.data[i])
			if isFrozen(item) {
				// 已经冻结，不需要操作
				break
			}
			if atomic.CompareAndSwapUint64(&e.data[i], item, item|flagMask) {
				break
			}
		}
	}
}

func Union(a, b *BitSet) *BitSet {
	cap := max(a.maxCap, b.maxCap)
	var s BitSet
	s.Init(cap)
	ae := a.p.Load()
	for ae == nil {
		ae = a.p.Load()
	}
	be := b.p.Load()
	for be == nil {
		be = b.p.Load()
	}
	union(s.p.Load(), ae, be)
	return &s
}

// 并集 a 或 b 有
func union(s, a, b *entry) *entry {
	la, lb := len(a.data), len(b.data)
	minLen := min(la, lb)

	for i := 0; i < minLen; i++ {
		aItem := atomic.LoadUint64(&a.data[i]) & dataMask
		bItem := atomic.LoadUint64(&b.data[i]) & dataMask
		atomic.StoreUint64(&s.data[i], packItem(0, aItem|bItem))
	}
	if la > minLen {
		for i := minLen; i < la; i++ {
			item := atomic.LoadUint64(&a.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(0, item))
		}
	}
	if lb > minLen {
		for i := minLen; i < lb; i++ {
			item := atomic.LoadUint64(&a.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(0, item))
		}
	}
	return s
}

func Intersect(a, b *BitSet) *BitSet {
	minCap := min(a.maxCap, b.maxCap)
	var s BitSet
	s.Init(minCap)
	ae := a.p.Load()
	for ae == nil {
		ae = a.p.Load()
	}
	be := b.p.Load()
	for be == nil {
		be = b.p.Load()
	}
	intersect(s.p.Load(), ae, be)
	return &s
}

// 交集 a 和 b 都有
func intersect(s, a, b *entry) *entry {
	la, lb := len(a.data), len(b.data)
	minLen := min(la, lb)
	for i := 0; i < minLen; i++ {
		aItem := atomic.LoadUint64(&a.data[i]) & dataMask
		bItem := atomic.LoadUint64(&b.data[i]) & dataMask
		atomic.StoreUint64(&s.data[i], packItem(0, aItem&bItem))
	}
	if la > minLen {
		for i := minLen; i < la; i++ {
			item := atomic.LoadUint64(&a.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(0, item))
		}
	}
	return s
}

// 差集 在 a 中不在 b 中
func Difference(a, b *BitSet) *BitSet {
	var s BitSet
	s.Init(a.maxCap)
	ae := a.p.Load()
	for ae == nil {
		ae = a.p.Load()
	}
	be := b.p.Load()
	for be == nil {
		be = b.p.Load()
	}
	difference(s.p.Load(), ae, be)
	return &s
}

func difference(s, a, b *entry) *entry {
	la, lb := len(a.data), len(b.data)
	minLen := min(la, lb)
	for i := 0; i < minLen; i++ {
		aItem := atomic.LoadUint64(&a.data[i]) & dataMask
		bItem := atomic.LoadUint64(&b.data[i]) & dataMask
		atomic.StoreUint64(&s.data[i], packItem(0, aItem&^bItem))
	}
	return s
}

// 对称差集 a 或 b 有，但不同时都有
func DiffNot(a, b *BitSet) *BitSet {
	cap := max(a.maxCap, b.maxCap)
	var s BitSet
	s.Init(cap)
	ae := a.p.Load()
	for ae == nil {
		ae = a.p.Load()
	}
	be := b.p.Load()
	for be == nil {
		be = b.p.Load()
	}
	diffNot(s.p.Load(), ae, be)
	return &s
}

func diffNot(s, a, b *entry) *entry {
	la, lb := len(a.data), len(b.data)
	minLen := min(la, lb)
	for i := 0; i < minLen; i++ {
		aItem := atomic.LoadUint64(&a.data[i]) & dataMask
		bItem := atomic.LoadUint64(&b.data[i]) & dataMask
		atomic.StoreUint64(&s.data[i], packItem(0, aItem^bItem))
	}
	if la > minLen {
		for i := minLen; i < la; i++ {
			item := atomic.LoadUint64(&a.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(0, item))
		}
	}
	if lb > minLen {
		for i := minLen; i < lb; i++ {
			item := atomic.LoadUint64(&a.data[i]) & dataMask
			atomic.StoreUint64(&s.data[i], packItem(0, item))
		}
	}
	return s
}

// 判断 a 是否是 b 的子集
func IsSubset(a, b *BitSet) bool {
	ae := a.p.Load()
	for ae == nil {
		ae = a.p.Load()
	}
	be := b.p.Load()
	for be == nil {
		be = b.p.Load()
	}
	return isSubset(ae, be)
}

func isSubset(a, b *entry) bool {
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

func Equal(a, b *BitSet) bool {
	ae := a.p.Load()
	for ae == nil {
		ae = a.p.Load()
	}
	be := b.p.Load()
	for be == nil {
		be = b.p.Load()
	}
	return equal(ae, be)
}

// 判断 a 和 b 是否相等
func equal(a, b *entry) bool {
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
