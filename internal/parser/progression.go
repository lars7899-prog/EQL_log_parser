package parser

import "regexp"

// Progression covers permanent or account-visible changes: experience,
// achievements, skill/ability gains, learned disciplines, and kill notices.
var slainRe = regexp.MustCompile(
	`^You have slain (.+)!$`,
)

var experienceRe = regexp.MustCompile(
	`^You gain experience!(?: \((.+?)\))?$`,
)

var achievementRe = regexp.MustCompile(
	`^You have completed achievement: (.+?)$`,
)

var slainByActorRe = regexp.MustCompile(
	`^(.+?) has been slain by (.+?)!$`,
)

var partyExperienceRe = regexp.MustCompile(
	`^You gain party experience!$`,
)

var abilityImprovedRe = regexp.MustCompile(
	`^You have improved (.+?) at a cost of (\d+) ability points?\.$`,
)

var gainedAbilityRe = regexp.MustCompile(
	`^You have gained the ability to use (.+?)\.$`,
)

var levelGainRe = regexp.MustCompile(
	`^You have gained a level! Welcome to level (\d+)!$`,
)

var grantedSpellRe = regexp.MustCompile(
	`^You have been granted the following spell: (.+?)\.$`,
)

var learnedAbilityRe = regexp.MustCompile(
	`^You have learned (.+?)!$`,
)

var grantedDisciplineRe = regexp.MustCompile(
	`^You have been granted the following discipline: (.+?)\.$`,
)

var gainedQuotedAbilityRe = regexp.MustCompile(
	`^You have gained the ability "(.+?)" at a cost of (\d+) ability points\.$`,
)

var actorAchievementRe = regexp.MustCompile(
	`^(.+?) has completed achievement: (.+?)$`,
)

var partyExperiencePctRe = regexp.MustCompile(
	`^You gain party experience! \((.+?)\)$`,
)

var abilityImprovedSingularRe = regexp.MustCompile(
	`^You have improved (.+?) at a cost of (\d+) ability point\.$`,
)

func parseProgression(msg string, rawLine string) *CombatEvent {
	if matches := slainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "kill", EventType: "slain", Target: matches[1], SourceKind: "kill", RawLine: rawLine}
	}

	if matches := experienceRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "experience",
			EventType:   "gain",
			Special:     optionalMatch(matches, 1),
			SourceKind:  "experience",
			RawLine:     rawLine,
		}
	}

	if matches := achievementRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "achievement", EventType: "complete", Target: matches[1], SourceKind: "achievement", RawLine: rawLine}
	}

	if matches := slainByActorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "kill",
			EventType:   "slain",
			Actor:       normalizeName(matches[2]),
			Target:      normalizeName(matches[1]),
			SourceKind:  "kill",
			RawLine:     rawLine,
		}
	}

	if partyExperienceRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "experience",
			EventType:   "party_gain",
			SourceKind:  "experience",
			RawLine:     rawLine,
		}
	}

	if partyExperienceRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "experience", EventType: "party_gain", SourceKind: "experience", RawLine: rawLine}
	}

	if matches := abilityImprovedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "progression", EventType: "ability_improved", AbilityName: matches[1], Special: matches[2], SourceKind: "progression", RawLine: rawLine}
	}

	if matches := gainedAbilityRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "progression", EventType: "ability_gained", AbilityName: matches[1], SourceKind: "progression", RawLine: rawLine}
	}

	if matches := levelGainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "progression", EventType: "level_gain", Special: matches[1], SourceKind: "progression", RawLine: rawLine}
	}

	if matches := grantedSpellRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "progression", EventType: "spell_granted", AbilityName: matches[1], SourceKind: "progression", RawLine: rawLine}
	}

	if matches := learnedAbilityRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "progression", EventType: "ability_learned", AbilityName: matches[1], SourceKind: "progression", RawLine: rawLine}
	}

	if matches := grantedDisciplineRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "progression", EventType: "discipline_granted", AbilityName: matches[1], SourceKind: "progression", RawLine: rawLine}
	}

	if matches := gainedQuotedAbilityRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "progression", EventType: "ability_gained", AbilityName: matches[1], Special: matches[2], SourceKind: "progression", RawLine: rawLine}
	}

	if matches := actorAchievementRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "achievement", EventType: "complete", Actor: normalizeName(matches[1]), Target: matches[2], SourceKind: "achievement", RawLine: rawLine}
	}

	if matches := partyExperiencePctRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "experience", EventType: "party_gain", Special: matches[1], SourceKind: "experience", RawLine: rawLine}
	}

	if matches := abilityImprovedSingularRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "progression", EventType: "ability_improved", AbilityName: matches[1], Special: matches[2], SourceKind: "progression", RawLine: rawLine}
	}

	return nil
}
