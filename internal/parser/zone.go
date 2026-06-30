package parser

import "regexp"

var zoneEnterRe = regexp.MustCompile(
	`^You have entered (.+?)\.?$`,
)

var instanceCreateRe = regexp.MustCompile(
	`^Player (.+?) creating instance (.+?) \d+\.$`,
)

var instanceAvailableRe = regexp.MustCompile(
	`^(.+?) is now available to you\.$`,
)

var removedFromInstanceRe = regexp.MustCompile(
	`^(.+?) has been removed from (.+?)\.$`,
)

var currentZoneRe = regexp.MustCompile(
	`^You are currently in: (.+)$`,
)

var pickzoneCombatRe = regexp.MustCompile(
	`^You cannot use /pickzone while in combat\.$`,
)

var pickzoneWaitRe = regexp.MustCompile(
	`^You must wait \d+ minutes between switching zones using /pickzone\. Remaining wait: \d+ seconds\.$`,
)

func parseZone(msg string, rawLine string) *CombatEvent {
	if matches := zoneEnterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "zone", EventType: "enter", Target: matches[1], SourceKind: "zone", RawLine: rawLine}
	}

	if matches := instanceCreateRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "zone", EventType: "instance_create", Actor: matches[1], Target: matches[2], SourceKind: "zone", RawLine: rawLine}
	}

	if matches := instanceAvailableRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "zone", EventType: "instance_available", Target: matches[1], SourceKind: "zone", RawLine: rawLine}
	}

	if matches := removedFromInstanceRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "zone", EventType: "instance_removed", Actor: matches[1], Target: matches[2], SourceKind: "zone", RawLine: rawLine}
	}

	if matches := currentZoneRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "zone", EventType: "current_zone", Target: matches[1], SourceKind: "zone", RawLine: rawLine}
	}

	if pickzoneCombatRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "pickzone_combat", SourceKind: "system", RawLine: rawLine}
	}

	if pickzoneWaitRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "pickzone_wait", SourceKind: "system", RawLine: rawLine}
	}

	return nil
}
