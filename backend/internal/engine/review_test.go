package engine

import "testing"

func TestReviewRouting(t *testing.T) {
	f := Fact{Result: "NO_MATCH"}
	if !ReviewRouting(f, "NO_MATCH", "paisa pakka hai", false) || !ReviewRouting(f, "NO_MATCH", "hello", true) || ReviewRouting(f, "NO_MATCH", "hello", false) {
		t.Fatal("negative sampling")
	}
	if FuseReview(f, "NO_MATCH", "", true) != I || FuseReview(Fact{Result: "MATCH"}, "NO_MATCH", "NO_MATCH", true) != "MATCH" {
		t.Fatal("review failure")
	}
}
