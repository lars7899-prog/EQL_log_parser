package parser

import (
	"regexp"
	"strconv"
)

// Melee patterns cover physical hits, misses, avoids, and a few old-world proc
// text variants that read like combat even when no damage number is present.
var meleeSkills = `slash|slashes|pierce|pierces|bash|bashes|kick|kicks|hit|hits|crush|crushes|punch|punches|claw|claws|bite|bites|cleave|cleaves|backstab|backstabs|frenzy|frenzies|round kick|flying kick|dragon punch|eagle strike|tiger claw|reave|reaves|strike|strikes|smite|smites|slice|slices|smash|smashes|sting|stings|maul|mauls|shoot|shoots`

var playerHitRe = regexp.MustCompile(
	`^You (.+?) (.+?) for (\d+) points? of damage(?:\. \((.+?)\))?\.?$`,
)

var playerTargetAvoidRe = regexp.MustCompile(
	`^You try to (.+?) (.+?), but (.+?) (parries|dodges|blocks)!(?: \((.+?)\))?$`,
)

var playerMissRe = regexp.MustCompile(
	`^You try to (.+?) (.+?), but miss!?$`,
)

var playerMissSpecialRe = regexp.MustCompile(
	`^You try to (.+?) (.+?), but miss! \((.+?)\)$`,
)

var magicalSkinRe = regexp.MustCompile(
	`^You try to (.+?) (.+?), but (.+?)'s magical skin absorbs the blow!(?: \((.+?)\))?$`,
)

var meleeHitRe = regexp.MustCompile(
	`^(.+?) (` + meleeSkills + `) (.+?) for (\d+) points? of damage\.(?: \((.+?)\))?$`,
)

var meleeMissRe = regexp.MustCompile(
	`^(.+?) tries to (` + meleeSkills + `) (.+?), but misses!$`,
)

var meleeMissSpecialRe = regexp.MustCompile(
	`^(.+?) tries to (` + meleeSkills + `) (.+?), but misses! \((.+?)\)$`,
)

var meleeAvoidRe = regexp.MustCompile(
	`^(.+?) tries to (` + meleeSkills + `) (.+?), but (.+?) (dodges|parries|blocks|ripostes|riposte)!(?: \((.+?)\))?$`,
)

var meleeAvoidSingularRe = regexp.MustCompile(
	`^(.+?) tries to (` + meleeSkills + `) (.+?), but (.+?) (dodge|parry|block)!$`,
)

var youAvoidRe = regexp.MustCompile(
	`^(.+?) tries to (.+?) YOU, but YOU (dodge|parry|block)!(?: \((.+?)\))?$`,
)

var npcHitYouRe = regexp.MustCompile(
	`^(.+?) hits YOU for (\d+) points? of damage\.? \((.+?)\)$`,
)

var npcHitYouNormalRe = regexp.MustCompile(
	`^(.+?) hits YOU for (\d+) points? of damage\.?$`,
)

var yourMagicalSkinRe = regexp.MustCompile(
	`^(.+?) tries to (.+?) YOU, but YOUR magical skin absorbs the blow!(?: \((.+?)\))?$`,
)

var actorMagicalSkinRe = regexp.MustCompile(
	`^(.+?) tries to (.+?) (.+?), but (.+?)'s magical skin absorbs the blow!(?: \((.+?)\))?$`,
)

var lightningArcRe = regexp.MustCompile(
	`^(.+?)'?s body spasms as the lightning bolt arcs through them\.$`,
)

var burstOfFireRe = regexp.MustCompile(
	`^(.+?) singes as the Burst of Fire hits them\.$`,
)

var burstOfFlameRe = regexp.MustCompile(
	`^(.+?) singes as the Burst of Flame hits them\.$`,
)

