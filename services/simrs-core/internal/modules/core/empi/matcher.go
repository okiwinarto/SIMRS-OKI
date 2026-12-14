package empi

import (
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

// MatchOutcome classifies deterministic and probabilistic EMPI outcomes (FR-001).
type MatchOutcome string

const (
	OutcomeHardStopDeterministic MatchOutcome = "HARD_STOP_DETERMINISTIC"
	OutcomeHighMatchSideBySide   MatchOutcome = "HIGH_MATCH_SIDE_BY_SIDE"
	OutcomeStewardReviewQueue    MatchOutcome = "STEWARD_REVIEW_QUEUE"
	OutcomeNoMatch               MatchOutcome = "NO_MATCH"
)

// CandidateProfile represents non-PII-secret fields used for probabilistic scoring.
type CandidateProfile struct {
	PatientID   uuid.UUID `json:"patient_id"`
	NoRM        string    `json:"no_rm"`
	FullName    string    `json:"full_name"`
	BirthDate   time.Time `json:"birth_date"`
	Sex         string    `json:"sex"`
	MotherName  string    `json:"mother_name,omitempty"`
	PhoneLast4  string    `json:"phone_last4,omitempty"`
	MatchedRule string    `json:"matched_rule,omitempty"`
	Score       float64   `json:"score"`
	Outcome     MatchOutcome `json:"outcome"`
}

var titleStopwords = map[string]struct{}{
	"tn": {}, "ny": {}, "nn": {}, "sdr": {}, "dr": {}, "drg": {},
	"by": {}, "h": {}, "hj": {}, "ir": {}, "prof": {}, "apt": {},
}

func cleanPersonName(raw string) string {
	cleaned := strings.NewReplacer(".", " ", ",", " ", "'", "", "-", " ").Replace(strings.ToLower(strings.TrimSpace(raw)))
	tokens := strings.Fields(cleaned)
	kept := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		if _, skip := titleStopwords[tok]; skip {
			continue
		}
		kept = append(kept, tok)
	}
	if len(kept) == 0 {
		return strings.Join(tokens, " ")
	}
	return strings.Join(kept, " ")
}

// IndonesianSoundex produces a phonetic code tuned for Indonesian / Sundanese / Javanese orthography.
func IndonesianSoundex(raw string) string {
	s := cleanPersonName(raw)
	if s == "" {
		return ""
	}
	// Map classical EYD/Van Ophuijsen and loan spellings.
	replacer := strings.NewReplacer(
		"oe", "u",
		"dj", "j",
		"tj", "c",
		"nj", "ny",
		"sj", "sy",
		"ch", "k",
		"kh", "k",
		"ph", "f",
		"dh", "d",
		"th", "t",
		"y", "i",
		" ", "",
	)
	s = replacer.Replace(s)
	runes := make([]rune, 0, len(s))
	for _, r := range s {
		if unicode.IsLetter(r) {
			runes = append(runes, r)
		}
	}
	if len(runes) == 0 {
		return ""
	}
	codeOf := func(r rune) byte {
		switch r {
		case 'b', 'f', 'p', 'v':
			return '1'
		case 'c', 'g', 'j', 'k', 'q', 's', 'x', 'z':
			return '2'
		case 'd', 't':
			return '3'
		case 'l':
			return '4'
		case 'm', 'n':
			return '5'
		case 'r':
			return '6'
		default:
			return 0
		}
	}

	var out [4]byte
	first := unicode.ToUpper(runes[0])
	if first < 'A' || first > 'Z' {
		first = 'X'
	}
	out[0] = byte(first) // #nosec G115 -- clamped to ASCII A..Z above
	idx := 1
	prev := codeOf(runes[0])
	for i := 1; i < len(runes) && idx < 4; i++ {
		c := codeOf(runes[i])
		if c != 0 && c != prev {
			out[idx] = c
			idx++
		}
		prev = c
	}
	for idx < 4 {
		out[idx] = '0'
		idx++
	}
	return string(out[:])
}

