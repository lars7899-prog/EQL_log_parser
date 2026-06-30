package parser

import (
	"regexp"
	"strconv"
)

var youFeelRe = regexp.MustCompile(`^You feel (.+?)\.?$`)
var youAreRe = regexp.MustCompile(`^You are (.+?)\.?$`)
var youHaveBecomeBetterRe = regexp.MustCompile(`^You have become better at (.+?) \((\d+)\)$`)
var yourStatusRe = regexp.MustCompile(`^Your (.+?)\.?$`)
var loggingOnRe = regexp.MustCompile(`^Logging to '.+?' is now \*ON\*\.$`)

var berserkOnRe = regexp.MustCompile(`^(.+?) goes into a berserker frenzy!$`)
var berserkOffRe = regexp.MustCompile(`^(.+?) is no longer berserk\.$`)

var offensiveStanceRe = regexp.MustCompile(`^You assume an offensive stance\.$`)
var defensiveStanceRe = regexp.MustCompile(`^You assume a defensive stance\.$`)
var changeStanceRe = regexp.MustCompile(`^You change your stance\.$`)
var beginChangeStanceRe = regexp.MustCompile(`^You begin to change your stance\.$`)
var stanceRe = regexp.MustCompile(`^You assume an? (.+?) stance\.$`)

var noLongerFeelRe = regexp.MustCompile(`^You no longer feel (.+?)\.$`)
var knockedOutRe = regexp.MustCompile(`^You have been knocked unconscious!$`)
var slainByRe = regexp.MustCompile(`^You have been slain by (.+?)!$`)
var safePointRe = regexp.MustCompile(`^Returning to Zone Safe Point\. Please wait\.\.\.$`)

var beginHideRe = regexp.MustCompile(`^You begin to hide\.\.\.$`)
var hiddenRe = regexp.MustCompile(`^You have hidden yourself from view\.$`)
var stopHidingRe = regexp.MustCompile(`^You stop hiding\.$`)
var movedNoLongerHiddenRe = regexp.MustCompile(`^You have moved and are no longer hidden!$`)
var failedHideRe = regexp.MustCompile(`^You failed to hide yourself\.$`)

var sneakRe = regexp.MustCompile(`^You begin to sneak\.\.\.$`)
var stopSneakRe = regexp.MustCompile(`^You stop sneaking\.$`)
var sneakWhileAttackingRe = regexp.MustCompile(`^You can't start sneaking while attacking\.$`)

var stunnedCastRe = regexp.MustCompile(`^You can't cast spells while stunned!$`)
var overcomeStunRe = regexp.MustCompile(`^You overcome the stun!$`)
var cantCastInvulnerableRe = regexp.MustCompile(`^You can't cast spells while invulnerable!$`)

var laceratedRe = regexp.MustCompile(`^You have been lacerated\.$`)
var laceratedByRe = regexp.MustCompile(`^You have been lacerated by (.+?)\.$`)
var diseasedRe = regexp.MustCompile(`^You have been diseased\.$`)
var diseasedActorRe = regexp.MustCompile(`^(.+?) has been diseased\.$`)
var poisonedRe = regexp.MustCompile(`^You have been poisoned\.$`)

var speedBackUpRe = regexp.MustCompile(`^You speed back up\.$`)
var canBreatheAgainRe = regexp.MustCompile(`^You can breathe again\.$`)

var loseControlRe = regexp.MustCompile(`^You lose control of yourself\.$`)
var loseControlBangRe = regexp.MustCompile(`^You lose control of yourself!$`)
var controlSelfAgainRe = regexp.MustCompile(`^You have control of yourself again\.$`)

var noTargetRe = regexp.MustCompile(`^You no longer have a target\.$`)
var suspectSeeYouRe = regexp.MustCompile(`^You suspect that this being can see you\.$`)

