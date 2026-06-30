package parser

import "regexp"

var personalDepotTakeRe = regexp.MustCompile(
	`^You have taken (.+?) from your personal depot\.$`,
)

var personalDepotDepositRe = regexp.MustCompile(
	`^You have deposited (.+?) to your personal depot\.$`,
)

var receivedFromItemRe = regexp.MustCompile(
	`^You received (.+?) from that item\.$`,
)

var itemTooBigRe = regexp.MustCompile(
	`^(.+?) cannot be moved into (.+?) because it is too big to fit\.$`,
)

var noHeldSlotRe = regexp.MustCompile(
	`^There are no open slots for the held item in your inventory\.$`,
)

var containerInContainerRe = regexp.MustCompile(
	`^(.+?) cannot be moved into (.+?) because you cannot put containers holding items in containers\.$`,
)

var itemNoTradeRe = regexp.MustCompile(
	`^(.+?) cannot be dropped, traded, or sold, because it contains an item that is No Trade\.$`,
)

var itemNoTradeSimpleRe = regexp.MustCompile(
	`^(.+?) cannot be dropped, traded, or sold because it is No Trade\.$`,
)

func parseInventory(msg string, rawLine string) *CombatEvent {
	if matches := personalDepotTakeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "inventory", EventType: "personal_depot_take", Target: matches[1], SourceKind: "inventory", RawLine: rawLine}
	}

	if matches := personalDepotDepositRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "inventory", EventType: "personal_depot_deposit", Target: matches[1], SourceKind: "inventory", RawLine: rawLine}
	}

	if matches := receivedFromItemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "inventory", EventType: "received_from_item", Target: matches[1], SourceKind: "inventory", RawLine: rawLine}
	}

	if matches := itemTooBigRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "inventory", EventType: "item_too_big", Target: matches[1], Special: matches[2], SourceKind: "inventory", RawLine: rawLine}
	}

	if noHeldSlotRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "inventory", EventType: "no_held_slot", SourceKind: "inventory", RawLine: rawLine}
	}

	if matches := containerInContainerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "inventory", EventType: "container_in_container", Target: matches[1], Special: matches[2], SourceKind: "inventory", RawLine: rawLine}
	}

	if matches := itemNoTradeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "inventory", EventType: "item_no_trade", Target: matches[1], SourceKind: "inventory", RawLine: rawLine}
	}

	if matches := itemNoTradeSimpleRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "inventory", EventType: "item_no_trade", Target: matches[1], SourceKind: "inventory", RawLine: rawLine}
	}

	return nil
}
