package parser

import "regexp"

var itemMergeSuccessRe = regexp.MustCompile(
	`^You have successfully merged two items together to create a new item: (.+)$`,
)

var itemUpgradeFailedRe = regexp.MustCompile(
	`^The item you are trying to add will not work, this mote is not sufficiently powerful to upgrade this item\.$`,
)

var itemDestroyedRe = regexp.MustCompile(
	`^You successfully destroyed (.+?)\.$`,
)

var mergeCanceledRe = regexp.MustCompile(
	`^Request to merge items canceled, both items remain unmodified\.$`,
)

var cannotFuseSelfRe = regexp.MustCompile(
	`^The item you are trying to add will not work, you cannot fuse an item to itself\.$`,
)

var requestingRecipesRe = regexp.MustCompile(
	`^Requesting favorite recipes\.\.\.$`,
)

var requestingMatchingRecipesRe = regexp.MustCompile(
	`^Requesting matching recipes\.\.\.$`,
)

var unusableCombineRe = regexp.MustCompile(
	`^The result of this combine would produce an unusable item\.$`,
)

var fashionedItemsRe = regexp.MustCompile(
	`^You have fashioned the items together to create something new: (.+?)\.$`,
)

var lackedFashionSkillRe = regexp.MustCompile(
	`^You lacked the skills to fashion (.+?)\.$`,
)

var augmentSlotMismatchRe = regexp.MustCompile(
	`^This augment does not fit in the selected slot\.$`,
)

var mergeNeedsCopyRe = regexp.MustCompile(
	`^You must place another copy of this item in the merge slot to combine\.$`,
)

var craftingContainerEmptyRe = regexp.MustCompile(
	`^You must place items in this object in order to create something new\.$`,
)

var trivialCraftingRe = regexp.MustCompile(
	`^You can no longer advance your skill from making this item\.$`,
)

var recipeMissingInventoryRe = regexp.MustCompile(
	`^Sorry, but you don't have everything you need for this recipe in your general inventory\.$`,
)

func parseCrafting(msg string, rawLine string) *CombatEvent {
	if matches := itemMergeSuccessRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "crafting",
			EventType:   "merge_success",
			Target:      matches[1],
			SourceKind:  "crafting",
			RawLine:     rawLine,
		}
	}

	if itemUpgradeFailedRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "crafting",
			EventType:   "merge_failed",
			SourceKind:  "crafting",
			RawLine:     rawLine,
		}
	}

	if matches := itemDestroyedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "crafting", EventType: "destroyed", Target: matches[1], SourceKind: "crafting", RawLine: rawLine}
	}

	if mergeCanceledRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "merge_canceled", SourceKind: "crafting", RawLine: rawLine}
	}

	if cannotFuseSelfRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "cannot_fuse_self", SourceKind: "crafting", RawLine: rawLine}
	}

	if requestingRecipesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "requesting_recipes", SourceKind: "crafting", RawLine: rawLine}
	}

	if requestingMatchingRecipesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "requesting_matching_recipes", SourceKind: "crafting", RawLine: rawLine}
	}

	if unusableCombineRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "unusable_combine", SourceKind: "crafting", RawLine: rawLine}
	}

	if matches := fashionedItemsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "crafting", EventType: "fashion_success", Target: matches[1], SourceKind: "crafting", RawLine: rawLine}
	}

	if matches := lackedFashionSkillRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "crafting", EventType: "fashion_skill_failed", Target: matches[1], SourceKind: "crafting", RawLine: rawLine}
	}

	if augmentSlotMismatchRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "augment_slot_mismatch", SourceKind: "crafting", RawLine: rawLine}
	}

	if mergeNeedsCopyRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "merge_needs_copy", SourceKind: "crafting", RawLine: rawLine}
	}

	if craftingContainerEmptyRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "container_empty", SourceKind: "crafting", RawLine: rawLine}
	}

	if trivialCraftingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "trivial", SourceKind: "crafting", RawLine: rawLine}
	}

	if recipeMissingInventoryRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "crafting", EventType: "missing_inventory", SourceKind: "crafting", RawLine: rawLine}
	}

	return nil
}
