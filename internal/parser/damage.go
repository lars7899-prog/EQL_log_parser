package parser

import (
	"regexp"
	"strconv"
)

var damageTakenRe = regexp.MustCompile(
	`^You have taken (\d+) damage from (.+?) by (.+?)\.$`,
)

var damageTakenSimpleRe = regexp.MustCompile(
	`^You have taken (\d+) damage from (.+?)\.$`,
)

var nonMeleeDamageTakenRe = regexp.MustCompile(
	`^You were hit by non-melee for (\d+) damage\.$`,
)

var nonMeleeBurnRe = regexp.MustCompile(
	`^YOU are burned by (.+?)'s (.+?) for (\d+) points? of non-melee damage!$`,
)

var targetDamageByAbilityRe = regexp.MustCompile(
	`^(.+?) has taken (\d+) damage by (.+?)\.$`,
)

var targetDamageFromYourAbilityRe = regexp.MustCompile(
	`^(.+?) has taken (\d+) damage from your (.+?)\. \((.+?)\)$`,
)

var nonMeleeEffectRe = regexp.MustCompile(
	`^YOU are (.+?) by (.+?)'s (.+?) for (\d+) points? of non-melee damage!$`,
)

var youWereEffectedRe = regexp.MustCompile(
	`^YOU were (.+?)\.$`,
)

func parseDamage(msg string, rawLine string) *CombatEvent {
	if matches := damageTakenRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[1])

		return &CombatEvent{
			EventFamily: "damage",
			EventType:   "spell",
			Actor:       normalizeName(matches[3]),
			Target:      "You",
			Amount:      amount,
			AbilityName: matches[2],
			SourceKind:  "damage",
			RawLine:     rawLine,
		}
	}

	if matches := damageTakenSimpleRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[1])

		return &CombatEvent{
			EventFamily: "damage",
			EventType:   "spell",
			Target:      "You",
			Amount:      amount,
			AbilityName: matches[2],
			SourceKind:  "damage",
			RawLine:     rawLine,
		}
	}

	if matches := nonMeleeDamageTakenRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[1])

		return &CombatEvent{
			EventFamily: "damage",
			EventType:   "non_melee",
			Target:      "You",
			Amount:      amount,
			SourceKind:  "damage",
			RawLine:     rawLine,
		}
	}

	if matches := nonMeleeBurnRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[3])

		return &CombatEvent{
			EventFamily: "damage",
			EventType:   "non_melee",
			Actor:       normalizeName(matches[1]),
			Target:      "You",
			AbilityName: matches[2],
			Amount:      amount,
			SourceKind:  "damage",
			RawLine:     rawLine,
		}
	}

	if matches := targetDamageByAbilityRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[2])

		return &CombatEvent{
			EventFamily: "damage",
			EventType:   "ability",
			Target:      normalizeName(matches[1]),
			Amount:      amount,
			AbilityName: matches[3],
			SourceKind:  "damage",
			RawLine:     rawLine,
		}
	}

	if matches := targetDamageFromYourAbilityRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[2])

		return &CombatEvent{
			EventFamily: "damage",
			EventType:   "ability",
			Actor:       "You",
			Target:      normalizeName(matches[1]),
			Amount:      amount,
			AbilityName: matches[3],
			Special:     matches[4],
			SourceKind:  "damage",
			RawLine:     rawLine,
		}
	}

	if matches := nonMeleeEffectRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[4])

		return &CombatEvent{
			EventFamily: "damage",
			EventType:   matches[1],
			Actor:       normalizeName(matches[2]),
			Target:      "You",
			AbilityName: matches[3],
			Amount:      amount,
			SourceKind:  "damage",
			RawLine:     rawLine,
		}
	}

	if matches := youWereEffectedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "damage", EventType: matches[1], Target: "You", SourceKind: "damage", RawLine: rawLine}
	}

	return nil
}
