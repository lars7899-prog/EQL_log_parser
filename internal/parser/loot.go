package parser

import "regexp"

var lootRe = regexp.MustCompile(
	`^You (?:have )?looted (.+)$`,
)

var corpseMoneyRe = regexp.MustCompile(
	`^You receive (.+?) from the corpse\.$`,
)

var corpseLootRe = regexp.MustCompile(
	`^You (?:have )?looted (.+?) from (.+?)'s corpse(?: and sold it for (.+?))?\.?$`,
)

var createdCorpseLootRe = regexp.MustCompile(
	`^You (?:have )?looted (.+?) from (.+?)'s corpse to create (.+?)\.?$`,
)

var storedCorpseLootRe = regexp.MustCompile(
	`^You (?:have )?looted (.+?) from (.+?)'s corpse and (?:stored|placed|sent) it (?:in|into|to) your ((?i:tradeskill depot|dragon'?s? hoard))!?\.?$`,
)

var oddLootRe = regexp.MustCompile(
	`^--You have looted (.+?)--$`,
)

var oddCorpseLootRe = regexp.MustCompile(
	`^--You have looted (.+?) from (.+?)'s corpse\.?--$`,
)

var offeredItemRe = regexp.MustCompile(
	`^You offered (.+?) to (.+?)\.$`,
)

var tradeCompleteRe = regexp.MustCompile(
	`^You complete the trade with (.+?)\.$`,
)

var tradeCanceledRe = regexp.MustCompile(
	`^You have cancelled the trade\.$`,
)

var playerOfferedYouItemRe = regexp.MustCompile(
	`^(.+?) has offered you (.+?)\.$`,
)

var cannotLootDeadRe = regexp.MustCompile(
	`^You cannot loot while dead\.$`,
)

var purchasedSpellRe = regexp.MustCompile(
	`^You purchased 1 Spell: (.+?) from (.+?) for (.+?)\.$`,
)

var stealFailedRe = regexp.MustCompile(
	`^--(.+?) failed to steal from (.+?)\.--$`,
)

var stealCoinRe = regexp.MustCompile(
	`^--(.+?) stole coin from (.+?)!--$`,
)

var stealItemRe = regexp.MustCompile(
	`^--(.+?) stole (.+?) from (.+?)!--$`,
)

var parcelReceivedRe = regexp.MustCompile(
	`^You have received a new parcel delivery containing (.+?) from (.+?)!$`,
)

var parcelReceiveRe = regexp.MustCompile(
	`^(.+?) hands you the (.+?) that was sent from (.+?)\.$`,
)

var merchantSaleRe = regexp.MustCompile(
	`^You receive (.+?) from (.+?) for the (.+?)\(s\)\.$`,
)

var corpseLeftItemRe = regexp.MustCompile(
	`^--(.+?) was left on (.+?)'s corpse\.--$`,
)

func parseLoot(msg string, rawLine string) *CombatEvent {
	if matches := createdCorpseLootRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "corpse_loot_created", Target: normalizeName(matches[2]), Special: matches[1], AbilityName: matches[3], SourceKind: "loot", RawLine: rawLine}
	}

	if matches := storedCorpseLootRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "corpse_loot_stored", Target: normalizeName(matches[2]), Special: matches[1], AbilityName: matches[3], SourceKind: "loot", RawLine: rawLine}
	}

	if matches := corpseLootRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "corpse_loot", Target: normalizeName(matches[2]), Special: matches[1], AbilityName: optionalMatch(matches, 3), SourceKind: "loot", RawLine: rawLine}
	}

	if matches := oddCorpseLootRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "corpse_loot", Target: normalizeName(matches[2]), Special: matches[1], SourceKind: "loot", RawLine: rawLine}
	}

	if matches := lootRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "loot", Target: matches[1], SourceKind: "loot", RawLine: rawLine}
	}

	if matches := corpseMoneyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "money", Special: matches[1], SourceKind: "loot", RawLine: rawLine}
	}

	if matches := oddLootRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "loot", Target: matches[1], SourceKind: "loot", RawLine: rawLine}
	}

	if matches := offeredItemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "trade", EventType: "offer_item", Actor: "You", Target: normalizeName(matches[2]), Special: matches[1], SourceKind: "trade", RawLine: rawLine}
	}

	if matches := tradeCompleteRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "trade", EventType: "complete", Actor: "You", Target: normalizeName(matches[1]), SourceKind: "trade", RawLine: rawLine}
	}

	if tradeCanceledRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "trade", EventType: "canceled", Actor: "You", SourceKind: "trade", RawLine: rawLine}
	}

	if matches := playerOfferedYouItemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "trade", EventType: "offered_to_you", Actor: normalizeName(matches[1]), Target: "You", Special: matches[2], SourceKind: "trade", RawLine: rawLine}
	}

	if cannotLootDeadRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "loot", EventType: "cannot_loot_dead", SourceKind: "loot", RawLine: rawLine}
	}

	if matches := purchasedSpellRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "merchant", EventType: "purchase_spell", Actor: "You", Target: normalizeName(matches[2]), AbilityName: matches[1], Special: matches[3], SourceKind: "merchant", RawLine: rawLine}
	}

	if matches := stealFailedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "steal_failed", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "loot", RawLine: rawLine}
	}

	if matches := stealCoinRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "steal_coin", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "loot", RawLine: rawLine}
	}

	if matches := stealItemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "steal_item", Actor: normalizeName(matches[1]), Target: normalizeName(matches[3]), Special: matches[2], SourceKind: "loot", RawLine: rawLine}
	}

	if matches := parcelReceivedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "parcel_received", Target: matches[1], Actor: normalizeName(matches[2]), SourceKind: "loot", RawLine: rawLine}
	}

	if matches := parcelReceiveRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "merchant",
			EventType:   "parcel_receive",
			Actor:       normalizeName(matches[1]),
			Target:      matches[2],
			Special:     "sent from " + matches[3],
			SourceKind:  "merchant",
			RawLine:     rawLine,
		}
	}

	if matches := merchantSaleRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "merchant", EventType: "sale", Actor: normalizeName(matches[2]), Target: matches[3], Special: matches[1], SourceKind: "merchant", RawLine: rawLine}
	}

	if matches := corpseLeftItemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "loot", EventType: "left_on_corpse", Target: matches[1], Actor: normalizeName(matches[2]), SourceKind: "loot", RawLine: rawLine}
	}

	return nil
}
