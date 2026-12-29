package update

import "testing"

func TestBuiltInKey(t *testing.T) {
	if _, err := PublicKey(); err != nil {
		t.Fatal(err)
	}
}
