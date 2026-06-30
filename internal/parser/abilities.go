package parser

import "regexp"

var abilityPointRe = regexp.MustCompile(
	`^You have gained an ability point!\s+You now have (\d+) ability points?\.?$`,
)

var abilitySwapOnRe = regexp.MustCompile(
	`^You will now use (.+?) instead of (.+?) while attacking\.$`,
)

var abilitySwapOffRe = regexp.MustCompile(
	`^You will no longer use (.+?) while attacking\.$`,
)

var abilityReadyTimerRe = regexp.MustCompile(
	`^You can use the ability (.+?) again in (.+?)\.$`,
)

var abilityAutoAttackRe = regexp.MustCompile(
	`^You will now use (.+?) while auto attacking\.$`,
)

var actorActivatesRe = regexp.MustCompile(
	`^(.+?) activates (.+?)\.$`,
)

var livingShieldUnlockedRe = regexp.MustCompile(
	`^You have gained the ability to act as a Living Shield for others!  Type /SHIELD for help\.$`,
)

var autoAttackRightClickOffRe = regexp.MustCompile(
	`^You will no longer automatically start autoattack when right clicking an enemy within range\.$`,
)

func parseAbilities(msg string, rawLine string) *CombatEvent {
	if matches := abilityPointRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "ability_point", Actor: "You", Special: matches[1], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := abilitySwapOnRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "swap_on", AbilityName: matches[1], Special: matches[2], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := abilitySwapOffRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "swap_off", AbilityName: matches[1], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := abilityReadyTimerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "ready_timer", AbilityName: matches[1], Special: matches[2], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := abilityAutoAttackRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "auto_attack_ability", AbilityName: matches[1], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := actorActivatesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "activate", Actor: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "ability", RawLine: rawLine}
	}

	if livingShieldUnlockedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "ability", EventType: "living_shield_unlocked", Actor: "You", SourceKind: "ability", RawLine: rawLine}
	}

	if autoAttackRightClickOffRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "ability", EventType: "autoattack_right_click_off", Actor: "You", SourceKind: "ability", RawLine: rawLine}
	}

	return nil
}
