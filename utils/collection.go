// Package utils 提供通用工具函数。
//
// 本文件提供基于 Go 泛型（Go 1.21+）的集合工具，类型安全且零反射开销。
package utils

import "slices"

// Map 将切片 S 的每个元素转换为 T，保持顺序。
func Map[S any, T any](in []S, fn func(S) T) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

// Filter 返回使 fn(elem) 为 true 的元素组成的新切片，保持顺序。
func Filter[T any](in []T, fn func(T) bool) []T {
	out := make([]T, 0, len(in))
	for _, v := range in {
		if fn(v) {
			out = append(out, v)
		}
	}
	return out
}

// Contains 判断元素是否存在于切片中（基于 == 比较）。
func Contains[T comparable](in []T, target T) bool {
	return slices.Contains(in, target)
}

// Unique 返回去重后的新切片，保持首次出现顺序（要求 T 可比较）。
func Unique[T comparable](in []T) []T {
	seen := make(map[T]struct{}, len(in))
	out := make([]T, 0, len(in))
	for _, v := range in {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// Chunk 将切片按 size 分块。size <= 0 时返回 nil；最后一块可能小于 size。
func Chunk[T any](in []T, size int) [][]T {
	if size <= 0 {
		return nil
	}
	out := make([][]T, 0, (len(in)+size-1)/size)
	for start := 0; start < len(in); start += size {
		end := start + size
		if end > len(in) {
			end = len(in)
		}
		out = append(out, in[start:end])
	}
	return out
}

// Keys 返回 map 的所有键，顺序不确定。
func Keys[K comparable, V any](m map[K]V) []K {
	out := make([]K, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Values 返回 map 的所有值，顺序不确定。
func Values[K comparable, V any](m map[K]V) []V {
	out := make([]V, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

// First 返回满足 fn 的第一个元素；未找到时返回零值与 false。
func First[T any](in []T, fn func(T) bool) (T, bool) {
	var zero T
	for _, v := range in {
		if fn(v) {
			return v, true
		}
	}
	return zero, false
}

// Any 判断是否存在至少一个元素满足 fn。
func Any[T any](in []T, fn func(T) bool) bool {
	_, ok := First(in, fn)
	return ok
}

// Reduce 将切片归约为单个值。
func Reduce[T any, R any](in []T, init R, fn func(R, T) R) R {
	acc := init
	for _, v := range in {
		acc = fn(acc, v)
	}
	return acc
}
