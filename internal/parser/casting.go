package parser

import "regexp"

var castingBeginRe = regexp.MustCompile(
	`^You begin casting (.+?)\.?$`,
)

var regainConcentrationRe = regexp.MustCompile(
	`^(.+?) regains concentration and continues casting\.$`,
)

var castingContinueRe = regexp.MustCompile(
	`^You regain your concentration and continue your casting\.?$`,
)

var npcCastingRe = regexp.MustCompile(
	`^(.+?) begins casting (.+?)\.?$`,
)

var spellInterruptedRe = regexp.MustCompile(
	`^(.+?)'s (.+?) spell is interrupted\.$`,
)

var yourSpellInterruptedRe = regexp.MustCompile(
	`^Your (.+?) spell is interrupted\.$`,
)

var spellProtectedRe = regexp.MustCompile(
	`^(.+?) tries to cast a spell on you, but you are protected\.$`,
)

var singingRe = regexp.MustCompile(
	`^(.+?) begins singing (.+?)\.$`,
)

var beginsChantRe = regexp.MustCompile(
	`^(.+?) begins to chant\.$`,
)

var beginInvocationChangeRe = regexp.MustCompile(
	`^You begin to change your invocation\.$`,
)

var beginSpellbladeInvocationRe = regexp.MustCompile(
	`^You begin reciting the spellblade invocation\.$`,
)

var beginRecoveryInvocationRe = regexp.MustCompile(
	`^You begin reciting the recovery invocation\.$`,
)

var beginOverchannelInvocationRe = regexp.MustCompile(
	`^You begin reciting the overchannel invocation\.$`,
)

var beginEmpoweringInvocationRe = regexp.MustCompile(
	`^You begin reciting the empowering invocation\.$`,
)

var changeInvocationRe = regexp.MustCompile(
	`^You change your invocation\.$`,
)

var beginDivineInvocationRe = regexp.MustCompile(
	`^You begin reciting the divine invocation\.$`,
)

func parseCasting(msg string, rawLine string) *CombatEvent {
	if matches := castingBeginRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "casting", EventType: "begin", Actor: "You", AbilityName: matches[1], SourceKind: "casting", RawLine: rawLine}
	}

	if castingContinueRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "casting", EventType: "continue", Actor: "You", SourceKind: "casting", RawLine: rawLine}
	}

	if matches := npcCastingRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "casting", EventType: "npc_begin", Actor: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "casting", RawLine: rawLine}
	}

	if matches := regainConcentrationRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "casting",
			EventType:   "recover",
			Actor:       normalizeName(matches[1]),
			SourceKind:  "casting",
			RawLine:     rawLine,
		}
	}

	if matches := spellInterruptedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "casting", EventType: "interrupted", Actor: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "casting", RawLine: rawLine}
	}

	if matches := yourSpellInterruptedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "casting", EventType: "interrupted", Actor: "You", AbilityName: matches[1], SourceKind: "casting", RawLine: rawLine}
	}

	if matches := spellProtectedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "casting", EventType: "protected", Actor: normalizeName(matches[1]), Target: "You", SourceKind: "casting", RawLine: rawLine}
	}

	if matches := singingRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "casting",
			EventType:   "song_begin",
			Actor:       normalizeName(matches[1]),
			AbilityName: matches[2],
			SourceKind:  "casting",
			RawLine:     rawLine,
		}
	}

	if matches := beginsChantRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "casting",
			EventType:   "chant_begin",
			Actor:       normalizeName(matches[1]),
			SourceKind:  "casting",
			RawLine:     rawLine,
		}
	}

	if beginInvocationChangeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "casting", EventType: "invocation_change_begin", Actor: "You", SourceKind: "casting", RawLine: rawLine}
	}

	if beginSpellbladeInvocationRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "casting", EventType: "spellblade_invocation_begin", Actor: "You", SourceKind: "casting", RawLine: rawLine}
	}

	if beginRecoveryInvocationRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "casting", EventType: "recovery_invocation_begin", Actor: "You", SourceKind: "casting", RawLine: rawLine}
	}

	if beginOverchannelInvocationRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "casting", EventType: "overchannel_invocation_begin", Actor: "You", SourceKind: "casting", RawLine: rawLine}
	}

	if beginEmpoweringInvocationRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "casting", EventType: "empowering_invocation_begin", Actor: "You", SourceKind: "casting", RawLine: rawLine}
	}

	if changeInvocationRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "casting", EventType: "invocation_change", Actor: "You", SourceKind: "casting", RawLine: rawLine}
	}

	if beginDivineInvocationRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "casting", EventType: "divine_invocation_begin", Actor: "You", SourceKind: "casting", RawLine: rawLine}
	}

	return nil
}
