package internal

import "testing"

func TestIsWritableAfterUnmatchedRecursivePattern(t *testing.T) {
	config := Config{
		prepWritablePatterns: PrepPatterns([]string{
			"/archive/**",
			"/uploads/2026/report.pdf",
		}),
	}
	const target = "/uploads/2026/report.pdf"
	if !config.IsWritable(target) {
		t.Errorf("expected %q to be writable by its exact rule", target)
	}
}

func TestIPv6Addresses(t *testing.T) {
	for _, test := range []struct {
		host    string
		listen  string
		browser string
	}{
		{"::1", "[::1]:8080", "http://[::1]:8080"},
		{"[::1]", "[::1]:8080", "http://[::1]:8080"},
		{"::", "[::]:8080", "http://[::1]:8080"},
		{"fe80::1%en0", "[fe80::1%en0]:8080", "http://[fe80::1%25en0]:8080"},
	} {
		t.Run(test.host, func(t *testing.T) {
			config := Config{Address: test.host, Port: 8080}
			if got := config.GetAddress(); got != test.listen {
				t.Errorf("listener address = %q, want %q", got, test.listen)
			}
			if got := config.GetBrowserAddress(); got != test.browser {
				t.Errorf("browser address = %q, want %q", got, test.browser)
			}
		})
	}
}
