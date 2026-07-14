package parser

import "regexp"

var npcSayRe = regexp.MustCompile(
	`^(.+?) says, '(.+)'$`,
)

var npcShoutRe = regexp.MustCompile(
	`^(.+?) shouts, '(.+)'$`,
)

var broadcastRe = regexp.MustCompile(
	`^(.+?) BROADCASTS, '(.+)'$`,
)

var tellChannelRe = regexp.MustCompile(
	`^(.+?) tells (.+?), '(.+)'$`,
)

var chatChannelNameRe = regexp.MustCompile(
	`^[^,']+:\d+$`,
)

var youSayRe = regexp.MustCompile(
	`^You say, '(.*)'$`,
)

var youGuildSayRe = regexp.MustCompile(
	`^You say to your guild, '(.*)'$`,
)

var oocSayRe = regexp.MustCompile(
	`^(.+?) says out of character, '(.+)'$`,
)

var youOOCSayRe = regexp.MustCompile(
	`^You say out of character, '(.*)'$`,
)

var groupTellRe = regexp.MustCompile(
	`^(.+?) tells the group, '(.*)'$`,
)

var npcToldYouRe = regexp.MustCompile(
	`^(.+?) told you, '(.+)'$`,
)

var anonymousChatRe = regexp.MustCompile(
	`^\[ANONYMOUS\] (.+)$`,
)

var npcSpeaksToYouRe = regexp.MustCompile(
	`^(.+?) speaks to you, '(.+)'$`,
)

var youToldRe = regexp.MustCompile(
	`^You told (.+?), '(.*)'$`,
)

var youToldNoCommaRe = regexp.MustCompile(
	`^You told (.+?) '(.*)'$`,
)

var youTellRe = regexp.MustCompile(
	`^You tell (.+?), '(.*)'$`,
)

func parseChat(msg string, rawLine string) *CombatEvent {
	if matches := npcSayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "say", Actor: normalizeName(matches[1]), SourceKind: "chat", RawLine: rawLine}
	}

	if matches := npcShoutRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "shout", Actor: normalizeName(matches[1]), SourceKind: "chat", RawLine: rawLine}
	}

	if matches := broadcastRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "broadcast", Actor: normalizeName(matches[1]), SourceKind: "chat", RawLine: rawLine}
	}

	if matches := tellChannelRe.FindStringSubmatch(msg); matches != nil {
		if isChatChannelArtifact(matches[2]) {
			return &CombatEvent{EventFamily: "chat", EventType: "channel", Actor: normalizeName(matches[1]), Special: matches[2], SourceKind: "chat", RawLine: rawLine}
		}
		return &CombatEvent{EventFamily: "chat", EventType: "tell", Actor: normalizeName(matches[1]), Target: matches[2], SourceKind: "chat", RawLine: rawLine}
	}

	if matches := youSayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "say", Actor: "You", SourceKind: "chat", RawLine: rawLine}
	}

	if matches := youGuildSayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "guild", Actor: "You", SourceKind: "chat", RawLine: rawLine}
	}

	if matches := youOOCSayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "ooc", Actor: "You", SourceKind: "chat", RawLine: rawLine}
	}

	if matches := groupTellRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "group", Actor: normalizeName(matches[1]), SourceKind: "chat", RawLine: rawLine}
	}

	if matches := youTellRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "tell", Actor: "You", Target: matches[1], SourceKind: "chat", RawLine: rawLine}
	}

	if matches := youToldRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "tell", Actor: "You", Target: matches[1], SourceKind: "chat", RawLine: rawLine}
	}

	if matches := youToldNoCommaRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "tell", Actor: "You", Target: matches[1], SourceKind: "chat", RawLine: rawLine}
	}

	if matches := oocSayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "chat",
			EventType:   "ooc",
			Actor:       normalizeName(matches[1]),
			SourceKind:  "chat",
			RawLine:     rawLine,
		}
	}

	if matches := npcToldYouRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "tell", Actor: normalizeName(matches[1]), Target: "You", SourceKind: "chat", RawLine: rawLine}
	}

	if matches := anonymousChatRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "anonymous", Actor: normalizeName(matches[1]), SourceKind: "chat", RawLine: rawLine}
	}

	if matches := npcSpeaksToYouRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "speaks_to_you", Actor: normalizeName(matches[1]), Target: "You", SourceKind: "chat", RawLine: rawLine}
	}

	return nil
}
