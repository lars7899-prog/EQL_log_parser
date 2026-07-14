package parser

import "regexp"

// System covers client/server status text and UI feedback: channel failures,
// command restrictions, tracking output, zoning messages, and similar non-combat
// lines that still need classification for full-log coverage.
var channelListRe = regexp.MustCompile(
	`^Channels: .+$`,
)

var channelErrorRe = regexp.MustCompile(
	`^(Incorrect password for channel .+|You are not currently in channel .+)$`,
)

var cantHitFromHereRe = regexp.MustCompile(
	`^You can't hit them from here\.$`,
)

var loadingRe = regexp.MustCompile(
	`^LOADING, PLEASE WAIT\.\.\.$`,
)

var systemPickzoneWaitRe = regexp.MustCompile(
	`^You must wait .+ /pickzone\. Remaining wait: \d+ seconds?\.?$`,
)

var cannotSeeTargetRe = regexp.MustCompile(
	`^You cannot see your target\.$`,
)

var spellRestrictionRe = regexp.MustCompile(
	`^This spell only works on .+\.$`,
)

var outdoorSpellOnlyRe = regexp.MustCompile(
	`^You can only cast this spell in the outdoors\.$`,
)

var mustClickAttackRe = regexp.MustCompile(
	`^You must first click on the being you wish to attack!$`,
)

var summonedRe = regexp.MustCompile(
	`^You have been summoned!$`,
)

var marketplaceUnavailableRe = regexp.MustCompile(
	`^The Marketplace is unavailable at this time\. Please try again later\.$`,
)

var welcomeRe = regexp.MustCompile(
	`^Welcome to EverQuest Legends!$`,
)

var insufficientManaRe = regexp.MustCompile(
	`^Insufficient Mana to cast this spell!$`,
)

var cantUseCommandRe = regexp.MustCompile(
	`^You can't use that command right now\.\.\.$`,
)

var cantAttackStunnedRe = regexp.MustCompile(
	`^You can't attack while stunned!$`,
)

var cantReachRe = regexp.MustCompile(
	`^You can't reach that, get closer\.$`,
)

var commandWhileDeadRe = regexp.MustCompile(
	`^You may not use that command while dead\.$`,
)

var prepareCampRe = regexp.MustCompile(
	`^It will take you about \d+ seconds to prepare your camp\.$`,
)

var motdRe = regexp.MustCompile(
	`^MESSAGE OF THE DAY: .+$`,
)

var systemwideRe = regexp.MustCompile(
	`^<SYSTEMWIDE_MESSAGE>: .+$`,
)

var playersHeaderRe = regexp.MustCompile(
	`^Players in EverQuest Legends:$`,
)

var playersCountRe = regexp.MustCompile(
	`^There (?:is|are) \d+ player[s]? in EverQuest Legends\.$`,
)

var noTellsRe = regexp.MustCompile(
	`^You have not received any tells, so you cannot reply\.$`,
)

var zoneShutdownRe = regexp.MustCompile(
	`^This zone will shut down in .+$`,
)

var separatorLineRe = regexp.MustCompile(
	`^-{5,}$`,
)

var whoListPlayerRe = regexp.MustCompile(
	`^\[\d+ .+?\] .+ ZONE: .+$`,
)

var whoListAFKPlayerRe = regexp.MustCompile(
	`^\s*AFK \[\d+ .+?\] .+ ZONE: .+\s*$`,
)

var cannotGivePetItemRe = regexp.MustCompile(
	`^You could not give item (.+?) to your pet$`,
)

var noInventoryRoomRe = regexp.MustCompile(
	`^You cannot loot this item no room in your inventory\.$`,
)

var instanceZoneMismatchRe = regexp.MustCompile(
	`^The current zone you are currently in does not match your instanced difficulty zone\..+$`,
)

var wayBlockedRe = regexp.MustCompile(
	`^The way is blocked to you\..+$`,
)

var noNameAroundRe = regexp.MustCompile(
	`^I don't see anyone by that name around here\.\.\.$`,
)

var waypointRequestedRe = regexp.MustCompile(
	`^Requested a waypoint to .+\.$`,
)

var noPlayersMatchRe = regexp.MustCompile(
	`^There are no players in EverQuest Legends that match those who filters\.$`,
)

var attackSelfRe = regexp.MustCompile(
	`^Try attacking someone other than yourself\. It's more productive\.$`,
)

