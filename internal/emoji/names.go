package emoji

import "fmt"

// CanonicalEmojiName returns a stable name for an emoji shortcode.
// Custom emoji names are kept as-is. Skin-tone suffixed names are
// normalized to a consistent "::skin-tone-N" form when possible.
func CanonicalEmojiName(name string, customs map[string]string) string {
	if _, ok := customs[name]; ok {
		return name
	}
	if base, modifier, ok := splitSkinToneSuffix(name); ok {
		if tone, ok := SkinToneNumber(modifier); ok {
			return fmt.Sprintf("%s::skin-tone-%d", CanonicalEmojiName(base, customs), tone)
		}
	}
	if canonical, ok := emojiNameCanonical[name]; ok {
		return canonical
	}
	if canonical, ok := CodepointFormCanonicalName(name); ok {
		return canonical
	}
	return name
}

// CanonicalMatrixName is kept as a compatibility name for older callers.
func CanonicalMatrixName(name string, customs map[string]string) string {
	return CanonicalEmojiName(name, customs)
}

func splitSkinToneSuffix(name string) (base string, modifier rune, ok bool) {
	// "<base>::skin-tone-N" (N is 2-6).
	if i := stringsLastIndex(name, "::skin-tone-"); i > 0 {
		tail := name[i+len("::skin-tone-"):]
		if len(tail) == 1 && tail[0] >= '2' && tail[0] <= '6' {
			return name[:i], 0x1F3FB + rune(tail[0]-'2'), true
		}
	}
	// "<base>_toneN" (N is 1-5).
	if len(name) >= 7 {
		end := name[len(name)-6:]
		if end[0] == '_' && end[1] == 't' && end[2] == 'o' && end[3] == 'n' && end[4] == 'e' && end[5] >= '1' && end[5] <= '5' {
			return name[:len(name)-6], 0x1F3FB + rune(end[5]-'1'), true
		}
	}
	return "", 0, false
}

func stringsLastIndex(s, sub string) int {
	// small local helper to avoid importing strings twice in odd edits
	for i := len(s) - len(sub); i >= 0; i-- {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
