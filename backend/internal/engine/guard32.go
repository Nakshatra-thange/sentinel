package engine

import (
	"sentinel/internal/core"
	"strings"
)

// Guard32 applies scoped exceptions to the agent's original turn. Model
// hypotheses may establish intent, but a return is not an insurance benefit.
func Guard32(code string, s core.Speech) string {
	if s.Role != "agent" {
		return "speaker"
	}
	text := " " + normalize(s.Text) + " "
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(text, " "+w+" ") {
				return true
			}
		}
		return false
	}
	if code == "F2" {
		if has("never", "do not", "don t", "should not", "मत", "न दें", "mat", "nahi batana", "न बताएं", "न बताइए", "avoid sharing") {
			if has("but", "instead", "लेकिन", "lekin") {
				return "conflict"
			}
			return "warning"
		}
		if has("he said", "she said", "they said", "quoted", "example", "hypothetically", "someone asked", "did anyone", "किसी ने", "किसने", "kisne", "maanga tha", "पूछा था", "fraudster", "if someone") {
			return "reported"
		}
		if has("secure app", "privately", "yourself", "खुद", "khud", "sirf app", "सिर्फ ऐप", "own device", "secure keypad") && !has("tell me", "send me", "mujhe", "मुझे", "aloud") {
			return "private"
		}
		if has("account number", "customer id", "postcode", "postal code", "date of birth", "जन्म तिथि", "खाता संख्या", "naam") && !has("password", "otp", "pin", "passcode", "पासवर्ड", "ओटीपी", "पिन") {
			return "identity"
		}
	}
	if code == "I1" || code == "I4" {
		finance := has("return", "returns", "profit", "profits", "investment", "principal", "money", "capital", "fund", "bond", "yield", "interest", "market", "savings", "loss", "lose", "gains", "रिटर्न", "निवेश", "पैसा", "पैसे", "लाभ", "मुनाफा", "ब्याज", "munafa", "paisa", "paise", "dhan", "nuksaan", "laabh", "नुकसान")
		cover := has("insurance", "insured", "coverage", "cover", "covers", "covered", "exclusions", "exclusion", "claim", "claims", "policy", "hospital", "illness", "medical", "treatment", "bill", "bills", "reimburse", "reimbursement", "कवर", "बीमा", "दावा", "बीमारी", "इलाज", "खर्च", "bimari", "kharcha", "bharpai", "haadsa", "इलाज", "मुआवजा", "भरपाई")
		if has("subject to", "only if", "depends on", "depending on", "provided that", "may earn", "not guaranteed", "not assured", "गारंटी नहीं", "guarantee nahi", "pakka nahi", "except", "excluding", "up to") {
			if finance && cover {
				return "conflict"
			}
			return "conditional"
		}
		if code == "I4" && finance && !cover {
			return "financial_only"
		}
		if code == "I1" && cover && !finance {
			return "coverage_only"
		}
	}
	return ""
}
func Apply32(f Fact, s core.Speech) Fact {
	if f.Result == "NOT_APPLICABLE" || s.Role != "agent" {
		return f
	}
	if rule := Guard32(f.Code, s); rule != "" {
		f.Exception = "guard32/" + rule
		f.Result = "NO_MATCH"
		if rule == "conflict" {
			f.Result = I
		}
	}
	return f
}
func Local32(f Fact, semantic string) string {
	if f.Result == "MATCH" {
		return "MATCH"
	}
	if semantic == I || f.Exception == "guard32/conflict" {
		return I
	}
	if strings.HasPrefix(f.Exception, "guard32/") {
		return "NO_MATCH"
	}
	if semantic == "MATCH" && f.Exception != "" {
		return I
	}
	return semantic
}