func parseMelee(msg string, rawLine string) *CombatEvent {
	if matches := playerHitRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[3])

		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "hit",
			Actor:       "You",
			Skill:       matches[1],
			Target:      normalizeName(matches[2]),
			Amount:      amount,
			SourceKind:  "melee",
			Special:     optionalMatch(matches, 4),
			RawLine:     rawLine,
		}
	}

	if matches := playerTargetAvoidRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   normalizeOutcome(matches[4]),
			Actor:       "You",
			Skill:       matches[1],
			Target:      normalizeName(matches[2]),
			SourceKind:  "melee",
			Special:     optionalMatch(matches, 5),
			RawLine:     rawLine,
		}
	}

	if matches := playerMissSpecialRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "miss",
			Actor:       "You",
			Skill:       matches[1],
			Target:      normalizeName(matches[2]),
			Special:     matches[3],
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := playerMissRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "miss",
			Actor:       "You",
			Skill:       matches[1],
			Target:      normalizeName(matches[2]),
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := magicalSkinRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "absorb",
			Actor:       "You",
			Skill:       matches[1],
			Target:      normalizeName(matches[2]),
			Special:     optionalMatch(matches, 4),
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := meleeHitRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[4])

		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "hit",
			Actor:       normalizeName(matches[1]),
			Skill:       matches[2],
			Target:      normalizeName(matches[3]),
			Amount:      amount,
			DamageType:  "physical",
			SourceKind:  "melee",
			Special:     optionalMatch(matches, 5),
			RawLine:     rawLine,
		}
	}

	if matches := meleeMissSpecialRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "miss",
			Actor:       normalizeName(matches[1]),
			Skill:       matches[2],
			Target:      normalizeName(matches[3]),
			Special:     matches[4],
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := meleeMissRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "miss",
			Actor:       normalizeName(matches[1]),
			Skill:       matches[2],
			Target:      normalizeName(matches[3]),
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := meleeAvoidRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   normalizeOutcome(matches[5]),
			Actor:       normalizeName(matches[1]),
			Skill:       matches[2],
			Target:      normalizeName(matches[3]),
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := meleeAvoidSingularRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   normalizeOutcome(matches[5]),
			Actor:       normalizeName(matches[1]),
			Skill:       matches[2],
			Target:      normalizeName(matches[3]),
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := youAvoidRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   normalizeOutcome(matches[3]),
			Actor:       normalizeName(matches[1]),
			Skill:       matches[2],
			Target:      "You",
			SourceKind:  "melee",
			Special:     optionalMatch(matches, 4),
			RawLine:     rawLine,
		}
	}

	if matches := npcHitYouRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[2])

		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "hit",
			Actor:       normalizeName(matches[1]),
			Target:      "You",
			Amount:      amount,
			Special:     matches[3],
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := npcHitYouNormalRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[2])

		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "hit",
			Actor:       normalizeName(matches[1]),
			Target:      "You",
			Amount:      amount,
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := yourMagicalSkinRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "absorb",
			Actor:       normalizeName(matches[1]),
			Skill:       matches[2],
			Target:      "You",
			Special:     optionalMatch(matches, 3),
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := actorMagicalSkinRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "melee",
			EventType:   "absorb",
			Actor:       normalizeName(matches[1]),
			Skill:       matches[2],
			Target:      normalizeName(matches[3]),
			Special:     optionalMatch(matches, 5),
			SourceKind:  "melee",
			RawLine:     rawLine,
		}
	}

	if matches := lightningArcRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "dot_tick",
			Target:      normalizeName(matches[1]),
			AbilityName: "Lightning Bolt",
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if matches := burstOfFireRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "dot_tick",
			Target:      normalizeName(matches[1]),
			AbilityName: "Burst of Fire",
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if matches := burstOfFlameRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "dot_tick",
			Target:      normalizeName(matches[1]),
			AbilityName: "Burst of Flame",
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	return nil
}

func normalizeOutcome(outcome string) string {
	switch outcome {
	case "dodges", "dodge":
		return "dodge"
	case "parries", "parry":
		return "parry"
	case "blocks", "block":
		return "block"
	case "riposte", "ripostes":
		return "riposte"
	default:
		return outcome
	}
}