var portRingRestingRe = regexp.MustCompile(
	`^You must be in a resting state to use the Port Ring\.$`,
)

var alreadyWearingRe = regexp.MustCompile(
	`^You could not equip (.+?) because you are already wearing one\.$`,
)

var liquidDistortsRe = regexp.MustCompile(
	`^Liquid distorts your view of the target, try casting your spell from a different location\.$`,
)

var expeditionCooldownRe = regexp.MustCompile(
	`^You cannot create this expedition for another .+$`,
)

var itemNotAttunedRe = regexp.MustCompile(
	`^You cannot use this item unless it is attuned\.$`,
)

var transportPromptRe = regexp.MustCompile(
	`^Do you wish to be transported by (.+?) to their location in (.+?)\?$`,
)

var raidNoExperienceRe = regexp.MustCompile(
	`^You receive no experience for defeating this creature as you are in a raid\.$`,
)

var raidNoLootRe = regexp.MustCompile(
	`^You receive no loot for defeating this creature as you are in a raid\.$`,
)

var prepareCampMoreRe = regexp.MustCompile(
	`^It will take about \d+ more seconds to prepare your camp\.$`,
)

var abandonCampRe = regexp.MustCompile(
	`^You abandon your preparations to camp\.$`,
)

var cannotPerformActionRe = regexp.MustCompile(
	`^You cannot perform that action right now\. Please try again in a moment\.$`,
)

var notOnlineRe = regexp.MustCompile(
	`^(.+?) is not online at this time\.$`,
)

var helpMenuRe = regexp.MustCompile(
	`^If you need help, click on the EQ Menu button .+$`,
)

var helpFormatRe = regexp.MustCompile(
	`^Format: /help <class> Where class is one of normal, emote, or guild$`,
)

var helpDisplayLineRe = regexp.MustCompile(
	`^(Normal|Emote|Guild|Voice|Chat) will display .+\.$`,
)

var daybreakStatusRe = regexp.MustCompile(
	`^Please check http://www\.daybreakgames\.com/status for server availability\.$`,
)

var npcQuestTextRe = regexp.MustCompile(
	`^(.+?) carefully reads over the letter before looking up at you and responding\..+$`,
)

var pathCooldownRe = regexp.MustCompile(
	`^Because you recently requested a path, you must wait another \d+ second\(s\) before you can request another path!$`,
)

var mysteriousForcesRe = regexp.MustCompile(
	`^Mysterious forces prevent you from finding your destination easily\.$`,
)

var mustStandCastRe = regexp.MustCompile(
	`^You must be standing to cast a spell\.$`,
)

var alreadyTargetAttentionRe = regexp.MustCompile(
	`^You already have your target's attention\.$`,
)

var captureAttentionRe = regexp.MustCompile(
	`^You capture (.+?)'s attention!$`,
)

var failedCaptureAttentionRe = regexp.MustCompile(
	`^You have failed to capture (.+?)'s attention\.$`,
)

var tooFarInspectRe = regexp.MustCompile(
	`^(.+?) is too far away to inspect\. Get closer\.$`,
)

var tradeInterestedRe = regexp.MustCompile(
	`^(.+?) is interested in making a trade\.$`,
)

var tradeCancelledOtherRe = regexp.MustCompile(
	`^(.+?) has cancelled the trade\.$`,
)

var targetNpcTauntRe = regexp.MustCompile(
	`^You must target an NPC to taunt first\.$`,
)

var cannotAddZoneRe = regexp.MustCompile(
	`^You can not add (.+?) since they are already part of this zone\.$`,
)

var couldNotInviteRe = regexp.MustCompile(
	`^(.+?) could not be invited to join you\.$`,
)

var lockTumblerRe = regexp.MustCompile(
	`^You place the key in the tumbler and turn it\..+$`,
)

var readingUIDRe = regexp.MustCompile(
	`^Reading UI data from .+$`,
)

var zoneCapacityRe = regexp.MustCompile(
	`^You can not add another player since you currently have the maximum number of players allowed \(\d+\) in this zone\.$`,
)

var lockedNoKeyRe = regexp.MustCompile(
	`^It's locked and you're not holding the key\.$`,
)

var cannotMemorizeAlreadyRe = regexp.MustCompile(
	`^You cannot memorize a spell you already have memorized\.$`,
)

