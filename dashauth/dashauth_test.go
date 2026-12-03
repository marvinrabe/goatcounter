package dashauth

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestParseBasicUsers(t *testing.T) {
	users, err := ParseBasicUsers("alice:one, bob:two:with-colon")
	if err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword(users["alice"], []byte("one")) != nil ||
		bcrypt.CompareHashAndPassword(users["bob"], []byte("two:with-colon")) != nil {
		t.Fatalf("passwords were not hashed correctly: %#v", users)
	}
	for _, value := range []string{"", "missing-password:", ":missing-username", "same:one,same:two"} {
		if _, err := ParseBasicUsers(value); err == nil {
			t.Errorf("ParseBasicUsers(%q) unexpectedly succeeded", value)
		}
	}
}

func TestParseMode(t *testing.T) {
	for value, want := range map[string]Mode{"public": Public, " Basic ": Basic, "OIDC": OIDC} {
		if have, err := ParseMode(value); err != nil || have != want {
			t.Errorf("ParseMode(%q) = %q, %v", value, have, err)
		}
	}
	if _, err := ParseMode("none"); err == nil {
		t.Error("accepted an unknown mode")
	}
}
