package parser

import (
	"regexp"
	"strconv"
)

var youHealDirectRe = regexp.MustCompile(
	`^You healed (.+?) for (-?\d+)(?: \(\d+\))? hit points by (.+?)(?:\. \((.+?)\))?\.?$`,
)

var healDirectRe = regexp.MustCompile(
	`^(.+?) healed (.+?) for (-?\d+)(?: \(\d+\))? hit points by (.+?)(?:\. \((.+?)\))?\.?$`,
)

var healHotRe = regexp.MustCompile(
	`^(.+?) healed (.+?) over time for (-?\d+)(?: \(\d+\))? hit points by (.+?)(?:\. \((.+?)\))?\.?$`,
)

var healNoSpellRe = regexp.MustCompile(
	`^(.+?) healed (.+?) for (\d+) hit points\.$`,
)

var healHotNoSpellRe = regexp.MustCompile(
	`^(.+?) healed (.+?) over time for (\d+) hit points\.$`,
)

var bandageMustTargetPlayerRe = regexp.MustCompile(
	`^You must target a player to bandage\.\s*$`,
)

var bandageBeginSelfRe = regexp.MustCompile(
	`^You begin to bandage yourself\.\s*$`,
)

var bandageCompleteRe = regexp.MustCompile(
	`^The bandaging is complete\.\s*$`,
)

var bandageSelfCapRe = regexp.MustCompile(
	`^You cannot be bandaged past (\d+) percent of your max hit points\.\s*$`,
)

var bandageTargetCapRe = regexp.MustCompile(
	`^You cannot bandage your target past (\d+) percent of their hit points\.\s*$`,
)

var seededHealingEnergyRe = regexp.MustCompile(
	`^(.+?) is seeded with healing energy\.$`,
)

var healedFromWithinRe = regexp.MustCompile(
	`^(.+?) is healed from within\.$`,
)

func parseHealing(msg string, rawLine string) *CombatEvent {
	if bandageMustTargetPlayerRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "healing", EventType: "bandage_requires_player_target", Actor: "You", SourceKind: "healing", RawLine: rawLine}
	}

	if bandageBeginSelfRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "healing", EventType: "bandage_begin", Actor: "You", Target: "You", AbilityName: "Bandage", SourceKind: "healing", RawLine: rawLine}
	}

	if bandageCompleteRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "healing", EventType: "bandage_complete", Actor: "You", AbilityName: "Bandage", SourceKind: "healing", RawLine: rawLine}
	}

	if matches := bandageSelfCapRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "healing", EventType: "bandage_self_cap", Actor: "You", Target: "You", AbilityName: "Bandage", Special: matches[1], SourceKind: "healing", RawLine: rawLine}
	}

	if matches := bandageTargetCapRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "healing", EventType: "bandage_target_cap", Actor: "You", AbilityName: "Bandage", Special: matches[1], SourceKind: "healing", RawLine: rawLine}
	}

	if matches := seededHealingEnergyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "healing", EventType: "seeded_healing_energy", Target: normalizeName(matches[1]), SourceKind: "healing", RawLine: rawLine}
	}

	if matches := healedFromWithinRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "healing", EventType: "healed_from_within", Target: normalizeName(matches[1]), SourceKind: "healing", RawLine: rawLine}
	}

	if matches := healHotRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[3])
		return &CombatEvent{EventFamily: "healing", EventType: "hot", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), Amount: amount, AbilityName: matches[4], Special: optionalMatch(matches, 5), SourceKind: "healing", RawLine: rawLine}
	}

	if matches := youHealDirectRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[2])
		return &CombatEvent{EventFamily: "healing", EventType: "direct", Actor: "You", Target: normalizeName(matches[1]), Amount: amount, AbilityName: matches[3], Special: optionalMatch(matches, 4), SourceKind: "healing", RawLine: rawLine}
	}

	if matches := healDirectRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[3])
		return &CombatEvent{EventFamily: "healing", EventType: "direct", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), Amount: amount, AbilityName: matches[4], Special: optionalMatch(matches, 5), SourceKind: "healing", RawLine: rawLine}
	}

	if matches := healHotNoSpellRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[3])
		return &CombatEvent{EventFamily: "healing", EventType: "hot", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), Amount: amount, SourceKind: "healing", RawLine: rawLine}
	}

	if matches := healNoSpellRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[3])
		return &CombatEvent{EventFamily: "healing", EventType: "direct", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), Amount: amount, SourceKind: "healing", RawLine: rawLine}
	}

	return nil
}
