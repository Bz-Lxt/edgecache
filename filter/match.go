package filter

// Set 是去重的键集合，用于批量预热与失效的去重。
type Set struct {
	m map[string]struct{}
}

// NewSet 构造一个空集合。
func NewSet() *Set { return &Set{m: map[string]struct{}{}} }

// Add 插入键。
func (s *Set) Add(k string) { s.m[k] = struct{}{} }

// Has 判断是否包含。
func (s *Set) Has(k string) bool {
	_, ok := s.m[k]
	return ok
}

// Slice 返回去重后的键切片。
func (s *Set) Slice() []string {
	out := make([]string, 0, len(s.m))
	for k := range s.m {
		out = append(out, k)
	}
	return out
}

// Len 返回元素数。
func (s *Set) Len() int { return len(s.m) }

// FromSlice 把切片去重成集合。
func FromSlice(keys []string) *Set {
	s := NewSet()
	for _, k := range keys {
		s.Add(k)
	}
	return s
}