var cannotRemoveEffectRe = regexp.MustCompile(
	`^You cannot remove this effect\.$`,
)

var considerWhomRe = regexp.MustCompile(
	`^Consider whom\?$`,
)

var mustStoppedActionRe = regexp.MustCompile(
	`^You must be completely stopped before doing this action\.$`,
)

var quicklyUnlockChestRe = regexp.MustCompile(
	`^You quickly and quietly unlock the door and push it open.+$`,
)

var cannotLeaveRaidCombatRe = regexp.MustCompile(
	`^You cannot leave this [Rr]aid instance while in combat\.$`,
)

var abilityUnavailableRe = regexp.MustCompile(
	`^(.+?) may not be used at this time\.$`,
)

var cannotCastCombatRe = regexp.MustCompile(
	`^You can not cast this spell while in combat\.$`,
)

var friendsHeaderRe = regexp.MustCompile(
	`^Friends currently on EverQuest Legends:$`,
)

var universalChatUnavailableRe = regexp.MustCompile(
	`^The Universal Chat service is temporarily unavailable\. You will automatically reconnect to it when it becomes available\.$`,
)

var invalidCommandRe = regexp.MustCompile(
	`^That is not a valid command\. Please use /help\.$`,
)

var cannotScribeStackRe = regexp.MustCompile(
	`^You cannot scribe a stack of spells, please use only one of that scroll to scribe\.$`,
)

var mustStandAttackRe = regexp.MustCompile(
	`^You must be standing to attack!$`,
)

var characterBirthdateRe = regexp.MustCompile(
	`^(.+?)'s birthdate: .+$`,
)

var characterAgeRe = regexp.MustCompile(
	`^(.+?)'s age: .+$`,
)

var totalTimePlayedRe = regexp.MustCompile(
	`^Total time playing (.+?): .+$`,
)

var sessionTimeRe = regexp.MustCompile(
	`^This session: .+$`,
)

var noExpeditionRe = regexp.MustCompile(
	`^There is no expedition currently available for you\.$`,
)

var noControlRe = regexp.MustCompile(
	`^You do not have control of yourself right now\.$`,
)

var bindLocationReturnRe = regexp.MustCompile(
	`^Returning to Bind Location\. Please wait\.\.\.$`,
)

var cannotMergeItemsRe = regexp.MustCompile(
	`^The item you are trying to add will not work, you cannot merge two different types of items\.$`,
)

var rewardGrantedRe = regexp.MustCompile(
	`^You have successfully been granted your reward for: (.+?)$`,
)

var rewardGrantUnavailableRe = regexp.MustCompile(
	`^The system is currently unable to grant your reward for: (.+?)\. Please try again later\.$`,
)

var cursorItemBlockedRe = regexp.MustCompile(
	`^You may not do this while you have an item on your cursor\.$`,
)

var trackPetsToggleRe = regexp.MustCompile(
	`^Track pets \* (ON|OFF) \*$`,
)

var trackSortRe = regexp.MustCompile(
	`^Track Sort type set to (.+?)\.$`,
)

var trackBeginRe = regexp.MustCompile(
	`^You begin tracking (.+?)\.$`,
)

var trackDirectionRe = regexp.MustCompile(
	`^(.+?) is (?:to the right|to the left|straight ahead|behind you|behind and to the right|behind and to the left|ahead and to the left|ahead and to the right)\.$`,
)

var trackLostRe = regexp.MustCompile(
	`^You have lost your tracking target\.$`,
)

var lootFilterPromptRe = regexp.MustCompile(
	`^You will no longer be prompted to confirm the removal of an item loot filter\.$`,
)

var mapFindModeLockedRe = regexp.MustCompile(
	`^Manually zooming and panning is disabled when the map is in Find mode and the "Auto-(?:Find|Zoom)" button is active\..+$`,
)

var bindAffinityFailedRe = regexp.MustCompile(
	`^You cannot seem to develop an affinity for this place\. Try a city\.$`,
)

var mustBeGroupedRe = regexp.MustCompile(
	`^You must be in a group to perform this action\.$`,
)

var mustBeGroupLeaderRe = regexp.MustCompile(
	`^You must be a group leader to perform this action\.$`,
)

var inviteOtherGroupLeaderRe = regexp.MustCompile(
	`^To invite another group into yours, please invite the leader of the other group\.$`,
)

