package parser

import "strings"

// ParseCombatLine classifies one raw EQ log line. Exact subsystem parsers do
// most of the work; the early residual checks cover high-volume messages that
// have appeared with hidden or malformed characters in real logs.
func ParseCombatLine(rawLine string) *CombatEvent {
	if event := parseResidualRawLine(rawLine); event != nil {
		return event
	}

	msg := StripTimestamp(rawLine)

	// These high-confidence substring checks are intentionally narrow. They keep
	// coverage stable for messages that have shown up with small formatting
	// variations while leaving normal regex parsers responsible for broad cases.
	if strings.Contains(msg, "/pickzone") && strings.Contains(msg, "Remaining wait") {
		return &CombatEvent{EventFamily: "system", EventType: "pickzone_wait", SourceKind: "system", RawLine: rawLine}
	}
	if strings.Contains(msg, " has asked you to join the raid: ") && strings.Contains(msg, "Would you like to join?") {
		return &CombatEvent{EventFamily: "social", EventType: "raid_invite", SourceKind: "social", RawLine: rawLine}
	}
	if strings.HasPrefix(msg, "Suddenly paranoid, you look at each of your party members.") {
		return &CombatEvent{EventFamily: "effect", EventType: "paranoia", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}
	if strings.Contains(msg, "Suddenly paranoid, you look at each of your party members.") {
		return &CombatEvent{EventFamily: "effect", EventType: "paranoia", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}
	if strings.HasPrefix(msg, "The Universal Chat service is temporarily unavailable.") {
		return &CombatEvent{EventFamily: "system", EventType: "universal_chat_unavailable", SourceKind: "system", RawLine: rawLine}
	}
	if msg == "That is not a valid command. Please use /help." {
		return &CombatEvent{EventFamily: "system", EventType: "invalid_command", SourceKind: "system", RawLine: rawLine}
	}
	if strings.Contains(msg, "That is not a valid command. Please use /help.") {
		return &CombatEvent{EventFamily: "system", EventType: "invalid_command", SourceKind: "system", RawLine: rawLine}
	}
	if strings.HasSuffix(msg, " is too far away to inspect. Get closer.") {
		return &CombatEvent{EventFamily: "system", EventType: "too_far_inspect", SourceKind: "system", RawLine: rawLine}
	}
	if strings.Contains(msg, " speaks to you. '") {
		return &CombatEvent{EventFamily: "chat", EventType: "speaks_to_you", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.Contains(msg, " scowls at you. '") {
		return &CombatEvent{EventFamily: "chat", EventType: "scowls_quote", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.Contains(msg, " chants twisted words of hatred. '") {
		return &CombatEvent{EventFamily: "chat", EventType: "chants_hatred", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.HasPrefix(msg, "The system is currently unable to grant your reward for: ") {
		return &CombatEvent{EventFamily: "system", EventType: "reward_unavailable", SourceKind: "system", RawLine: rawLine}
	}
	if strings.HasPrefix(msg, "You need to wait ") && strings.Contains(msg, " before you can Mend again.") {
		return &CombatEvent{EventFamily: "ability", EventType: "mend_cooldown", AbilityName: "Mend", SourceKind: "ability", RawLine: rawLine}
	}
	if strings.HasPrefix(msg, "The ability ") && strings.HasSuffix(msg, " is not available to your class!") {
		return &CombatEvent{EventFamily: "ability", EventType: "class_unavailable", SourceKind: "ability", RawLine: rawLine}
	}

	// Parser order matters. Combat/damage patterns stay ahead of broad prose
	// buckets like effects, system, and flavor so generic text does not steal
	// structured combat events.
	parsers := []func(string, string) *CombatEvent{
		parseMelee,
		parseSpell,
		parseDamage,
		parseEnvironment,
		parseHealing,
		parseCasting,
		parseChat,
		parseLoot,
		parseInventory,
		parseProgression,
		parseCrafting,
		parseTargeting,
		parseAbilities,
		parseSocial,
		parseZone,
		parseEffects,
		parseStatus,
		parseSystem,
		parseFlavor,
	}

	for _, parser := range parsers {
		if event := parser(msg, rawLine); event != nil {
			return event
		}
	}

	return nil
}

// parseResidualRawLine is the "break glass" path for visually normal lines
// that still miss after timestamp stripping. It checks the full raw line and a
// compacted form so embedded Unicode formatting characters cannot strand known
// messages in UnknownExamples.
func parseResidualRawLine(rawLine string) *CombatEvent {
	line := normalizeLogText(rawLine)
	compact := compactLogText(line)

	if strings.Contains(line, "Suddenly paranoid, you look at each of your party members.") {
		return &CombatEvent{EventFamily: "effect", EventType: "paranoia", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}
	if strings.Contains(compact, "suddenlyparanoidyoulookateachofyourpartymembers") {
		return &CombatEvent{EventFamily: "effect", EventType: "paranoia", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}
	if strings.Contains(line, "That is not a valid command. Please use /help.") {
		return &CombatEvent{EventFamily: "system", EventType: "invalid_command", SourceKind: "system", RawLine: rawLine}
	}
	if strings.Contains(compact, "thatisnotavalidcommandpleaseusehelp") {
		return &CombatEvent{EventFamily: "system", EventType: "invalid_command", SourceKind: "system", RawLine: rawLine}
	}
	if strings.Contains(line, " is too far away to inspect. Get closer.") {
		return &CombatEvent{EventFamily: "system", EventType: "too_far_inspect", SourceKind: "system", RawLine: rawLine}
	}
	if strings.Contains(compact, "istoofarawaytoinspectgetcloser") {
		return &CombatEvent{EventFamily: "system", EventType: "too_far_inspect", SourceKind: "system", RawLine: rawLine}
	}
	if strings.Contains(line, " speaks to you. '") {
		return &CombatEvent{EventFamily: "chat", EventType: "speaks_to_you", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.Contains(compact, "speakstoyou") && strings.Contains(compact, "guildmaster") {
		return &CombatEvent{EventFamily: "chat", EventType: "speaks_to_you", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.Contains(line, " scowls at you. '") {
		return &CombatEvent{EventFamily: "chat", EventType: "scowls_quote", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.Contains(compact, "scowlsatyou") && strings.Contains(compact, "training") {
		return &CombatEvent{EventFamily: "chat", EventType: "scowls_quote", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.Contains(line, " chants twisted words of hatred. '") {
		return &CombatEvent{EventFamily: "chat", EventType: "chants_hatred", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.Contains(compact, "chantstwistedwordsofhatred") {
		return &CombatEvent{EventFamily: "chat", EventType: "chants_hatred", SourceKind: "chat", RawLine: rawLine}
	}
	if strings.Contains(line, "Glug, glug, glug... You take a swig of ") {
		return &CombatEvent{EventFamily: "flavor", EventType: "drink", Actor: "You", SourceKind: "flavor", RawLine: rawLine}
	}
	if strings.Contains(compact, "glugglugglugyoutakeaswigof") {
		return &CombatEvent{EventFamily: "flavor", EventType: "drink", Actor: "You", SourceKind: "flavor", RawLine: rawLine}
	}

	return nil
}
