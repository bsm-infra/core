package sql

import (
	"strings"
	"testing"
)

func TestLikeEscapesInjectionAndWildcards(t *testing.T) {
	got := Like("name", " a'b%c_d! ")
	want := "name LIKE '%a''b!%c!_d!!%' ESCAPE '!'"
	if got != want {
		t.Fatalf("Like = %q, want %q", got, want)
	}
	if Like("name", "   ") != "" {
		t.Fatal("blank value should return empty")
	}
	if strings.Contains(Like("name", "x' OR 1=1 --"), "OR 1=1 --'") {
		// 单引号被转义为 ''，注入串不再闭合
		t.Fatalf("single quote not escaped: %q", Like("name", "x' OR 1=1 --"))
	}
}

func TestLikesDeterministic(t *testing.T) {
	in := map[string]string{"b": "2", "a": "1", "c": " "}
	first := Likes(in)
	for i := 0; i < 20; i++ {
		if got := Likes(in); got != first {
			t.Fatalf("Likes output not deterministic: %q vs %q", got, first)
		}
	}
	want := "a LIKE '%1%' ESCAPE '!' AND b LIKE '%2%' ESCAPE '!'"
	if first != want {
		t.Fatalf("Likes = %q, want %q", first, want)
	}
}
