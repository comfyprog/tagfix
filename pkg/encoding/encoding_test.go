package encoding

import "testing"

func TestFixEncoding(t *testing.T) {
	input := "Ãåðîè÷åñêàÿ"
	expected := "Героическая"

	result := FixEncoding(input)
	if result != expected {
		t.Errorf("FixEncoding(%q) = %q, want %q", input, result, expected)
	}
}

func TestFixEncodingEmpty(t *testing.T) {
	result := FixEncoding("")
	if result != "" {
		t.Errorf("FixEncoding('') = %q, want ''", result)
	}
}

func TestFixEncodingNoChange(t *testing.T) {
	input := "Hello World"
	result := FixEncoding(input)
	if result != input {
		t.Errorf("FixEncoding(%q) = %q, want %q", input, result, input)
	}
}
