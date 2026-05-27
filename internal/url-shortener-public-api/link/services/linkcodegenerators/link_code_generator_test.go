package linkcodegenerators

import "testing"

func TestGenerate(t *testing.T) {

	code := Generate(5)
	expectedLength := 5

	if len(code) != expectedLength {
		t.Errorf("Expected Code Length %d, but got %d", expectedLength, len(code))
	}

}
