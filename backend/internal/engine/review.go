package engine

import (
	"strings"
	"unicode"
)

// ReviewRouting is an experimental offline decision policy. The sample is
// assigned independently of the gold label. Missing reviews remain uncertain.
func ReviewRouting(f Fact, local, text string, sample bool) bool {
	if local == I || local != f.Result || f.Exception != "" || sample {
		return true
	}
	for _, r := range text {
		if unicode.In(r, unicode.Devanagari) {
			return true
		}
	}
	for _, token := range strings.Fields(normalize(text)) {
		switch token {
		case "hai", "ho", "hoga", "hogi", "hain", "koi", "kya", "aap", "nahi", "nahin", "se", "bhi", "mujhe", "tum", "aapko", "ka", "ank", "tumse", "ko", "koee", "mein", "hum", "mat", "apna", "aapka", "kaisi":
			return true
		}
	}
	return false
}

func FuseReview(f Fact, local, review string, routed bool) string {
	if f.Result == "MATCH" {
		return "MATCH"
	}
	if !routed {
		return local
	}
	switch review {
	case "MATCH":
		if f.Exception != "" {
			return I
		}
		return "MATCH"
	case "NO_MATCH":
		return "NO_MATCH"
	default:
		return I
	}
}
