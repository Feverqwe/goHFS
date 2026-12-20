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
