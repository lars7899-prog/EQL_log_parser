package parser

import "regexp"

var targetDifficultyRe = regexp.MustCompile(
	`^(.+?) scowls at you, ready to attack -- looks like it would wipe the floor with you! \(Lvl: (\d+)\)$`,
)

var armyToDefeatTargetRe = regexp.MustCompile(
	`^This creature would take an army to defeat!$`,
)

var targetedCorpseRe = regexp.MustCompile(
	`^Targeted \(Corpse\): (.+)$`,
)

var standCloseLootRe = regexp.MustCompile(
	`^Stand close to and right click on the Corpse to try looting it\.$`,
)

var targetedPlayerRe = regexp.MustCompile(
	`^Targeted \(Player\): (.+)$`,
)

var inspectPlayerRe = regexp.MustCompile(
	`^Stand close to and right click on the Player to inspect .+$`,
)

var targetedMerchantRe = regexp.MustCompile(
	`^Targeted \(Merchant\): (.+)$`,
)

var inspectMerchantRe = regexp.MustCompile(
	`^Stand close to and right click on the Merchant to begin a transaction\.$`,
)

var targetDifficultyGenericRe = regexp.MustCompile(
	`^(.+?) (?:scowls at you, ready to attack|looks upon you warmly) -- (.+?) \(Lvl: (\d+)\)$`,
)

var considerableEffortRe = regexp.MustCompile(
	`^This creature would take considerable effort to defeat!$`,
)

var targetRegardsRe = regexp.MustCompile(
	`^(.+?) regards you (.+?) -- (.+?) \(Lvl: (\d+)\)$`,
)

var targetedBankerRe = regexp.MustCompile(
	`^Targeted \(Banker\): (.+)$`,
)

var targetedNPCRe = regexp.MustCompile(
	`^Targeted \(NPC\): (.+)$`,
)

var attackNPCHintRe = regexp.MustCompile(
	`^Stand close to and right click on the NPC to attack (?:him|her|it)\.$`,
)

var inspectBankerRe = regexp.MustCompile(
	`^Stand close to and right click on the Banker to open the bank window\.$`,
)

var targetGlowersRe = regexp.MustCompile(
	`^(.+?) glowers at you dubiously -- (.+?) \(Lvl: (\d+)\)$`,
)

var targetedTrainerRe = regexp.MustCompile(
	`^Targeted \((.+? GM)\): (.+)$`,
)

var trainerHintRe = regexp.MustCompile(
	`^Stand close to and right click on the (.+? GM) to train your skills\.$`,
)

var inspectPlayerConsiderRe = regexp.MustCompile(
	`^Stand close to and right click on the Player to consider and inspect it\. Use the /toggleinspect command to enable or disable right-click inspecting\.$`,
)

var targetGlaresThreatRe = regexp.MustCompile(
	`^(.+?) glares at you threateningly -- (.+?) \(Lvl: (\d+)\)$`,
)

var targetJudgesRe = regexp.MustCompile(
	`^(.+?) judges you amiably -- (.+?) \(Lvl: (\d+)\)$`,
)

var targetLooksWayRe = regexp.MustCompile(
	`^(.+?) looks your way apprehensively -- (.+?) \(Lvl: (\d+)\)$`,
)

var targetedGenericRe = regexp.MustCompile(
	`^Targeted \((.+?)\)$`,
)

var standAtopHelmRe = regexp.MustCompile(
	`^Stand atop of and right click on the (.+?) to take control of the helm\.$`,
)

func parseTargeting(msg string, rawLine string) *CombatEvent {
	if matches := targetDifficultyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "targeting",
			EventType:   "difficulty",
			Target:      normalizeName(matches[1]),
			Special:     targetingDifficulty("looks like it would wipe the floor with you!", matches[2]),
			SourceKind:  "targeting",
			RawLine:     rawLine,
		}
	}

	if armyToDefeatTargetRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "targeting",
			EventType:   "raid_required",
			SourceKind:  "targeting",
			RawLine:     rawLine,
		}
	}

	if matches := targetedCorpseRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "targeting",
			EventType:   "corpse",
			Target:      matches[1],
			SourceKind:  "targeting",
			RawLine:     rawLine,
		}
	}

	if standCloseLootRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "targeting",
			EventType:   "loot_hint",
			SourceKind:  "targeting",
			RawLine:     rawLine,
		}
	}

	if matches := targetedPlayerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "targeting",
			EventType:   "player",
			Target:      normalizeName(matches[1]),
			SourceKind:  "targeting",
			RawLine:     rawLine,
		}
	}

	if inspectPlayerRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "targeting",
			EventType:   "inspect_hint",
			SourceKind:  "targeting",
			RawLine:     rawLine,
		}
	}

	if matches := targetedMerchantRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "merchant", Target: normalizeName(matches[1]), SourceKind: "targeting", RawLine: rawLine}
	}

	if inspectMerchantRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "targeting", EventType: "merchant_hint", SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetDifficultyGenericRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "difficulty", Target: normalizeName(matches[1]), Special: targetingDifficulty(matches[2], matches[3]), SourceKind: "targeting", RawLine: rawLine}
	}

	if considerableEffortRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "targeting", EventType: "considerable_effort", SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetRegardsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "difficulty", Target: normalizeName(matches[1]), Special: targetingDifficulty(matches[3], matches[4]), SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetedBankerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "banker", Target: normalizeName(matches[1]), SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetedNPCRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "npc", Target: normalizeName(matches[1]), SourceKind: "targeting", RawLine: rawLine}
	}

	if attackNPCHintRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "targeting", EventType: "npc_attack_hint", SourceKind: "targeting", RawLine: rawLine}
	}

	if inspectBankerRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "targeting", EventType: "banker_hint", SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetGlowersRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "difficulty", Target: normalizeName(matches[1]), Special: targetingDifficulty(matches[2], matches[3]), SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetedTrainerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "trainer", Target: normalizeName(matches[2]), Special: matches[1], SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := trainerHintRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "trainer_hint", Special: matches[1], SourceKind: "targeting", RawLine: rawLine}
	}

	if inspectPlayerConsiderRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "targeting", EventType: "inspect_player_hint", SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetGlaresThreatRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "difficulty", Target: normalizeName(matches[1]), Special: targetingDifficulty(matches[2], matches[3]), SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetJudgesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "difficulty", Target: normalizeName(matches[1]), Special: targetingDifficulty(matches[2], matches[3]), SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetLooksWayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "difficulty", Target: normalizeName(matches[1]), Special: targetingDifficulty(matches[2], matches[3]), SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := targetedGenericRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "generic", Target: normalizeName(matches[1]), SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := standAtopHelmRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "helm_hint", Target: normalizeName(matches[1]), SourceKind: "targeting", RawLine: rawLine}
	}

	return nil
}

func targetingDifficulty(description string, level string) string {
	if description == "" {
		return level
	}
	if level == "" {
		return description
	}
	return description + " (Lvl: " + level + ")"
}
