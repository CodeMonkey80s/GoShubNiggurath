package game

import (
	"math/rand"
	"strings"
)

// Sound banks tuned for an unpronounceable, non-human feel: harsh onsets,
// throat-heavy middles, and clipped or droning endings.
var (
	onsets  = []string{"Vr", "Ny", "Gh", "Ix", "Thr", "Ozh", "Yi", "Ka", "Vre", "Na", "Xra", "Qu", "Zh", "Khr", "Uu"}
	middles = []string{"a", "aa", "e", "i", "o", "oo", "u", "uu", "ae", "ao", "û", "ï"}
	codas   = []string{"k", "l", "m", "n", "th", "gh", "x", "rr", "ss", "gr", "th'", "ul", "um", "ath", "ru"}
)

// GenerateName builds a single "Shub-" name from the sound banks.
func GenerateName(r *rand.Rand) string {
	var b strings.Builder
	b.WriteString("Shub-")
	b.WriteString(onsets[r.Intn(len(onsets))])
	b.WriteString(middles[r.Intn(len(middles))])
	b.WriteString(codas[r.Intn(len(codas))])

	// Occasionally bolt on a second syllable for longer, more monstrous names.
	if r.Intn(3) == 0 {
		b.WriteString(middles[r.Intn(len(middles))])
		b.WriteString(codas[r.Intn(len(codas))])
	}
	return b.String()
}

// GenerateNames returns n unique names generated from seed.
func GenerateNames(n int, seed int64) []string {
	r := rand.New(rand.NewSource(seed))
	seen := make(map[string]struct{}, n)
	names := make([]string, 0, n)

	for len(names) < n {
		name := GenerateName(r)
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names
}

// newName generates a single player name from seed.
func newName(seed int64) string {
	return GenerateName(rand.New(rand.NewSource(seed)))
}
