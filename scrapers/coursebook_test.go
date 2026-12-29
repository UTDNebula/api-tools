package scrapers

import "testing"

func TestNormalizeCoursebookTerm(t *testing.T) {
	for input, want := range map[string]string{
		"24F": "24f", "24f": "24f",
		"26S": "26s", "00s": "00s",
		"99U": "99u", "26u": "26u",
	} {
		got, err := normalizeCoursebookTerm(input)
		if err != nil || got != want {
			t.Errorf("normalizeCoursebookTerm(%q) = %q, %v; want %q, nil", input, got, err, want)
		}
	}
}

func TestNormalizeCoursebookTermRejectsMalformedInput(t *testing.T) {
	for _, input := range []string{"", "4f", "124f", "24fextra", "abc24f", "24X", "24", " 24F", "24f\n"} {
		if _, err := normalizeCoursebookTerm(input); err == nil {
			t.Errorf("normalizeCoursebookTerm(%q) succeeded, want an error", input)
		}
	}
}
