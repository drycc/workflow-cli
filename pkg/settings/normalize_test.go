package settings

import "testing"

func TestNormalizeControllerURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
		upgraded bool
	}{
		{name: "scheme-less host", input: "drycc.example.com", expected: "https://drycc.example.com"},
		{name: "scheme-less host with port", input: "drycc.example.com:443", expected: "https://drycc.example.com:443"},
		{name: "explicit http", input: "http://drycc.example.com", expected: "https://drycc.example.com", upgraded: true},
		{name: "uppercase http", input: "HTTP://drycc.example.com", expected: "https://drycc.example.com", upgraded: true},
		{name: "explicit https", input: "https://drycc.example.com", expected: "https://drycc.example.com"},
		{name: "surrounding whitespace", input: "  drycc.example.com  ", expected: "https://drycc.example.com"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			normalized, upgraded := NormalizeControllerURL(test.input)
			if normalized != test.expected {
				t.Errorf("Expected %s, Got %s", test.expected, normalized)
			}
			if upgraded != test.upgraded {
				t.Errorf("Expected upgraded=%v, Got %v", test.upgraded, upgraded)
			}
		})
	}
}
