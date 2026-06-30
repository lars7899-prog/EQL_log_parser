package parser

import "regexp"

var corpseFlavorRe = regexp.MustCompile(
	`^(.+?)'s corpse blinks in confusion, obviously surprised that .+? has met .+? end at the hands of mere mortals\.$`,
)

var diesFlavorRe = regexp.MustCompile(
	`^(.+?) dies\.$`,
)

func parseFlavor(msg string, rawLine string) *CombatEvent {
	if matches := corpseFlavorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "corpse_message", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := diesFlavorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "dies", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	return nil
}