var escapeCombatRe = regexp.MustCompile(`^You escape from combat\.$`)
var vanishRe = regexp.MustCompile(`^You vanish completely\.$`)
var appearRe = regexp.MustCompile(`^You appear\.$`)
var becomeVisibleRe = regexp.MustCompile(`^You become visible\.$`)
var returnNormalRe = regexp.MustCompile(`^You return to normal\.$`)
var succumbFrostRe = regexp.MustCompile(`^You succumb to the lure of frost\.$`)
var bindFeetRe = regexp.MustCompile(`^(.+?) bind your feet to the ground\.$`)

var runeAbsorbGainRe = regexp.MustCompile(`^You gain a rune for (\d+) points of absorption\.$`)
var escapeCombatEvadeRe = regexp.MustCompile(
	`^You escape from combat and evade your opponents\.$`,
)
var failedEscapeCombatEvadeRe = regexp.MustCompile(
	`^You failed to escape from combat but you evade some of your opponents\.$`,
)
var failedEscapeAllRe = regexp.MustCompile(
	`^You failed to escape from all of your opponents!$`,
)
var evadeRampageRe = regexp.MustCompile(
	`^You evade your attackers' rampage attacks!$`,
)
var charmedRe = regexp.MustCompile(
	`^(.+?) has been charmed\.$`,
)

var youEntrancedRe = regexp.MustCompile(
	`^You have been entranced\.$`,
)

var actorSpellResistedRe = regexp.MustCompile(
	`^(.+?) resisted (.+?)'?s (.+?)!$`,
)

var dispelledRe = regexp.MustCompile(
	`^(.+?) feels a bit dispelled\.$`,
)

var cannotBeCharmedRe = regexp.MustCompile(
	`^This NPC cannot be charmed\.$`,
)

var tooManyPetsRe = regexp.MustCompile(
	`^You cannot have more than one pet at a time\.$`,
)

var avoidStunRe = regexp.MustCompile(
	`^You avoid the stunning blow\.$`,
)

var purchasedItemRe = regexp.MustCompile(
	`^You purchased (\d+) (.+?) from (.+?) for (.*)\.$`,
)

var diedRe = regexp.MustCompile(
	`^(.+?) died\.$`,
)

var goesBerserkRe = regexp.MustCompile(
	`^(.+?) goes berserk\.$`,
)

var youGoBerserkRe = regexp.MustCompile(
	`^You go berserk\.$`,
)

var blockedEffectRe = regexp.MustCompile(
	`^You have attempted to cast (.+?) on (.+?) but the effect is currently blocked\.$`,
)

