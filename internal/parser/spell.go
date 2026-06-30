package parser

import (
	"regexp"
	"strconv"
)

var spellHitRe = regexp.MustCompile(
	`^(.+?) hit (.+?) for (\d+) points? of (.+?) damage by (.+?)\.?$`,
)

var dotTickRe = regexp.MustCompile(
	`^(.+?) has taken (\d+) damage from (.+?)\.$`,
)

var yourDotTickRe = regexp.MustCompile(
	`^(.+?) has taken (\d+) damage from your (.+?)\.?(?: \((.+?)\))?$`,
)

var resistSpellRe = regexp.MustCompile(
	`^You resist (.+?)'s (.+?)!$`,
)

var resistSimpleSpellRe = regexp.MustCompile(
	`^You resist (.+?)!$`,
)

var resistedSpellRe = regexp.MustCompile(
	`^(.+?) resisted your (.+?)!$`,
)

var spellForgetRe = regexp.MustCompile(
	`^You forget (.+?)\.$`,
)

var spellMemBeginRe = regexp.MustCompile(
	`^Beginning to memorize (.+?)\.\.\.$`,
)

var spellMemFinishRe = regexp.MustCompile(
	`^You have finished memorizing (.+?)\.$`,
)

var spellSetLoadedRe = regexp.MustCompile(
	`^Spell set (.+?) loaded\.$`,
)

var spellDamageByCasterRe = regexp.MustCompile(
	`^(.+?) has taken (\d+) damage from (.+?) by (.+?)\.?(?: \((.+?)\))?$`,
)

var spellMemAbortRe = regexp.MustCompile(
	`^Aborting memorization of spell\.$`,
)

var spellNeedsTargetRe = regexp.MustCompile(
	`^You must first select a target for this spell!$`,
)

var spellSetSavedRe = regexp.MustCompile(
	`^Spell set (.+?) saved\.$`,
)

var spellScribeBeginRe = regexp.MustCompile(
	`^Beginning to scribe (.+?)\.\.\.$`,
)

var spellScribeFinishRe = regexp.MustCompile(
	`^You have finished scribing (.+?)\.$`,
)

var blueAuraWeaponRe = regexp.MustCompile(
	`^A brilliant blue aura surrounds your weapon\.$`,
)

var lightBreezeMindRe = regexp.MustCompile(
	`^A light breeze slips through your mind\.$`,
)

var spellAlreadyScribedRe = regexp.MustCompile(
	`^You already have scribed the Spell: (.+?) in your book\.$`,
)

var cannotCastOnPetRe = regexp.MustCompile(
	`^You cannot cast this spell on your pet\.$`,
)

var cannotCastSpellOnTargetRe = regexp.MustCompile(
	`^You cannot cast (.+?) on (.+?)\.$`,
)

func parseSpell(msg string, rawLine string) *CombatEvent {

	if matches := spellHitRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[3])

		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "hit",
			Actor:       normalizeName(matches[1]),
			Target:      normalizeName(matches[2]),
			Amount:      amount,
			DamageType:  matches[4],
			AbilityName: matches[5],
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if matches := yourDotTickRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[2])

		return &CombatEvent{
			EventFamily: "dot",
			EventType:   "tick",
			Actor:       "You",
			Target:      normalizeName(matches[1]),
			Amount:      amount,
			AbilityName: matches[3],
			Special:     optionalMatch(matches, 4),
			SourceKind:  "dot",
			RawLine:     rawLine,
		}
	}

	if matches := dotTickRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[2])

		return &CombatEvent{
			EventFamily: "dot",
			EventType:   "tick",
			Target:      normalizeName(matches[1]),
			Amount:      amount,
			AbilityName: matches[3],
			SourceKind:  "dot",
			RawLine:     rawLine,
		}
	}

	if matches := resistSpellRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "resist",
			Actor:       normalizeName(matches[1]),
			Target:      "You",
			AbilityName: matches[2],
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if matches := resistSimpleSpellRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "spell", EventType: "resist", Target: "You", AbilityName: matches[1], SourceKind: "spell", RawLine: rawLine}
	}

	if matches := resistedSpellRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "resist",
			Actor:       "You",
			Target:      normalizeName(matches[1]),
			AbilityName: matches[2],
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if matches := spellForgetRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell_system",
			EventType:   "forget",
			AbilityName: matches[1],
			SourceKind:  "spell_system",
			RawLine:     rawLine,
		}
	}

	if matches := spellMemBeginRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell_system",
			EventType:   "memorize_begin",
			AbilityName: matches[1],
			SourceKind:  "spell_system",
			RawLine:     rawLine,
		}
	}

	if matches := spellMemFinishRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell_system",
			EventType:   "memorize_finish",
			AbilityName: matches[1],
			SourceKind:  "spell_system",
			RawLine:     rawLine,
		}
	}

	if matches := spellSetLoadedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell_system",
			EventType:   "spellset_load",
			AbilityName: matches[1],
			SourceKind:  "spell_system",
			RawLine:     rawLine,
		}
	}

	if matches := spellDamageByCasterRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[2])

		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "hit",
			Actor:       normalizeName(matches[4]),
			Target:      normalizeName(matches[1]),
			Amount:      amount,
			AbilityName: matches[3],
			Special:     optionalMatch(matches, 5),
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if spellMemAbortRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "spell_system", EventType: "memorize_abort", SourceKind: "spell_system", RawLine: rawLine}
	}

	if spellNeedsTargetRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "spell_system", EventType: "needs_target", SourceKind: "spell_system", RawLine: rawLine}
	}

	if matches := spellSetSavedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "spell_system", EventType: "spellset_save", AbilityName: matches[1], SourceKind: "spell_system", RawLine: rawLine}
	}

	if matches := spellScribeBeginRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "spell_system", EventType: "scribe_begin", AbilityName: matches[1], SourceKind: "spell_system", RawLine: rawLine}
	}

	if matches := spellScribeFinishRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "spell_system", EventType: "scribe_finish", AbilityName: matches[1], SourceKind: "spell_system", RawLine: rawLine}
	}

	if blueAuraWeaponRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "buff_gain",
			Actor:       "You",
			AbilityName: "Blue Aura Weapon",
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if lightBreezeMindRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "spell_feedback",
			Actor:       "You",
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if matches := spellAlreadyScribedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "spell_system", EventType: "already_scribed", AbilityName: matches[1], SourceKind: "spell_system", RawLine: rawLine}
	}

	if cannotCastOnPetRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "spell_system", EventType: "cannot_cast_on_pet", Actor: "You", SourceKind: "spell_system", RawLine: rawLine}
	}

	if matches := cannotCastSpellOnTargetRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "spell_system", EventType: "cannot_cast_on_target", Actor: "You", Target: normalizeName(matches[2]), AbilityName: matches[1], SourceKind: "spell_system", RawLine: rawLine}
	}

	return nil
}
