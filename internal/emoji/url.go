package emoji

import "strings"

const vs16 = '\uFE0F'

// BuildStandardEmojiURL returns no CDN URL. Unicode emoji are rendered as
// glyphs; custom emoji URLs come from the room/account emoji map.
func BuildStandardEmojiURL(codepoints []rune) string {
	return ""
}

// CodepointsForShortcode resolves a shortcode name to Unicode codepoints.
func CodepointsForShortcode(name string) ([]rune, bool) {
	if u, ok := CodeMap()[":"+name+":"]; ok {
		return []rune(strings.TrimRight(u, " ")), true
	}
	cps, ok := CodepointsFromName(name)
	if !ok {
		return nil, false
	}
	if g := canonicalGlyphFor(cps); g != "" {
		return []rune(g), true
	}
	return cps, true
}

const customEmojiAliasPrefix = "alias:"

// BuildCustomEmojiURL resolves a shortcode name to a URL using the custom
// emoji map.
func BuildCustomEmojiURL(name string, customs map[string]string) (string, bool) {
	visited := make(map[string]struct{}, maxAliasHops)
	current := name
	for hop := 0; hop < maxAliasHops; hop++ {
		if _, seen := visited[current]; seen {
			return "", false
		}
		visited[current] = struct{}{}
		entry, ok := customs[current]
		if !ok {
			return "", false
		}
		if !strings.HasPrefix(entry, customEmojiAliasPrefix) {
			return entry, true
		}
		current = strings.TrimPrefix(entry, customEmojiAliasPrefix)
		if cps, ok := CodepointsForShortcode(current); ok {
			_ = cps
			// No CDN image for standard emoji; keep fallback to glyph.
			return "", false
		}
	}
	return "", false
}

// SkinToneNumber returns the skin tone number (2-6) for a modifier rune.
func SkinToneNumber(modifier rune) (int, bool) {
	if modifier < 0x1F3FB || modifier > 0x1F3FF {
		return 0, false
	}
	return int(modifier-0x1F3FB) + 2, true
}

// MatrixSkinToneNumber keeps compatibility with existing callers.
func MatrixSkinToneNumber(modifier rune) (int, bool) { return SkinToneNumber(modifier) }

// URLForShortcode resolves a shortcode to a custom emoji URL.
// Standard unicode emoji have no image URL and are rendered as glyphs.
func URLForShortcode(name string, customs map[string]string) (string, bool) {
	if u, ok := BuildCustomEmojiURL(name, customs); ok {
		return u, true
	}
	return "", false
}

func skinTonedURL(name string) (string, bool) { return "", false }

func tonePerPerson(tone string) (rune, rune, bool) { return 0, 0, false }