var onlyLeaderInviteRe = regexp.MustCompile(
	`^You cannot invite someone to join your group, only your leader may do so\.$`,
)

var questItemsTogetherRe = regexp.MustCompile(
	`^You must turn in all quest items at once in order to complete this quest\.$`,
)

var bookHandsFullRe = regexp.MustCompile(
	`^You can't hold the book open with your hands full\.$`,
)

var standUprightCastRe = regexp.MustCompile(
	`^You must stand upright and still in order to cast!$`,
)

var itemOutOfChargesRe = regexp.MustCompile(
	`^Item is out of charges\.$`,
)

var personalInstanceImpossibleRe = regexp.MustCompile(
	`^It is impossible to create a personal instance of this zone type\.$`,
)

var corpseDecayRe = regexp.MustCompile(
	`^This corpse will decay in .+$`,
)

var outputFileUsageRe = regexp.MustCompile(
	`^usage: /outputfile .+$`,
)

var playerNotFoundRe = regexp.MustCompile(
	`^Player (.+?) was not found\.$`,
)

var zonePathNoActiveRe = regexp.MustCompile(
	`^The zone path window cannot be opened because there is no active path\.$`,
)

var zonePathRegeneratedRe = regexp.MustCompile(
	`^You left the active zone path, so a new path has been generated starting from (.+?) and ending in (.+?)\.$`,
)

var zonePathUnableRe = regexp.MustCompile(
	`^You left the active zone path and the zone guide is unable to generate a path from your current zone to (.+?)!$`,
)

