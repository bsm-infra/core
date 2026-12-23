package service

import (
	"reflect"
	"testing"

	"github.com/bsm-infra/core/vars"
)

func TestClearServiceKeepsOtherServices(t *testing.T) {
	old := vars.ServiceKey
	vars.ServiceKey = "user"
	defer func() { vars.ServiceKey = old }()

	in := []string{"user", "user/login", "user:profile", "users/list", "passport/login", "", "  "}
	got := clearService(in)
	want := []string{"users/list", "passport/login"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("clearService = %v, want %v", got, want)
	}
}

func TestCleanAnonymous(t *testing.T) {
	got := cleanAnonymous([]string{"a", " b ", "a", "", "c"})
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cleanAnonymous = %v, want %v", got, want)
	}
}

func TestParseArgsUnknownDoesNotExit(t *testing.T) {
	if parseArgs("--unknown-flag") {
		t.Fatal("unknown arg should return false")
	}
}
