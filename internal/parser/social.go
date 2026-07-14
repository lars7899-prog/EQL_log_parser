package parser

import "regexp"

var groupInviteRe = regexp.MustCompile(
	`^(.+?) invites you to join a group\.$`,
)

var groupAcceptRe = regexp.MustCompile(
	`^You notify (.+?) that you agree to join the group\.$`,
)

var groupJoinedRe = regexp.MustCompile(
	`^You have joined the group\.$`,
)

var groupRemovedRe = regexp.MustCompile(
	`^You have been removed from the group\.$`,
)

var groupJoinInstructionRe = regexp.MustCompile(
	`^To join the group, click on the 'FOLLOW' option, or 'DECLINE' to cancel\.$`,
)

var otherJoinedGroupRe = regexp.MustCompile(
	`^(.+?) has joined the group\.$`,
)

var otherLeftGroupRe = regexp.MustCompile(
	`^(.+?) has left the group\.$`,
)

var raidAddedRe = regexp.MustCompile(
	`^(.+?) has been added to (.+?)\.$`,
)

var declinedGatherRe = regexp.MustCompile(
	`^You declined the request from (.+?) to gather party at their location\.$`,
)

var leaderChangedRe = regexp.MustCompile(
	`^(.+?) is now the leader of your group\.$`,
)

var failedTauntRe = regexp.MustCompile(
	`^(.+?) failed to taunt (.+?)\.$`,
)

var inviteGroupOtherRe = regexp.MustCompile(
	`^You invite (.+?) to join your group\.$`,
)

var cancelGroupInviteRe = regexp.MustCompile(
	`^You cancel the invitation to join (.+?)'s group\.$`,
)

var friendAddedRe = regexp.MustCompile(
	`^(.+?) is now your friend\.$`,
)

var buddyListModifiedRe = regexp.MustCompile(
	`^Buddy list modified\.$`,
)

var ignoreAddedRe = regexp.MustCompile(
	`^You have added (.+?) to your IGNORE list\.$`,
)

var ignoreListModifiedRe = regexp.MustCompile(
	`^Ignore list modified\.$`,
)

var raidInviteRe = regexp.MustCompile(
	`^(.+?) has asked you to join the raid: (.+?)\. Would you like to join\?.*$`,
)

var guildInviteSentRe = regexp.MustCompile(
	`^You have invited (.+?) to become a member of the guild\.$`,
)

var guildInviteAcceptedRe = regexp.MustCompile(
	`^(.+?) has accepted your invite to join your guild\.$`,
)

var guildPromoteRe = regexp.MustCompile(
	`^You have successfully promoted (.+?)\.$`,
)

var whistlesAtRe = regexp.MustCompile(
	`^(.+?) whistles at (.+?) appreciatively\.$`,
)

var wavesGoodbyeRe = regexp.MustCompile(
	`^(.+?) waves goodbye to (.+?)\.$`,
)

var bowsBeforeRe = regexp.MustCompile(
	`^(.+?) bows before (.+?)\.$`,
)

var cheersAtRe = regexp.MustCompile(
	`^(.+?) cheers at (.+?)\.$`,
)

var cheersRe = regexp.MustCompile(
	`^(.+?) cheers\.$`,
)

var youWaveAtRe = regexp.MustCompile(
	`^You wave at (.+?)\.$`,
)

var gigglesAtRe = regexp.MustCompile(
	`^(.+?) giggles at (.+?)\.$`,
)

var grinsEvillyAtRe = regexp.MustCompile(
	`^(.+?) grins evilly at (.+?)\.$`,
)

var nodsAtRe = regexp.MustCompile(
	`^(.+?) nods at (.+?)\.$`,
)

var clapsHappilyForRe = regexp.MustCompile(
	`^(.+?) claps happily for (.+?) - hurray!$`,
)

var emoteActionRe = regexp.MustCompile(
	`^:(.+?)\s+(.+)$`,
)

var groupMainAssistRe = regexp.MustCompile(
	`^(.+?) is now group Main Assist$`,
)

func parseSocial(msg string, rawLine string) *CombatEvent {
	if matches := groupInviteRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "group_invite", Actor: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := groupAcceptRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "group_accept", Actor: "You", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if groupJoinedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "social", EventType: "group_joined", Actor: "You", SourceKind: "social", RawLine: rawLine}
	}

	if groupRemovedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "social", EventType: "group_removed", Actor: "You", SourceKind: "social", RawLine: rawLine}
	}

	if groupJoinInstructionRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "social", EventType: "group_join_instruction", SourceKind: "social", RawLine: rawLine}
	}

	if matches := otherJoinedGroupRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "other_joined_group", Actor: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := otherLeftGroupRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "other_left_group", Actor: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := raidInviteRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "raid_invite", Actor: normalizeName(matches[1]), Target: matches[2], SourceKind: "social", RawLine: rawLine}
	}

	if matches := raidAddedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "raid_added", Actor: normalizeName(matches[1]), Target: matches[2], SourceKind: "social", RawLine: rawLine}
	}

	if matches := guildInviteSentRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "guild_invite_sent", Actor: "You", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := guildInviteAcceptedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "guild_invite_accepted", Actor: normalizeName(matches[1]), Target: "You", SourceKind: "social", RawLine: rawLine}
	}

	if matches := guildPromoteRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "guild_promote", Actor: "You", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := declinedGatherRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "gather_declined", Actor: "You", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := leaderChangedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "group_leader", Actor: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := failedTauntRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "taunt_failed", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := inviteGroupOtherRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "group_invite_sent", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := cancelGroupInviteRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "group_invite_cancelled", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := friendAddedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "friend_added", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if buddyListModifiedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "social", EventType: "buddy_list_modified", SourceKind: "social", RawLine: rawLine}
	}

	if matches := ignoreAddedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "ignore_added", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if ignoreListModifiedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "social", EventType: "ignore_list_modified", SourceKind: "social", RawLine: rawLine}
	}

	if matches := whistlesAtRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "whistle", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := wavesGoodbyeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "wave_goodbye", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := bowsBeforeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "bow", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := cheersAtRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "cheer", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := cheersRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "cheer", Actor: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := youWaveAtRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "wave", Actor: "You", Target: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := gigglesAtRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "giggle", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := grinsEvillyAtRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "grin", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := nodsAtRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "nod", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := clapsHappilyForRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "clap", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if matches := emoteActionRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "emote", Actor: normalizeName(matches[1]), Special: matches[2], SourceKind: "social", RawLine: rawLine}
	}

	if matches := groupMainAssistRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "group_main_assist", Actor: normalizeName(matches[1]), SourceKind: "social", RawLine: rawLine}
	}

	return nil
}