func parseSystem(msg string, rawLine string) *CombatEvent {
	if loadingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "loading", EventType: "loading", SourceKind: "loading", RawLine: rawLine}
	}

	if systemPickzoneWaitRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "pickzone_wait", SourceKind: "system", RawLine: rawLine}
	}

	if cannotSeeTargetRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_see_target", SourceKind: "system", RawLine: rawLine}
	}

	if spellRestrictionRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "spell_restriction", SourceKind: "system", RawLine: rawLine}
	}

	if outdoorSpellOnlyRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "outdoor_spell_only", SourceKind: "system", RawLine: rawLine}
	}

	if mustClickAttackRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "must_click_attack", SourceKind: "system", RawLine: rawLine}
	}

	if summonedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "summoned", SourceKind: "system", RawLine: rawLine}
	}

	if marketplaceUnavailableRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "marketplace_unavailable", SourceKind: "system", RawLine: rawLine}
	}

	if welcomeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "welcome", SourceKind: "system", RawLine: rawLine}
	}

	if channelListRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "channel",
			EventType:   "list",
			SourceKind:  "channel",
			RawLine:     rawLine,
		}
	}

	if channelErrorRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "channel",
			EventType:   "error",
			SourceKind:  "channel",
			RawLine:     rawLine,
		}
	}

	if cantHitFromHereRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "system",
			EventType:   "cant_hit_from_here",
			SourceKind:  "system",
			RawLine:     rawLine,
		}
	}

	if insufficientManaRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "insufficient_mana", SourceKind: "system", RawLine: rawLine}
	}

	if cantUseCommandRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cant_use_command", SourceKind: "system", RawLine: rawLine}
	}

	if cantAttackStunnedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cant_attack_stunned", SourceKind: "system", RawLine: rawLine}
	}

	if cantReachRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "system",
			EventType:   "cant_reach",
			SourceKind:  "system",
			RawLine:     rawLine,
		}
	}

	if commandWhileDeadRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "command_while_dead", SourceKind: "system", RawLine: rawLine}
	}

	if prepareCampRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "prepare_camp", SourceKind: "system", RawLine: rawLine}
	}

	if motdRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "motd", SourceKind: "system", RawLine: rawLine}
	}

	if systemwideRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "systemwide_message", SourceKind: "system", RawLine: rawLine}
	}

	if playersHeaderRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "players_header", SourceKind: "system", RawLine: rawLine}
	}

	if playersCountRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "players_count", SourceKind: "system", RawLine: rawLine}
	}

	if noTellsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "no_tells", SourceKind: "system", RawLine: rawLine}
	}

	if zoneShutdownRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "zone_shutdown", SourceKind: "system", RawLine: rawLine}
	}

	if separatorLineRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "separator", SourceKind: "system", RawLine: rawLine}
	}

	if whoListPlayerRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "who_list_player", SourceKind: "system", RawLine: rawLine}
	}

	if whoListAFKPlayerRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "who_list_player", SourceKind: "system", RawLine: rawLine}
	}

	if matches := cannotGivePetItemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_give_pet_item", Target: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if noInventoryRoomRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "inventory_full", SourceKind: "system", RawLine: rawLine}
	}

	if instanceZoneMismatchRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "instance_zone_mismatch", SourceKind: "system", RawLine: rawLine}
	}

	if wayBlockedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "way_blocked", SourceKind: "system", RawLine: rawLine}
	}

	if noNameAroundRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "name_not_found", SourceKind: "system", RawLine: rawLine}
	}

	if waypointRequestedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "waypoint_requested", SourceKind: "system", RawLine: rawLine}
	}

	if noPlayersMatchRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "no_players_match", SourceKind: "system", RawLine: rawLine}
	}

	if attackSelfRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "attack_self", SourceKind: "system", RawLine: rawLine}
	}

	if portRingRestingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "port_ring_requires_resting", SourceKind: "system", RawLine: rawLine}
	}

	if matches := alreadyWearingRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "already_wearing", Target: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if liquidDistortsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "line_of_sight_distorted", SourceKind: "system", RawLine: rawLine}
	}

	if expeditionCooldownRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "expedition_cooldown", SourceKind: "system", RawLine: rawLine}
	}

	if itemNotAttunedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "item_not_attuned", SourceKind: "system", RawLine: rawLine}
	}

	if matches := transportPromptRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "transport_prompt", Actor: normalizeName(matches[1]), Target: matches[2], SourceKind: "system", RawLine: rawLine}
	}

	if raidNoExperienceRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "raid_no_experience", SourceKind: "system", RawLine: rawLine}
	}

	if raidNoLootRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "raid_no_loot", SourceKind: "system", RawLine: rawLine}
	}

	if prepareCampMoreRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "prepare_camp_more", SourceKind: "system", RawLine: rawLine}
	}

	if abandonCampRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "camp_abandoned", SourceKind: "system", RawLine: rawLine}
	}

	if cannotPerformActionRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_perform_action", SourceKind: "system", RawLine: rawLine}
	}

	if matches := notOnlineRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "not_online", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if helpMenuRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "help_menu_hint", SourceKind: "system", RawLine: rawLine}
	}

	if helpFormatRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "help_format", SourceKind: "system", RawLine: rawLine}
	}

	if matches := helpDisplayLineRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "help_display_line", Special: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if daybreakStatusRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "server_status_url", SourceKind: "system", RawLine: rawLine}
	}

	if matches := npcQuestTextRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "npc_quest_text", Actor: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if pathCooldownRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "path_cooldown", SourceKind: "system", RawLine: rawLine}
	}

	if mysteriousForcesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "path_failed", SourceKind: "system", RawLine: rawLine}
	}

	if mustStandCastRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "must_stand_cast", SourceKind: "system", RawLine: rawLine}
	}

	if alreadyTargetAttentionRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "already_target_attention", SourceKind: "system", RawLine: rawLine}
	}

	if matches := captureAttentionRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "capture_attention", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if matches := failedCaptureAttentionRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "capture_attention_failed", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if matches := tooFarInspectRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "too_far_inspect", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if matches := tradeInterestedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "trade_interested", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if matches := tradeCancelledOtherRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "trade_cancelled_other", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if targetNpcTauntRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "target_npc_taunt", SourceKind: "system", RawLine: rawLine}
	}

	if matches := cannotAddZoneRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_add_zone", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if matches := couldNotInviteRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "invite_failed", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if lockTumblerRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "lock_tumbler", SourceKind: "system", RawLine: rawLine}
	}

	if readingUIDRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "read_ui_data", SourceKind: "system", RawLine: rawLine}
	}

	if zoneCapacityRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "zone_player_limit", SourceKind: "system", RawLine: rawLine}
	}

	if lockedNoKeyRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "locked_no_key", SourceKind: "system", RawLine: rawLine}
	}

	if cannotMemorizeAlreadyRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "spell_already_memorized", SourceKind: "system", RawLine: rawLine}
	}

	if cannotRemoveEffectRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_remove_effect", SourceKind: "system", RawLine: rawLine}
	}

	if considerWhomRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "consider_whom", SourceKind: "system", RawLine: rawLine}
	}

	if mustStoppedActionRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "must_be_stopped", SourceKind: "system", RawLine: rawLine}
	}

	if quicklyUnlockChestRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "unlock_door", SourceKind: "system", RawLine: rawLine}
	}

	if cannotLeaveRaidCombatRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_leave_raid_combat", SourceKind: "system", RawLine: rawLine}
	}

	if matches := abilityUnavailableRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "ability_unavailable", AbilityName: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if cannotCastCombatRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_cast_combat", SourceKind: "system", RawLine: rawLine}
	}

	if friendsHeaderRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "friends_header", SourceKind: "system", RawLine: rawLine}
	}

	if universalChatUnavailableRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "universal_chat_unavailable", SourceKind: "system", RawLine: rawLine}
	}

	if invalidCommandRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "invalid_command", SourceKind: "system", RawLine: rawLine}
	}

	if cannotScribeStackRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_scribe_stack", SourceKind: "system", RawLine: rawLine}
	}

	if mustStandAttackRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "must_stand_attack", SourceKind: "system", RawLine: rawLine}
	}

	if matches := characterBirthdateRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "character_birthdate", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if matches := characterAgeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "character_age", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if matches := totalTimePlayedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "total_time_played", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if sessionTimeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "session_time", SourceKind: "system", RawLine: rawLine}
	}

	if noExpeditionRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "no_expedition", SourceKind: "system", RawLine: rawLine}
	}

	if noControlRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "no_control", SourceKind: "system", RawLine: rawLine}
	}

	if bindLocationReturnRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "bind_location_return", SourceKind: "system", RawLine: rawLine}
	}

	if cannotMergeItemsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cannot_merge_items", SourceKind: "system", RawLine: rawLine}
	}

	if matches := rewardGrantedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "reward_granted", Target: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if matches := rewardGrantUnavailableRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "reward_unavailable", Target: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if cursorItemBlockedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "cursor_item_blocked", SourceKind: "system", RawLine: rawLine}
	}

	if matches := trackPetsToggleRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "track_pets", Special: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if matches := trackSortRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "track_sort", Special: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if matches := trackBeginRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "track_begin", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if matches := trackDirectionRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "track_direction", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if trackLostRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "track_lost", SourceKind: "system", RawLine: rawLine}
	}

	if lootFilterPromptRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "loot_filter_remove_prompt_off", SourceKind: "system", RawLine: rawLine}
	}

	if mapFindModeLockedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "map_find_mode_locked", SourceKind: "system", RawLine: rawLine}
	}

	if bindAffinityFailedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "bind_affinity_failed", SourceKind: "system", RawLine: rawLine}
	}

	if mustBeGroupedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "requires_group", SourceKind: "system", RawLine: rawLine}
	}

	if mustBeGroupLeaderRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "requires_group_leader", SourceKind: "system", RawLine: rawLine}
	}

	if inviteOtherGroupLeaderRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "invite_other_group_leader", SourceKind: "system", RawLine: rawLine}
	}

	if onlyLeaderInviteRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "only_leader_invite", SourceKind: "system", RawLine: rawLine}
	}

	if questItemsTogetherRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "quest_items_together", SourceKind: "system", RawLine: rawLine}
	}

	if bookHandsFullRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "book_hands_full", SourceKind: "system", RawLine: rawLine}
	}

	if standUprightCastRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "stand_upright_cast", SourceKind: "system", RawLine: rawLine}
	}

	if itemOutOfChargesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "item_out_of_charges", SourceKind: "system", RawLine: rawLine}
	}

	if personalInstanceImpossibleRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "personal_instance_impossible", SourceKind: "system", RawLine: rawLine}
	}

	if corpseDecayRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "corpse_decay_timer", SourceKind: "system", RawLine: rawLine}
	}

	if outputFileUsageRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "outputfile_usage", SourceKind: "system", RawLine: rawLine}
	}

	if matches := playerNotFoundRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "player_not_found", Target: normalizeName(matches[1]), SourceKind: "system", RawLine: rawLine}
	}

	if zonePathNoActiveRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "system", EventType: "zone_path_no_active", SourceKind: "system", RawLine: rawLine}
	}

	if matches := zonePathRegeneratedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "zone_path_regenerated", Target: matches[2], Special: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if matches := zonePathUnableRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "system", EventType: "zone_path_unable", Target: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	return nil
}
