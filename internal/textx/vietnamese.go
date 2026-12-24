package textx

import "regexp"

const minSyllables = 0.35

var (
	syllable = regexp.MustCompile(`^(ngh|ng|nh|ch|gh|gi|kh|ph|qu|th|tr|[bcdghklmnprstvx])?(uye|uya|uyu|oai|oay|oeo|uay|uoi|uou|ieu|yeu|ia|ie|iu|ua|ue|ui|uo|uu|uy|oa|oe|oi|oo|ai|ao|au|ay|eo|eu|ye|a|e|i|o|u|y)(ch|ng|nh|[cmnpt])?$`)
	english  = regexp.MustCompile(`^(for|with|how|why|what|when|where|which|who|did|does|was|were|and|of|from|not|is|are|this|that|by|after|before|should|instead|into|without|between|using|via|or|can|cannot|add|fix|make)$`)
)

func UnaccentedVietnamese(s string) bool {
	if HasAccent(s) {
		return false
	}
	words, score := 0, 0.0
	for _, w := range Words(Fold(s)) {
		if w[0] >= '0' && w[0] <= '9' {
			continue
		}
		words++
		if syllable.MatchString(w) {
			score++
		}
		if english.MatchString(w) {
			score -= 0.15
		}
	}
	return words > 0 && score/float64(words) >= minSyllables
}
