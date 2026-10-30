package sets

type SetT[T comparable] map[T]struct{}

func (s SetT[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s SetT[T]) Delete(v T) {
	delete(s, v)
}

func (s SetT[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

func (s SetT[T]) Len() int {
	return len(s)
}

func (s SetT[T]) Values() []T {
	values := make([]T, 0, len(s))
	for v := range s {
		values = append(values, v)
	}
	return values
}

func NewSetT[T comparable](values ...T) SetT[T] {
	s := SetT[T]{}
	for _, v := range values {
		s.Add(v)
	}
	return s
}