// JaroWinkler calculates Jaro-Winkler similarity (0.0 .. 1.0) over Unicode runes.
func JaroWinkler(aRaw, bRaw string) float64 {
	a := []rune(cleanPersonName(aRaw))
	b := []rune(cleanPersonName(bRaw))
	if len(a) == 0 && len(b) == 0 {
		return 1.0
	}
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}

	maxDist := len(a)
	if len(b) > maxDist {
		maxDist = len(b)
	}
	matchWindow := maxDist/2 - 1
	if matchWindow < 0 {
		matchWindow = 0
	}

	aMatched := make([]bool, len(a))
	bMatched := make([]bool, len(b))
	matches := 0

	for i := range a {
		start := i - matchWindow
		if start < 0 {
			start = 0
		}
		end := i + matchWindow + 1
		if end > len(b) {
			end = len(b)
		}
		for j := start; j < end; j++ {
			if !bMatched[j] && a[i] == b[j] {
				aMatched[i] = true
				bMatched[j] = true
				matches++
				break
			}
		}
	}
	if matches == 0 {
		return 0.0
	}

	transpositions := 0
	k := 0
	for i := range a {
		if !aMatched[i] {
			continue
		}
		for !bMatched[k] {
			k++
		}
		if a[i] != b[k] {
			transpositions++
		}
		k++
	}

	m := float64(matches)
	jaro := (m/float64(len(a)) + m/float64(len(b)) + (m-float64(transpositions)/2.0)/m) / 3.0

	prefix := 0
	limit := 4
	if len(a) < limit {
		limit = len(a)
	}
	if len(b) < limit {
		limit = len(b)
	}
	for i := 0; i < limit; i++ {
		if a[i] == b[i] {
			prefix++
		} else {
			break
		}
	}
	return jaro + float64(prefix)*0.1*(1.0-jaro)
}

// ScoreProbabilistic computes the weighted 0..100 match score per FR-001 (Name, DOB, Sex, Mother, Last4HP).
func ScoreProbabilistic(probe, existing CandidateProfile) (float64, MatchOutcome) {
	// Weight allocation: full_name (40), birth_date (25), sex (10), mother_name (15), phone_last4 (10)
	nameSim := JaroWinkler(probe.FullName, existing.FullName)
	soundexBonus := 0.0
	sdxProbe := IndonesianSoundex(probe.FullName)
	sdxExisting := IndonesianSoundex(existing.FullName)
	if sdxProbe != "" && sdxProbe == sdxExisting {
		soundexBonus = 1.0
	}
	nameScore := 40.0 * (0.7*nameSim + 0.3*soundexBonus)

	dobScore := 0.0
	if !probe.BirthDate.IsZero() && !existing.BirthDate.IsZero() {
		py, pm, pd := probe.BirthDate.Date()
		ey, em, ed := existing.BirthDate.Date()
		switch {
		case py == ey && pm == em && pd == ed:
			dobScore = 25.0
		case py == ey && int(pm) == ed && pd == int(em):
			// Common day/month transposition typo.
			dobScore = 15.0
		case py == ey && (pm == em || pd == ed):
			dobScore = 10.0
		}
	}

	sexScore := 0.0
	ps := strings.ToUpper(strings.TrimSpace(probe.Sex))
	es := strings.ToUpper(strings.TrimSpace(existing.Sex))
	if ps != "" && ps != "U" && ps == es {
		sexScore = 10.0
	}

	motherScore := 0.0
	if strings.TrimSpace(probe.MotherName) != "" && strings.TrimSpace(existing.MotherName) != "" {
		motherScore = 15.0 * JaroWinkler(probe.MotherName, existing.MotherName)
	}

	phoneScore := 0.0
	pPhone := strings.TrimSpace(probe.PhoneLast4)
	ePhone := strings.TrimSpace(existing.PhoneLast4)
	if len(pPhone) == 4 && pPhone == ePhone {
		phoneScore = 10.0
	}

	total := math.Round((nameScore+dobScore+sexScore+motherScore+phoneScore)*100) / 100
	return total, ClassifyProbabilisticScore(total)
}

// ClassifyProbabilisticScore maps 0..100 score to FR-001 thresholds.
func ClassifyProbabilisticScore(score float64) MatchOutcome {
	switch {
	case score >= 85.0:
		return OutcomeHighMatchSideBySide
	case score >= 65.0:
		return OutcomeStewardReviewQueue
	default:
		return OutcomeNoMatch
	}
}
