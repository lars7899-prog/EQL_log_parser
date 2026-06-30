package parser

import "regexp"

var sharpRockHeadRe = regexp.MustCompile(
	`^A sharp rock falls from the low ceiling, banging you on the head! .+$`,
)

var mudEyesRe = regexp.MustCompile(
	`^You have mud in your eyes\.$`,
)

var wipeMudRe = regexp.MustCompile(
	`^You wipe the mud away\.$`,
)

var drowningRe = regexp.MustCompile(
	`^YOU are drowning!$`,
)

var chokeDeathRe = regexp.MustCompile(
	`^You have choked to death, unable to breathe!$`,
)

func parseEnvironment(msg string, rawLine string) *CombatEvent {
	if sharpRockHeadRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "environment", EventType: "sharp_rock", Target: "You", SourceKind: "environment", RawLine: rawLine}
	}

	if mudEyesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "environment", EventType: "mud_eyes", Target: "You", SourceKind: "environment", RawLine: rawLine}
	}

	if wipeMudRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "environment", EventType: "wipe_mud", Target: "You", SourceKind: "environment", RawLine: rawLine}
	}

	if drowningRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "environment", EventType: "drowning", Target: "You", SourceKind: "environment", RawLine: rawLine}
	}

	if chokeDeathRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "environment", EventType: "death", Target: "You", DamageType: "choke", SourceKind: "environment", RawLine: rawLine}
	}

	return nil
}