func parseStatus(msg string, rawLine string) *CombatEvent {
	if matches := youHaveBecomeBetterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "skill_up", AbilityName: matches[1], Special: matches[2], SourceKind: "status", RawLine: rawLine}
	}

	if loggingOnRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "logging_on", SourceKind: "status", RawLine: rawLine}
	}

	if matches := berserkOnRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "berserk_on", Actor: normalizeName(matches[1]), SourceKind: "status", RawLine: rawLine}
	}

	if matches := berserkOffRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "berserk_off", Actor: normalizeName(matches[1]), SourceKind: "status", RawLine: rawLine}
	}

	if offensiveStanceRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "offensive_stance", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if defensiveStanceRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "defensive_stance", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if changeStanceRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "change_stance", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := noLongerFeelRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "fade", AbilityName: matches[1], SourceKind: "status", RawLine: rawLine}
	}

	if knockedOutRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "unconscious", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := slainByRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "death", Actor: "You", Target: normalizeName(matches[1]), SourceKind: "status", RawLine: rawLine}
	}

	if safePointRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "safe_point_return", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if beginHideRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "hide_begin", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if hiddenRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "hidden", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if stopHidingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "hide_stop", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if movedNoLongerHiddenRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "hidden_broken_move", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if failedHideRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "hide_failed", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if sneakRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "sneak_begin", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if stopSneakRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "sneak_stop", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if sneakWhileAttackingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "sneak_while_attacking", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if stunnedCastRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "stunned_cannot_cast", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if overcomeStunRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "stun_overcome", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if cantCastInvulnerableRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "cant_cast_invulnerable", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if laceratedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "lacerated", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := laceratedByRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "lacerated", Actor: "You", DamageType: matches[1], SourceKind: "status", RawLine: rawLine}
	}

	if diseasedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "diseased", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := diseasedActorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "diseased", Target: normalizeName(matches[1]), SourceKind: "status", RawLine: rawLine}
	}

	if poisonedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "poisoned", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if speedBackUpRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "speed_back_up", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if canBreatheAgainRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "can_breathe_again", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if loseControlRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "charmed", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if loseControlBangRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "lose_control", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if controlSelfAgainRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "control_self_again", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if noTargetRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "no_target", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if beginChangeStanceRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "stance_change_begin", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := stanceRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "stance", Actor: "You", Special: matches[1], SourceKind: "status", RawLine: rawLine}
	}

	if suspectSeeYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "can_see_you", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if escapeCombatRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "escape_combat", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if vanishRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "vanish", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if appearRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "appear", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if becomeVisibleRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "visible", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if returnNormalRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "normal", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if succumbFrostRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "succumb_frost", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := bindFeetRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "rooted", Actor: "You", AbilityName: matches[1], SourceKind: "status", RawLine: rawLine}
	}

	if matches := runeAbsorbGainRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[1])
		return &CombatEvent{EventFamily: "status", EventType: "rune_absorb", Actor: "You", Amount: amount, SourceKind: "status", RawLine: rawLine}
	}

	if escapeCombatEvadeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "escape_combat", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if failedEscapeCombatEvadeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "escape_combat_partial", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if failedEscapeAllRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "escape_combat_failed", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if evadeRampageRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "evade_rampage", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := charmedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "status",
			EventType:   "charmed",
			Actor:       normalizeName(matches[1]),
			SourceKind:  "status",
			RawLine:     rawLine,
		}
	}

	if youEntrancedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "entranced", Target: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := actorSpellResistedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "spell",
			EventType:   "resist",
			Actor:       normalizeName(matches[2]),
			Target:      normalizeName(matches[1]),
			AbilityName: matches[3],
			SourceKind:  "spell",
			RawLine:     rawLine,
		}
	}

	if matches := dispelledRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "status",
			EventType:   "dispelled",
			Actor:       normalizeName(matches[1]),
			SourceKind:  "status",
			RawLine:     rawLine,
		}
	}

	if cannotBeCharmedRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "status",
			EventType:   "charm_immune",
			Actor:       "Unknown",
			SourceKind:  "status",
			RawLine:     rawLine,
		}
	}

	if tooManyPetsRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "status",
			EventType:   "pet_limit",
			Actor:       "You",
			SourceKind:  "status",
			RawLine:     rawLine,
		}
	}

	if avoidStunRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "status",
			EventType:   "stun_avoided",
			Actor:       "You",
			SourceKind:  "status",
			RawLine:     rawLine,
		}
	}

	if matches := purchasedItemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "merchant",
			EventType:   "purchase",
			Actor:       "You",
			Target:      normalizeName(matches[3]),
			AbilityName: matches[2],
			SourceKind:  "merchant",
			RawLine:     rawLine,
		}
	}

	if matches := diedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "death", Target: normalizeName(matches[1]), SourceKind: "status", RawLine: rawLine}
	}

	if matches := goesBerserkRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "berserk_on", Actor: normalizeName(matches[1]), SourceKind: "status", RawLine: rawLine}
	}

	if youGoBerserkRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "berserk_on", Actor: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := blockedEffectRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "effect_blocked", Actor: "You", Target: normalizeName(matches[2]), AbilityName: matches[1], SourceKind: "status", RawLine: rawLine}
	}

	if matches := youFeelRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "you_feel", AbilityName: matches[1], SourceKind: "status", RawLine: rawLine}
	}

	if matches := youAreRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "you_are", AbilityName: matches[1], SourceKind: "status", RawLine: rawLine}
	}

	if matches := yourStatusRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "status", EventType: "your_status", AbilityName: matches[1], SourceKind: "status", RawLine: rawLine}
	}

	return nil
}
