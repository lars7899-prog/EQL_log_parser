package parser

import (
	"strings"
	"unicode"
)

// StripTimestamp returns the message body used by regex parsers. EQ logs are
// usually "[date] message", but the normalizer runs first because copied logs
// and long-running clients can contain invisible formatting bytes.
func StripTimestamp(rawLine string) string {
	rawLine = normalizeLogText(rawLine)

	if strings.HasPrefix(rawLine, "[") {
		if idx := strings.Index(rawLine, "] "); idx >= 0 {
			return strings.TrimSpace(rawLine[idx+2:])
		}
	}

	return strings.TrimSpace(rawLine)
}

// normalizeLogText removes characters that make rendered text look normal while
// byte-for-byte regex matching fails: BOMs, nonbreaking spaces, zero-width and
// bidi format marks, and stray control bytes.
func normalizeLogText(line string) string {
	line = strings.NewReplacer(
		"\ufeff", "",
		"\u00a0", " ",
		"\u200b", "",
	).Replace(line)

	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\t' {
			return -1
		}
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, line)
}

// compactLogText is a last-resort matching form for a handful of stubborn
// system/flavor messages. It deliberately discards punctuation and whitespace
// so invisible characters embedded inside words cannot block classification.
func compactLogText(line string) string {
	line = strings.ToLower(normalizeLogText(line))

	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, line)
}

// optionalMatch reads optional regexp capture groups without forcing every
// parser branch to repeat the same bounds check.
func optionalMatch(matches []string, index int) string {
	if index >= 0 && index < len(matches) {
		return matches[index]
	}
	return ""
}

// normalizeName keeps common player references stable without trying to solve
// ownership or pet attribution yet. That enrichment comes after line coverage.
func normalizeName(name string) string {
	return CanonicalEntityName(name)
}

// CanonicalEntityName keeps entity identity stable across equivalent log text.
// It is exported so UI/database ingestion can canonicalize any fields produced
// by older parser branches or literal constants.
func CanonicalEntityName(name string) string {
	name = strings.TrimSpace(normalizeLogText(name))

	switch name {
	case "you", "YOU":
		return "You"
	}

	if strings.HasPrefix(name, "on ") {
		name = strings.TrimSpace(strings.TrimPrefix(name, "on "))
	}

	if strings.HasPrefix(name, "A ") {
		return "a " + strings.TrimPrefix(name, "A ")
	}

	if strings.HasPrefix(name, "An ") {
		return "an " + strings.TrimPrefix(name, "An ")
	}

	return name
}

// EntityActorName returns the canonical actor name when the event actor is an
// entity suitable for later player/NPC/pet classification.
func EntityActorName(event *CombatEvent) string {
	if event == nil {
		return ""
	}
	if event.EventFamily == "healing" {
		return ""
	}
	if event.EventFamily == "chat" && isChatChannelArtifact(event.Actor) {
		return ""
	}
	return ClassifiableEntityName(event.Actor)
}

// EntityTargetName returns the canonical target name when the event target is
// an entity suitable for later player/NPC/pet classification. Parsed events may
// legitimately use Target for items or objects; those stay on the event but are
// intentionally excluded from the entity registry and live classification list.
func EntityTargetName(event *CombatEvent) string {
	if event == nil || !targetIsClassifiableEntity(event) {
		return ""
	}
	return ClassifiableEntityName(event.Target)
}

func targetIsClassifiableEntity(event *CombatEvent) bool {
	if ClassifiableEntityName(event.Target) == "" {
		return false
	}

	switch event.EventFamily {
	case "loot":
		switch event.EventType {
		case "steal_failed", "steal_coin", "steal_item":
			return true
		default:
			return false
		}
	case "merchant":
		switch event.EventType {
		case "purchase", "purchase_spell":
			return true
		default:
			return false
		}
	case "healing", "inventory", "crafting", "achievement", "channel", "loading", "zone", "system", "spell_system":
		return false
	case "targeting":
		switch event.EventType {
		case "corpse", "helm_hint":
			return false
		default:
			return true
		}
	case "flavor":
		switch event.EventType {
		case "dies", "corpse_message", "corpse_dies_more", "dies_more", "corpse_ceases_move":
			return true
		default:
			return false
		}
	default:
		return true
	}
}

func ClassifiableEntityName(name string) string {
	name = CanonicalEntityName(name)
	if name == "" || isChatChannelArtifact(name) || isPronounEntity(name) || isPossessivePseudoEntity(name) || isEffectPseudoEntity(name) {
		return ""
	}
	return name
}

func isPossessivePseudoEntity(name string) bool {
	return strings.HasPrefix(name, "Your ")
}

func isEffectPseudoEntity(name string) bool {
	lower := strings.ToLower(name)
	if lower == "the echo of healing" {
		return true
	}
	for _, suffix := range []string{
		"'s body",
		"'s corpse",
		"'s eyes",
		"'s face",
		"'s feet",
		"'s hands",
		"'s skin",
	} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func isPronounEntity(name string) bool {
	switch strings.ToLower(name) {
	case "himself", "herself", "itself", "themself", "themselves", "yourself", "myself":
		return true
	default:
		return false
	}
}

func isChatChannelArtifact(name string) bool {
	name = strings.TrimSpace(normalizeLogText(name))
	name = strings.Trim(name, "[]()")
	if name == "" {
		return false
	}
	if isKnownChatChannelName(name) {
		return true
	}
	if chatChannelNameRe.MatchString(name) {
		return true
	}

	runes := []rune(name)
	for idx, r := range runes {
		if r != ':' || idx == 0 || idx == len(runes)-1 {
			continue
		}
		digitEnd := idx + 1
		for digitEnd < len(runes) && unicode.IsDigit(runes[digitEnd]) {
			digitEnd++
		}
		if digitEnd == idx+1 {
			continue
		}
		if digitEnd == len(runes) || unicode.IsSpace(runes[digitEnd]) || strings.ContainsRune("[]()<>-:,", runes[digitEnd]) {
			return true
		}
	}
	return false
}

func isKnownChatChannelName(name string) bool {
	fields := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("[]()<>-:,", r)
	})
	for _, field := range fields {
		switch field {
		case "general", "newplayers", "auction", "ooc", "shout", "say", "guild", "group", "raid":
			return true
		}
	}
	return false
}
