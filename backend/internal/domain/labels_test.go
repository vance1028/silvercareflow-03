package domain

import "testing"

func TestNormalizeLabelsCopiesAndCleansValues(t *testing.T) {
	labels := map[string]string{" Resident ": " North ", "": "ignored", "empty": " "}
	got := NormalizeLabels(labels)
	if got["resident"] != "North" || len(got) != 1 {
		t.Fatalf("labels=%v", got)
	}
	got["resident"] = "changed"
	if labels[" Resident "] != " North " {
		t.Fatal("source labels were mutated")
	}
}
