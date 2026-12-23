package utils

// Ptr 返回指向 v 的指针，便于在结构体字面量中快速取地址。
//
//	req := Request{Timeout: Ptr(5)}
func Ptr[T any](v T) *T {
	return &v
}

// Deref 返回指针指向的值；p 为 nil 时返回 T 的零值。
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// DerefOr 返回指针指向的值；p 为 nil 时返回 def。
func DerefOr[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

// Coalesce 返回第一个非 nil 的指针；全部为 nil 时返回 nil。
func Coalesce[T any](ptrs ...*T) *T {
	for _, p := range ptrs {
		if p != nil {
			return p
		}
	}
	return nil
}
