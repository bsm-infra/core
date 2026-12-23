package utils

import (
	"reflect"
	"testing"
)

func TestMapFilterUnique(t *testing.T) {
	in := []int{1, 2, 3, 4, 5}
	double := Map(in, func(v int) int { return v * 2 })
	if !reflect.DeepEqual(double, []int{2, 4, 6, 8, 10}) {
		t.Fatalf("Map: %v", double)
	}
	even := Filter(in, func(v int) bool { return v%2 == 0 })
	if !reflect.DeepEqual(even, []int{2, 4}) {
		t.Fatalf("Filter: %v", even)
	}
	uniq := Unique([]string{"b", "a", "b", "c", "a"})
	if !reflect.DeepEqual(uniq, []string{"b", "a", "c"}) {
		t.Fatalf("Unique: %v", uniq)
	}
}

func TestContainsChunk(t *testing.T) {
	if !Contains([]string{"x", "y"}, "y") || Contains([]int{1, 2}, 3) {
		t.Fatal("Contains mismatch")
	}
	got := Chunk([]int{1, 2, 3, 4, 5}, 2)
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Chunk: %v", got)
	}
	if Chunk([]int{1}, 0) != nil {
		t.Fatal("Chunk size<=0 should be nil")
	}
}

func TestPointerHelpers(t *testing.T) {
	p := Ptr(42)
	if Deref(p) != 42 || Deref[int](nil) != 0 || DerefOr[int](nil, 7) != 7 {
		t.Fatal("pointer helpers mismatch")
	}
	if Coalesce[int](nil, nil, p) != p {
		t.Fatal("Coalesce mismatch")
	}
}

func TestIsPublicPrivateIP(t *testing.T) {
	cases := []struct {
		ip     string
		public bool
	}{
		{"8.8.8.8", true},
		{"10.0.0.1", false},
		{"172.16.0.1", false},
		{"192.168.1.1", false},
		{"100.64.0.1", false}, // CGNAT
		{"127.0.0.1", false},
		{"169.254.1.1", false},
		{"::1", false},
		{"fd00::1", false}, // IPv6 ULA
		{"2606:4700:4700::1111", true},
		{"not-an-ip", false},
	}
	for _, c := range cases {
		if got := IsPublicIP(c.ip); got != c.public {
			t.Errorf("IsPublicIP(%q) = %v, want %v", c.ip, got, c.public)
		}
		if got := IsPrivateIP(c.ip); got == c.public {
			t.Errorf("IsPrivateIP(%q) should be complement of public", c.ip)
		}
	}
}

func TestCryptoRandom(t *testing.T) {
	h, err := CryptoRandomHex(16)
	if err != nil || len(h) != 32 {
		t.Fatalf("CryptoRandomHex: %s %v", h, err)
	}
	h2, _ := CryptoRandomHex(16)
	if h == h2 {
		t.Fatal("two random hex should differ")
	}
}
