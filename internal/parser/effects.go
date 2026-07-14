package parser

import (
	"regexp"
	"strconv"
	"strings"
)

// Effects is intentionally broad: EverQuest reports many buff, debuff, proc,
// environmental, and flavor messages as prose rather than structured combat
// lines. Keep specific/high-signal regexes above generic prose patterns.
var divineRetributionRe = regexp.MustCompile(
	`^(.+?) is struck by divine retribution\.$`,
)

var autoAttackRe = regexp.MustCompile(
	`^Auto attack (?:is )?(on|off)\.$`,
)

var activateRe = regexp.MustCompile(
	`^You activate (.+?)\.$`,
)

var coatWeaponInRe = regexp.MustCompile(
	`^You coat your blades in (.+?)\.$`,
)

var coatWeaponWithRe = regexp.MustCompile(
	`^You coat your blades with (.+?)\.$`,
)

var bleedProfuselyRe = regexp.MustCompile(
	`^(.+?) begins to bleed profusely!$`,
)

var protectedByRe = regexp.MustCompile(
	`^(.+?) is protected by (.+?)\.$`,
)

var hasBeenProtectedByRe = regexp.MustCompile(
	`^(.+?) has been protected by (.+?)\.$`,
)

var youHaveBeenProtectedByRe = regexp.MustCompile(
	`^You have been protected by (.+?)\.$`,
)

var genericFadeRe = regexp.MustCompile(
	`^(.+?) fades\.$`,
)

var staggerRe = regexp.MustCompile(
	`^(.+?) staggers\.$`,
)

var struckDownByWrathRe = regexp.MustCompile(
	`^(.+?) has been struck down by wrath\.$`,
)

var genericLooksRe = regexp.MustCompile(`^(.+?) looks (.+?)\.$`)
var genericRagesRe = regexp.MustCompile(`^(.+?) rages\.$`)
var genericAuraRe = regexp.MustCompile(`^(.+?) has been surrounded in .+ aura\.$`)
var genericVoiceBoomsRe = regexp.MustCompile(`^(.+?)'s voice booms\.$`)
var livingShieldRe = regexp.MustCompile(
	`^(.+?) begins to use (.+?) as a living shield!$`,
)

var forceKnockbackRe = regexp.MustCompile(
	`^A massive force knocks you backwards\.$`,
)

var bonesAblazeRe = regexp.MustCompile(
	`^You shriek as your bones are ablaze\.$`,
)

var radiateDivineStrengthRe = regexp.MustCompile(
	`^(.+?) begins to radiate with divine strength\.$`,
)

var cloakShimmerRe = regexp.MustCompile(
	`^(.+?) is cloaked in a shimmer of glowing symbols\.$`,
)

var favorGodsRe = regexp.MustCompile(
	`^(.+?) feels the favor of the gods upon (.+?)\.$`,
)

var handsGlowRe = regexp.MustCompile(
	`^(.+?)'s hands (?:begin to glow|glow golden|begin to glow with divine might)\.$`,
)

var auraGrowsColdRe = regexp.MustCompile(
	`^(.+?)'s aura grows cold\.$`,
)

var handAuraRe = regexp.MustCompile(
	`^(.+?)'s hand is covered with (.+?)\.$`,
)

var thunderboltStrikeRe = regexp.MustCompile(
	`^(.+?) has been struck by a thunderbolt\.$`,
)

var youStruckByForceRe = regexp.MustCompile(
	`^You have been struck by the force of (.+?)\.$`,
)

var stunnedByGustRe = regexp.MustCompile(
	`^(.+?) has been stunned by a gust of air\.$`,
)

var disarmedRe = regexp.MustCompile(
	`^(.+?) was disarmed!$`,
)

var spellFizzlesRe = regexp.MustCompile(
	`^(.+?) spell fizzles!$`,
)

var wrathGodsRe = regexp.MustCompile(
	`^You have been struck by the wrath of the gods\.$`,
)

var feelsMuchBetterRe = regexp.MustCompile(
	`^(.+?) feels much better\.$`,
)

var sporesExpireRe = regexp.MustCompile(
	`^The spores expire\.$`,
)

var poisonSkinRe = regexp.MustCompile(
	`^A blast of Poison eats at your skin\.$`,
)

var envelopedByFlameRe = regexp.MustCompile(
	`^(.+?) is enveloped by flame\.$`,
)

var stoneFormRe = regexp.MustCompile(
	`^Stone begins to form around your body\.$`,
)

var elementalStormDepartsRe = regexp.MustCompile(
	`^The elemental storm departs\.$`,
)

var protectedCastRe = regexp.MustCompile(
	`^(.+?) tries to cast a spell on you, but you are protected\.$`,
)

var sparkleSkinRe = regexp.MustCompile(
	`^(.+?)'s skin sparkles like a diamond\.$`,
)

var envelopedRe = regexp.MustCompile(
	`^(.+?) is enveloped in (.+?)\.$`,
)

var surroundedAuraRe = regexp.MustCompile(
	`^(.+?) is surrounded by (.+?)\.$`,
)

var bodyPulsesRe = regexp.MustCompile(
	`^(.+?)'s body pulses with energy\.$`,
)

var auraSurroundsYouRe = regexp.MustCompile(
	`^A (.+?) aura surrounds you\.$`,
)

var poisonDriesRe = regexp.MustCompile(
	`^The poison dries from the blade\.$`,
)

var spiritLeavesRe = regexp.MustCompile(
	`^The spirit of wolf leaves you\.$`,
)

var departsRe = regexp.MustCompile(
	`^(.+?) departs\.$`,
)

var fadesAwayRe = regexp.MustCompile(
	`^(.+?) fades away\.$`,
)

var defensesPiercedRe = regexp.MustCompile(
	`^A sudden flare of extraplanar energy pierces your defenses\.$`,
)

var buffAppliedRe = regexp.MustCompile(
	`^(.+?) is (.+?) by (.+?)\.$`,
)

var wincesRe = regexp.MustCompile(
	`^(.+?) winces\.$`,
)

var bloodBoilsRe = regexp.MustCompile(
	`^(.+?)'?s blood boils\.$`,
)

var resistantToRe = regexp.MustCompile(
	`^(.+?) is resistant to (.+?)\.$`,
)

var beginsChokeRe = regexp.MustCompile(
	`^(.+?) begins to choke\.$`,
)

var burningRe = regexp.MustCompile(
	`^(.+?) is burning\.$`,
)

var staggerBackRe = regexp.MustCompile(
	`^(.+?) staggers back a step\.$`,
)

var embersPulseRe = regexp.MustCompile(
	`^(.+?)'s embers pulse through your body\.$`,
)

var embersFadeRe = regexp.MustCompile(
	`^The embers fade away\.$`,
)

var bloodPainRe = regexp.MustCompile(
	`^The blood of pain burns in your veins\.$`,
)

var thrownBackwardsRe = regexp.MustCompile(
	`^(.+?) is thrown backwards\.$`,
)

var feelsFasterRe = regexp.MustCompile(
	`^(.+?) feels much faster\.$`,
)

var letsLooseRe = regexp.MustCompile(
	`^(.+?) lets loose (.+?)\.$`,
)

var cloakedBlessingRe = regexp.MustCompile(
	`^(.+?) is cloaked in (.+?)\.$`,
)

var bodyCoveredRe = regexp.MustCompile(
	`^(.+?)'s body is covered with (.+?)\.$`,
)

var promisedRenewalRe = regexp.MustCompile(
	`^(.+?) is promised (.+?)\.$`,
)

var palesRe = regexp.MustCompile(
	`^(.+?) pales\.$`,
)

var auraCoversHandRe = regexp.MustCompile(
	`^A (.+?) aura covers your hand\.$`,
)

var writhesGripRe = regexp.MustCompile(
	`^(.+?) writhes in the grip of (.+?)\.$`,
)

var lavaBlistersRe = regexp.MustCompile(
	`^(.+?)'s skin blisters as lava rains down from above\.$`,
)

var feelsBlessingRe = regexp.MustCompile(
	`^(.+?) feels the blessing of (.+?)\.$`,
)

var youStruckDownByWrathRe = regexp.MustCompile(
	`^You have been struck down by wrath\.$`,
)

var lightningArcsRe = regexp.MustCompile(
	`^You convulse as the lightning arcs through you\.$`,
)

var partialAttentionRe = regexp.MustCompile(
	`^(.+?) was partially successful in capturing (.+?)'s attention\.$`,
)

var capturedAttentionRe = regexp.MustCompile(
	`^(.+?) has captured (.+?)'s attention!$`,
)

var enthralledRe = regexp.MustCompile(
	`^(.+?) has been enthralled\.$`,
)

var auraCoversHandLooseRe = regexp.MustCompile(
	`^A (.+?) aura covers your hand\.$`,
)

var bloodSimmersRe = regexp.MustCompile(
	`^(.+?)'s blood simmers\.$`,
)

var ceasesProtectingRe = regexp.MustCompile(
	`^(.+?) ceases protecting (.+?)\.$`,
)

var beginsRainRe = regexp.MustCompile(
	`^It begins to rain\.$`,
)

var mysticalPathRe = regexp.MustCompile(
	`^A mystical path appears before you\.$`,
)

var hasBeenPoisonedRe = regexp.MustCompile(
	`^(.+?) has been poisoned\.$`,
)

var frostSlamYouRe = regexp.MustCompile(
	`^You stagger as spirits of frost slam against you\.$`,
)

var iceSlamYouRe = regexp.MustCompile(
	`^You stagger as spirits of ice slam against you\.$`,
)

var frostSlamThemRe = regexp.MustCompile(
	`^(.+?) staggers as a dagger of frost slams into them\.$`,
)

var tanglingWeedsSlowRe = regexp.MustCompile(
	`^You slow down as your feet are covered in tangling weeds\.$`,
)

var tanglingWeedsFadeRe = regexp.MustCompile(
	`^The tangling weeds wither away\.$`,
)

var flamesExtinguishedRe = regexp.MustCompile(
	`^The flames are extinguished\.$`,
)

var skinStoneRe = regexp.MustCompile(
	`^(.+?)'s skin turns hard as stone\.$`,
)

var sinksIntoGroundRe = regexp.MustCompile(
	`^(.+?) sinks into the ground\.$`,
)

var beginsRegenerateRe = regexp.MustCompile(
	`^(.+?) begins to regenerate\.$`,
)

var struckByForceRe = regexp.MustCompile(
	`^(.+?) has been struck by the force of (.+?)\.$`,
)

var restoredRe = regexp.MustCompile(
	`^(.+?) is restored\.$`,
)

var yawnsRe = regexp.MustCompile(
	`^(.+?) yawns\.$`,
)

var thrownBackwardsNoIsRe = regexp.MustCompile(
	`^(.+?) thrown backwards\.$`,
)

var spiritGenericLeavesRe = regexp.MustCompile(
	`^The spirit of (.+?) leaves you\.$`,
)

var poisonRunCourseRe = regexp.MustCompile(
	`^The poison has run its course\.$`,
)

var feelsBetterRe = regexp.MustCompile(
	`^(.+?) feels better\.$`,
)

var feverishRe = regexp.MustCompile(
	`^(.+?) sweats and shivers, looking feverish\.$`,
)

var fistBurstsFlameRe = regexp.MustCompile(
	`^(.+?)'s fist bursts into flame\.$`,
)

var corpseStillRe = regexp.MustCompile(
	`^(.+?)'s corpse spurts foul smelling blood, and is still\.$`,
)

var experiencesQuickeningRe = regexp.MustCompile(
	`^(.+?) experiences a quickening\.$`,
)

var animatesServantRe = regexp.MustCompile(
	"^(.+?)[`']s Chosen animates an undead servant\\.$",
)

var invulnerableAvoidRe = regexp.MustCompile(
	`^(.+?) tries to (.+?) YOU, but YOU are INVULNERABLE!$`,
)

var cantAttackInvulnerableRe = regexp.MustCompile(
	`^You can't attack while invulnerable!$`,
)

var skinGlowsTintRe = regexp.MustCompile(
	`^(.+?)'s skin glows with (.+?)\.$`,
)

var skinTurnsHardRe = regexp.MustCompile(
	`^(.+?)'s skin turns hard as (.+?)\.$`,
)

var glancesNervouslyRe = regexp.MustCompile(
	`^(.+?) glances nervously about\.$`,
)

var magicForceRendsRe = regexp.MustCompile(
	`^You scream as a magic force rends the skin from your body\.$`,
)

var rootsFallRe = regexp.MustCompile(
	`^The roots fall from your feet\.$`,
)

var protectedFromRe = regexp.MustCompile(
	`^(.+?) is protected from (.+?)\.$`,
)

var skinSproutsRe = regexp.MustCompile(
	`^(.+?)'s skin sprouts (.+?)\.$`,
)

var bathedInRe = regexp.MustCompile(
	`^(.+?) is bathed in (.+?)\.$`,
)

var mesmerizedRe = regexp.MustCompile(
	`^(.+?) has been mesmerized\.$`,
)

var slowsDownRe = regexp.MustCompile(
	`^(.+?) slows down\.$`,
)

var adheresGroundRe = regexp.MustCompile(
	`^(.+?) adheres to the ground\.$`,
)

var frostSlamThemSpiritsRe = regexp.MustCompile(
	`^(.+?) staggers as spirits of frost slam against them\.$`,
)

var lightningSurgesRe = regexp.MustCompile(
	`^Lightning surges through your body\.$`,
)

var woundsDisappearRe = regexp.MustCompile(
	`^(.+?)'s wounds disappear\.$`,
)

var woundsTurnBlackRe = regexp.MustCompile(
	`^(.+?)'s wounds turn black\.$`,
)

var frostDaggerYouRe = regexp.MustCompile(
	`^You stagger as a dagger of frost slams into you\.$`,
)

var writhesPainRe = regexp.MustCompile(
	`^(.+?) writhes in pain\.$`,
)

var runeCoatRe = regexp.MustCompile(
	`^A coat of (.+?) surrounds you\.$`,
)

var poisonLeavesRe = regexp.MustCompile(
	`^The poison leaves\.$`,
)

var bodyPulsesWithRe = regexp.MustCompile(
	`^(.+?)'s body pulses with (.+?)\.$`,
)

var skinGleamsRe = regexp.MustCompile(
	`^(.+?)'s skin gleams like (.+?)\.$`,
)

var godsInvulnerableRe = regexp.MustCompile(
	`^The gods have rendered you invulnerable\.$`,
)

var magicForceRendsTheirRe = regexp.MustCompile(
	`^(.+?) screams as a magic force rends their flesh\.$`,
)

var eyesGlazeRe = regexp.MustCompile(
	`^(.+?)'s eyes glaze over\.$`,
)

var eyesGleamMadnessRe = regexp.MustCompile(
	`^(.+?)'s eyes gleam with madness\.$`,
)

var skinFreezesRe = regexp.MustCompile(
	`^(.+?)'s skin freezes as frost rains down from above\.$`,
)

var summonsSpiritRe = regexp.MustCompile(
	`^(.+?) summons (.+?)\.$`,
)

var filledWithRe = regexp.MustCompile(
	`^(.+?) has been filled with (.+?)\.$`,
)

var becomeOneWeaponsRe = regexp.MustCompile(
	`^(.+?) becomes one with their weapons\.$`,
)

var weaponsGleamRe = regexp.MustCompile(
	`^(.+?)'s weapons gleam\.$`,
)

var feelsProtectedRe = regexp.MustCompile(
	`^(.+?) feels protected from (.+?)\.$`,
)

var skinShinesRe = regexp.MustCompile(
	`^(.+?)'s skin shines\.$`,
)

var imageShimmersRe = regexp.MustCompile(
	`^(.+?)'s image shimmers\.$`,
)

var skinShimmersPowerRe = regexp.MustCompile(
	`^(.+?)'s skin shimmers with (.+?)\.$`,
)

var skinPeelsAwayRe = regexp.MustCompile(
	`^(.+?)'s skin peels away\.$`,
)

var turnsIntoWolfRe = regexp.MustCompile(
	`^(.+?) turns into a wolf\.$`,
)

var becomeLikeDeadRe = regexp.MustCompile(
	`^You become like the dead\.$`,
)

var callEarthRe = regexp.MustCompile(
	`^The Call of Earth surrounds your body protectively\.$`,
)

var gainsFlashInsightRe = regexp.MustCompile(
	`^(.+?) gains a flash of insight\.$`,
)

var staringNothingnessRe = regexp.MustCompile(
	`^(.+?) appears to be staring into nothingness\.$`,
)

var coolBreezeMindRe = regexp.MustCompile(
	`^A cool breeze slips through your mind\.$`,
)

var surroundedColdDarknessRe = regexp.MustCompile(
	`^(.+?) has been surrounded in (.+?)\.$`,
)

var struckByLightningRe = regexp.MustCompile(
	`^(.+?) has been struck by lightning\.$`,
)

var woundsHealRe = regexp.MustCompile(
	`^(.+?)'s wounds heal\.$`,
)

var stumblesHeadRe = regexp.MustCompile(
	`^(.+?) stumbles, clutching their head!$`,
)

var wavesRe = regexp.MustCompile(
	`^(.+?) waves\.$`,
)

var wavesAtRe = regexp.MustCompile(
	`^(.+?) waves at (.+?)\.$`,
)

var guardianSpiritReassuresRe = regexp.MustCompile(
	`^The protective presence of a guardian spirit reassures you\.$`,
)

var rageBerserkRe = regexp.MustCompile(
	`^You lose yourself in your rage and go berserk\.$`,
)

var hotAirRiseRe = regexp.MustCompile(
	`^You rise on a gust of hot air\.$`,
)

var beginRegenerateYouRe = regexp.MustCompile(
	`^You begin to regenerate\.$`,
)

var stoppedRegenerateRe = regexp.MustCompile(
	`^You have stopped regenerating\.$`,
)

var movementSlowWeedsRe = regexp.MustCompile(
	`^(.+?)'s movements slow as their feet are covered in tangling weeds\.$`,
)

var feelsVeryDispelledRe = regexp.MustCompile(
	`^(.+?) feels very dispelled\.$`,
)

var songInspirationRe = regexp.MustCompile(
	`^A song of inspiration fills your weapon arm with strength\.$`,
)

var channelsMagicFamiliarRe = regexp.MustCompile(
	`^(.+?) channels pure magic into the form of an improved familiar\.$`,
)

var bloodIgnitesRe = regexp.MustCompile(
	`^(.+?)'s blood ignites\.$`,
)

var struckWrathGodsRe = regexp.MustCompile(
	`^(.+?) has been struck by the wrath of the gods\.$`,
)

var animatesUndeadServantRe = regexp.MustCompile(
	`^(.+?) animates an undead servant\.$`,
)

var bodyCombustsLavaRe = regexp.MustCompile(
	`^(.+?)'s body combusts as the lava hits them\.$`,
)

var magicalSkinAbsorbsDamageRe = regexp.MustCompile(
	`^(.+?)'s magical skin absorbs the damage of (.+?)'s (.+?)\.$`,
)

var missedNoteSongCloseRe = regexp.MustCompile(
	`^A missed note brings (.+?)'s (.+?) to a close!$`,
)

var beginsMoveFasterRe = regexp.MustCompile(
	`^(.+?) begins to move faster\.$`,
)

var beginsMoveSpeedRe = regexp.MustCompile(
	`^(.+?) begins to move with the speed of (.+?)\.$`,
)

var eyesGlowRe = regexp.MustCompile(
	`^(.+?)'s eyes glow (.+?)\.$`,
)

var ensnaredRe = regexp.MustCompile(
	`^(.+?) has been ensnared\.$`,
)

var frostShardYouRe = regexp.MustCompile(
	`^You stagger as (?:a|an) (.+?) slams against you\.$`,
)

var magicalSkinAbsorbsYourDamageRe = regexp.MustCompile(
	`^(.+?)'s magical skin absorbs the damage of YOUR (.+?)\.$`,
)

var reallyHatePlaceRe = regexp.MustCompile(
	`^You really hate this place\.$`,
)

var perfectlyHiddenRe = regexp.MustCompile(
	`^You must stand perfectly still to hide!$`,
)

var resumeBreathingRe = regexp.MustCompile(
	`^You resume breathing\.$`,
)

var isStruckRe = regexp.MustCompile(
	`^(.+?) is struck\.$`,
)

var debrisSmashesRe = regexp.MustCompile(
	`^Debris smashes against your body\.$`,
)

var bramblesFallRe = regexp.MustCompile(
	`^The brambles fall away\.$`,
)

var paranoidPartyRe = regexp.MustCompile(
	`^Suddenly paranoid, you look at each of your party members\..+$`,
)

var cosmicFlareRe = regexp.MustCompile(
	`^A sudden flare of cosmic energy pierces your defenses\.$`,
)

var skinGleamsGlowRe = regexp.MustCompile(
	`^(.+?)'s skin gleams with (.+?)\.$`,
)

var jigEnergyRe = regexp.MustCompile(
	`^The jig sends energy zinging through your body\.$`,
)

var hissesStrikesRe = regexp.MustCompile(
	`^(.+?) hisses and strikes!$`,
)

var corpseFallsRe = regexp.MustCompile(
	`^(.+?)'s corpse falls to the ground with (.+?)$`,
)

var feelsLittleBetterRe = regexp.MustCompile(
	`^(.+?) feels a little better\.$`,
)

var doublesPainRe = regexp.MustCompile(
	`^(.+?) doubles over in pain\.$`,
)

var healingTouchRe = regexp.MustCompile(
	`^(.+?) feels a healing touch\.$`,
)

var coveredFlamesRe = regexp.MustCompile(
	`^(.+?) is covered in flames\.$`,
)

var skinBlistersFireRe = regexp.MustCompile(
	`^(.+?)'s skin blisters as fire rains down from above\.$`,
)

var forceStruckRe = regexp.MustCompile(
	`^(.+?) has been force struck\.$`,
)

var lightningArcsThemRe = regexp.MustCompile(
	`^(.+?) convulses as the lightning arcs through them\.$`,
)

var skinSmoldersRe = regexp.MustCompile(
	`^(.+?)'s skin smolders\.$`,
)

var ghoulCombustsRe = regexp.MustCompile(
	`^A ghoul combusts\.$`,
)

var magicForceRendsYouRe = regexp.MustCompile(
	`^You scream as a magic force rends the skin from your body\.$`,
)

var combustsRe = regexp.MustCompile(
	`^(.+?) combusts\.$`,
)

var brainSmolderRe = regexp.MustCompile(
	`^(.+?)'s brain begins to smolder\.$`,
)

var musclesBulgeRe = regexp.MustCompile(
	`^(.+?)'s muscles bulge with (.+?)\.$`,
)

var mindSharpensRe = regexp.MustCompile(
	`^(.+?)'s mind sharpens\.$`,
)

var translucentArmorRe = regexp.MustCompile(
	`^Translucent armor gathers around you\.$`,
)

var comeIntoFocusRe = regexp.MustCompile(
	`^You come into focus\.$`,
)

var healingTouchActorRe = regexp.MustCompile(
	`^(.+?) feels a healing touch\.$`,
)

var burstStrengthRe = regexp.MustCompile(
	`^A burst of strength surges through your body\.$`,
)

var skinFreezesSimpleRe = regexp.MustCompile(
	`^(.+?)'s skin freezes\.$`,
)

var stumblesRe = regexp.MustCompile(
	`^(.+?) stumbles\.$`,
)

var smittenRe = regexp.MustCompile(
	`^(.+?) has been smitten\.$`,
)

var fallenGroundRe = regexp.MustCompile(
	`^(.+?) has fallen to the ground\.$`,
)

var imbuedWithSpiritRe = regexp.MustCompile(
	`^(.+?) is imbued with the spirit of (.+?)\.$`,
)

var handsGainGlowRe = regexp.MustCompile(
	`^(.+?)'s hands gain (.+?)\.$`,
)

var beginsRadiateFavorRe = regexp.MustCompile(
	`^(.+?) begins? to radiate with divine favor\.$`,
)

var createsPortalRe = regexp.MustCompile(
	`^(.+?) creates a shimmering portal\.$`,
)

var createsMysticPortalRe = regexp.MustCompile(
	`^(.+?) creates a mystic portal\.$`,
)

var fadesLittleRe = regexp.MustCompile(
	`^(.+?) fades a little\.$`,
)

var worldAnarchyRe = regexp.MustCompile(
	`^(.+?)'s world dissolves into anarchy\.$`,
)

var entrancedRe = regexp.MustCompile(
	`^(.+?) has been entranced\.$`,
)

var awakenedByRe = regexp.MustCompile(
	`^(.+?) has been awakened by (.+?)\.$`,
)

var coatedArmorRe = regexp.MustCompile(
	`^(.+?) is coated in translucent armor\.$`,
)

var weaponInstrumentRe = regexp.MustCompile(
	`^(.+?)'s weapon becomes an instrument of (.+?)\.$`,
)

var handsCoveredNimbusRe = regexp.MustCompile(
	`^(.+?)'s hands are covered by a nimbus of (.+?)\.$`,
)

var stateOfRancorRe = regexp.MustCompile(
	`^(.+?) falls into a state of rancor\.$`,
)

var stateOfStoicismRe = regexp.MustCompile(
	`^(.+?) falls into a state of stoicism\.$`,
)

var youStoicismRe = regexp.MustCompile(
	`^You fall into a state of stoicism\.$`,
)

var skinGoesNumbRe = regexp.MustCompile(
	`^(.+?)'s skin goes numb\.$`,
)

var spiritBearBlessesRe = regexp.MustCompile(
	`^The spirit of the bear blesses you\.$`,
)

var protectiveAuraSettlesRe = regexp.MustCompile(
	`^A protective aura settles over you\.$`,
)

var spiritMonkeyLeavesRe = regexp.MustCompile(
	`^The spirit of monkey leaves\.$`,
)

var moveMoreGracefullyRe = regexp.MustCompile(
	`^(.+?) begins to move more gracefully\.$`,
)

var scorpionRipsRe = regexp.MustCompile(
	`^(.+?) spasms as the spirit of a scorpion rips through their body\.$`,
)

var swampHobbledRe = regexp.MustCompile(
	`^(.+?) has been hobbled by the spirit of the swamp\.$`,
)

var spiritShieldSurroundsRe = regexp.MustCompile(
	`^A shifting spirit shield surrounds you\.$`,
)

var cursedRe = regexp.MustCompile(
	`^(.+?) has been cursed\.$`,
)

var leaptUponRe = regexp.MustCompile(
	`^(.+?) is leapt upon\.$`,
)

var coveredRagingEnergyRe = regexp.MustCompile(
	`^(.+?) is covered in raging energy\.$`,
)

var doorFlavorRe = regexp.MustCompile(
	`^(?:As the door swings wide open, a hinge cracks and the door hangs askew\.|Dust is shaken from the top of the door and chokes you, begging you to cough\.|As you push your weight against the jammed door, a piece breaks off and falls to the floor\.|The doorknob is covered with a scummy substance and slips in your grasp when you turn the key\.)$`,
)

var acceleratedFrenzyRe = regexp.MustCompile(
	`^(.+?) enters an accelerated frenzy\.$`,
)

var torrentFireRe = regexp.MustCompile(
	`^(.+?) is caught in a torrent of fire\.$`,
)

var blinksConfusedRe = regexp.MustCompile(
	`^(.+?) blinks, looking confused!$`,
)

var returnGroundRe = regexp.MustCompile(
	`^You return to the ground\.$`,
)

var scaleWolfLeavesRe = regexp.MustCompile(
	`^The scale of wolf leaves you\.$`,
)

var innoruukRealmWarningRe = regexp.MustCompile(
	`^A wise man would not find himself invading the realm of Innoruuk\.$`,
)

var hellishDimensionWarningRe = regexp.MustCompile(
	`^You would much rather be in a safe and warm inn than this hellish dimension\.$`,
)

var startsLimpingRe = regexp.MustCompile(
	`^(.+?) starts limping!$`,
)

var feetWontBudgeRe = regexp.MustCompile(
	`^(.+?)'s feet won't budge!$`,
)

var feelStrangeRe = regexp.MustCompile(
	`^You feel\.\.\. strange\.$`,
)

var infusedPrimalElementsRe = regexp.MustCompile(
	`^(.+?) is infused with the primal elements\.$`,
)

var beginsScreamRe = regexp.MustCompile(
	`^(.+?) begins to scream\.$`,
)

var screamsAgonyRe = regexp.MustCompile(
	`^(.+?) screams in agony\.$`,
)

var turnsIntoBearRe = regexp.MustCompile(
	`^(.+?) turns into a bear\.$`,
)

var shardIceYouRe = regexp.MustCompile(
	`^You stagger as a shard of ice hits you\.$`,
)

var growsStrongerRe = regexp.MustCompile(
	`^(.+?) grows stronger\.$`,
)

var skinFreezesOverRe = regexp.MustCompile(
	`^(.+?)'s skin freezes over\.$`,
)

var formPulsesRedRe = regexp.MustCompile(
	`^(.+?)'s form pulses red\.$`,
)

var formShimmersRedRe = regexp.MustCompile(
	`^(.+?)'s form shimmers red\.$`,
)

var infusedHatredRe = regexp.MustCompile(
	`^(.+?) has been infused with hatred\.$`,
)

var lostDespairRe = regexp.MustCompile(
	`^(.+?) is lost in a fit of despair\.$`,
)

var beginsRadiateSimpleRe = regexp.MustCompile(
	`^(.+?) begins to radiate\.$`,
)

var mournsDeadRe = regexp.MustCompile(
	`^(.+?) lowers his head and mourns the loss of the dead\.$`,
)

var magicalMendRe = regexp.MustCompile(
	`^You magically mend your wounds and heal considerable damage\.$`,
)

var beginsMendRe = regexp.MustCompile(
	`^(.+?) begins to mend\.$`,
)

var youSimmersFuryRe = regexp.MustCompile(
	`^You simmer with fury\.$`,
)

var youRancorRe = regexp.MustCompile(
	`^You fall into a state of rancor\.$`,
)

var magicalHammerRe = regexp.MustCompile(
	`^A magical hammer appears in your hand\.$`,
)

var energyFlamesDieRe = regexp.MustCompile(
	`^The energy flames die down\.$`,
)

var shrieksPainRe = regexp.MustCompile(
	`^(.+?) shrieks in pain\.$`,
)

var infusedPainRe = regexp.MustCompile(
	`^(.+?) has been infused with pain\.$`,
)

var harpoonIcePiercesRe = regexp.MustCompile(
	`^A harpoon of ice pierces your body\.$`,
)

var venomDripsAwayRe = regexp.MustCompile(
	`^The venom drips away\.$`,
)

var poxRunCourseRe = regexp.MustCompile(
	`^The pox has run its course\.$`,
)

var markedWithRe = regexp.MustCompile(
	`^(.+?) has been marked with a (\d+)\.$`,
)

var wondrousRapidityRe = regexp.MustCompile(
	`^(.+?) begins to move with wondrous rapidity\.$`,
)

var ariaLiftsRe = regexp.MustCompile(
	`^The aria lifts you into the air\.$`,
)

var skinShredsRainRe = regexp.MustCompile(
	`^(.+?)'s skin shreds as (.+?) rain down from above\.$`,
)

var beginsSpinRe = regexp.MustCompile(
	`^(.+?) begins to spin\.$`,
)

var stopFloatingRe = regexp.MustCompile(
	`^You stop floating\.$`,
)

var judgmentGodsActorRe = regexp.MustCompile(
	`^(.+?) has been struck by the judgment of the gods\.$`,
)

var gapesAweRe = regexp.MustCompile(
	`^(.+?) gapes in reverent awe\.$`,
)

var youForceNatureRe = regexp.MustCompile(
	`^You become a force of nature\.$`,
)

var keyDoorGroansRe = regexp.MustCompile(
	`^The key turns and the door groans with ancient aches as you force it open\.$`,
)

var purulentPustulesRe = regexp.MustCompile(
	`^(.+?)'s skin erupts in purulent pustules\.$`,
)

var flamesDieDownRe = regexp.MustCompile(
	`^The flames die down\.$`,
)

var noLongerMarkedRe = regexp.MustCompile(
	`^(.+?) is no longer marked\.$`,
)

var iceShardsThemRe = regexp.MustCompile(
	`^(.+?) staggers as ice shards slam against them\.$`,
)

var etherealLightPumpsRe = regexp.MustCompile(
	`^Ethereal light pumps through your body\.$`,
)

var losesFightingEdgeRe = regexp.MustCompile(
	`^(.+?) loses their fighting edge\.$`,
)

var blastedChlorophyllRe = regexp.MustCompile(
	`^(.+?) is blasted with chlorophyll\.$`,
)

var stunnedByThunderRe = regexp.MustCompile(
	`^You have been stunned by thunder\.$`,
)

var hatredBurnsRe = regexp.MustCompile(
	`^Hatred burns your veins\.$`,
)

var bloodSearedHatredRe = regexp.MustCompile(
	`^(.+?)'s blood is seared with hatred\.$`,
)

var torrentOfRe = regexp.MustCompile(
	`^(.+?) is caught in a torrent of (.+?)\.$`,
)

var felineFeaturesRe = regexp.MustCompile(
	`^You begin to snarl as your features become feline\.$`,
)

var legsEntangledRe = regexp.MustCompile(
	`^(.+?)'s legs are entangled\.$`,
)

var entwinedRootsRe = regexp.MustCompile(
	`^(.+?) becomes entwined in roots\.$`,
)

var staggersBackStunnedPossessiveRe = regexp.MustCompile(
	`^(.+?)'s staggers back, stunned\.$`,
)

var woundsFadeAwayRe = regexp.MustCompile(
	`^(.+?)'s wounds fade away\.$`,
)

var coveredScintillatingFlamesRe = regexp.MustCompile(
	`^(.+?) is covered in scintillating flames\.$`,
)

var scintillatingFlamesYouRe = regexp.MustCompile(
	`^Scintillating flames race across your body\.$`,
)

var healingPowerRe = regexp.MustCompile(
	`^(.+?) is filled with the healing power of (.+?)\.$`,
)

var skinShredsElementalRe = regexp.MustCompile(
	`^(.+?)'s skin shreds and tears as bolts of elemental power strike\.$`,
)

var bileWellsRe = regexp.MustCompile(
	`^The bile wells up in your throat\.$`,
)

var healingWaterRe = regexp.MustCompile(
	`^Healing water flows over you\.$`,
)

var spurtsBloodStillRe = regexp.MustCompile(
	`^(.+?) spurts foul smelling blood, and is still\.$`,
)

var succumbsFlameRe = regexp.MustCompile(
	`^(.+?) succumbs to the enticement of flame\.$`,
)

var encasedStaticPulseRe = regexp.MustCompile(
	`^(.+?) is encased in a pulse of static energy\.$`,
)

var corpseDiesMoreAboutRe = regexp.MustCompile(
	`^(.+?)(?:'s)? corpse dies\.  But from the sound of it, there are more about\.$`,
)

var diesMoreAboutRe = regexp.MustCompile(
	`^(.+?) dies\.  But from the sound of it, there are more about\.$`,
)

var attemptsKillYouRe = regexp.MustCompile(
	`^(.+?) attempts to kill you\.$`,
)

var woundsFesterRe = regexp.MustCompile(
	`^(.+?)'s wounds fester\.$`,
)

var mimicNotChestRe = regexp.MustCompile(
	`^A mimic is not a treasure chest!$`,
)

var mimicCorpseCoinsRe = regexp.MustCompile(
	`^A mimic's corpse collapses, spilling coins upon the floor\.$`,
)

var corpseCeasesMoveRe = regexp.MustCompile(
	`^(.+?)'s corpse ceases to move\.$`,
)

var moldSporesRe = regexp.MustCompile(
	`^A pile of mold erupts in a cloud of spores!$`,
)

var fireEngulfsYouRe = regexp.MustCompile(
	`^Fire engulfs you\.$`,
)

var twistedLogicRe = regexp.MustCompile(
	`^Twisted logic warps your mind\.$`,
)

var softMistRe = regexp.MustCompile(
	`^A soft mist surrounds you\.$`,
)

var ogreTrainerGreetingRe = regexp.MustCompile(
	`^You stand in a large room which appears to be somewhat important\..+I am Guntrik\..+Read note in inventory.+$`,
)

var imageShiftsFocusRe = regexp.MustCompile(
	`^(.+?)'s image shifts out of focus\.$`,
)

var meditativeTranceRe = regexp.MustCompile(
	`^(.+?) enters a meditative trance\.$`,
)

var npcSpeaksToYouPeriodRe = regexp.MustCompile(
	`^(.+?) speaks to you\. '.+'$`,
)

var coveredStoneRe = regexp.MustCompile(
	`^(.+?) is covered with a light layer of stone\.$`,
)

var foamsMouthRe = regexp.MustCompile(
	`^(.+?) foams at the mouth\.$`,
)

var shrinksRe = regexp.MustCompile(
	`^(.+?) shrinks\.$`,
)

var feelsDispelledRe = regexp.MustCompile(
	`^(.+?) feels dispelled\.$`,
)

var encasedFireRe = regexp.MustCompile(
	`^(.+?) is encased in fire\.$`,
)

var youEncasedFireRe = regexp.MustCompile(
	`^You are encased in fire\.$`,
)

var imageFadesEdgesRe = regexp.MustCompile(
	`^(.+?)'s image fades around the edges\.$`,
)

var faceGlowsRadiantlyRe = regexp.MustCompile(
	`^(.+?)'s face glows radiantly\.$`,
)

var celestialLightRe = regexp.MustCompile(
	`^Celestial light pumps through your body\.$`,
)

var feelsLethargicRe = regexp.MustCompile(
	`^(.+?) feels lethargic\.$`,
)

var consumedVerminRe = regexp.MustCompile(
	`^(.+?) falters as they are consumed by vermin\.$`,
)

var forceOfNatureRe = regexp.MustCompile(
	`^(.+?) becomes a force of nature\.$`,
)

var protectiveAuraRe = regexp.MustCompile(
	`^(.+?) is covered in a protective aura\.$`,
)

var avianPresenceRe = regexp.MustCompile(
	`^(.+?)'s eyes sharpen with an aura of avian presence\.$`,
)

var fallingInjuryRe = regexp.MustCompile(
	`^(.+?) was injured by falling\.$`,
)

var paleFearRe = regexp.MustCompile(
	`^(.+?) goes pale with fear\.$`,
)

var hairStandsRe = regexp.MustCompile(
	`^(.+?)'s hair stands on end\.$`,
)

var eyesFilledFlameRe = regexp.MustCompile(
	`^(.+?)'s eyes are filled by the flame of a divine purpose\.$`,
)

var skinBlistersBurnsRe = regexp.MustCompile(
	`^(.+?)'s skin blisters and burns\.$`,
)

var stoneDoorRumblesRe = regexp.MustCompile(
	`^The large stone door rumbles loudly as you push it open\.$`,
)

var ratmanBloodClawsRe = regexp.MustCompile(
	`^(.+?) squeaks loudly and licks the blood from its claws\.$`,
)

var strengthenedByRe = regexp.MustCompile(
	`^(.+?) has been strengthened by (.+?)\.$`,
)

var engulfedInRe = regexp.MustCompile(
	`^(.+?) is engulfed in (.+?)\.$`,
)

var surroundedInRe = regexp.MustCompile(
	`^(.+?) is surrounded in (.+?)\.$`,
)

var encasedFrostRe = regexp.MustCompile(
	`^(.+?) is encased in frost\.$`,
)

var consumedFlamesWildRe = regexp.MustCompile(
	`^(.+?) has been consumed in the flames of the wild\.$`,
)

var coveredSwarmRe = regexp.MustCompile(
	`^(.+?) is covered in a swarm of (.+?)\.$`,
)

var boundAreaRe = regexp.MustCompile(
	`^(.+?) is bound to the area\.$`,
)

var overcomeSpellRe = regexp.MustCompile(
	`^You overcome the (.+?) spell!$`,
)

var beginsShiverViolentlyRe = regexp.MustCompile(
	`^(.+?) begins to shiver violently\.$`,
)

var fleshBeginsRotRe = regexp.MustCompile(
	`^(.+?)'s flesh begins to rot\.$`,
)

var invulnerableAvoidSpecialRe = regexp.MustCompile(
	`^(.+?) tries to (.+?) YOU, but YOU are INVULNERABLE! \((.+?)\)$`,
)

var takesBiteRe = regexp.MustCompile(
	`^(.+?) takes a bite from their (.+?)\.$`,
)

var divineWordsStaggerRe = regexp.MustCompile(
	`^(.+?) staggers under the weight of divine words\.$`,
)

var faceContortsRe = regexp.MustCompile(
	`^(.+?)'s face contorts and stretches, the skin breaking and peeling\.$`,
)

var growlsSpiritRe = regexp.MustCompile(
	`^(.+?) growls with the spirit of the (.+?)\.$`,
)

var shiversAnticipationRe = regexp.MustCompile(
	`^(.+?) shivers in anticipation of its next meal\.$`,
)

var capturedAttentionApproachRe = regexp.MustCompile(
	`^(.+?) has captured (.+?)'s attention with an unparalleled approach!$`,
)

var panicsRe = regexp.MustCompile(
	`^(.+?) panics\.$`,
)

var youRadiateDivineStrengthRe = regexp.MustCompile(
	`^You begin to radiate with divine strength\.$`,
)

var fliesBackwardsRe = regexp.MustCompile(
	`^(.+?) flies backwards\.$`,
)

var brainMeltRe = regexp.MustCompile(
	`^(.+?)'s brain begins to melt\.$`,
)

var frostShardThemRe = regexp.MustCompile(
	`^(.+?) staggers as a frost shard slams against them\.$`,
)

var bonesPulseRe = regexp.MustCompile(
	`^You stagger in pain as every bone in your body pulses\.$`,
)

var eyesDarkShadowsRe = regexp.MustCompile(
	`^(.+?)'s eyes are covered by dark shadows\.$`,
)

var youVanishEffectRe = regexp.MustCompile(
	`^You vanish\.$`,
)

var judgmentGodsRe = regexp.MustCompile(
	`^You have been struck down by the judgment of the gods\.$`,
)

var hotWindRiseRe = regexp.MustCompile(
	`^(.+?) rises on a gust of hot wind\.$`,
)

var weaponsGlowRe = regexp.MustCompile(
	`^(.+?)'s weapons glow\.$`,
)

var blessingsWitherRe = regexp.MustCompile(
	`^(.+?)'s blessings wither!$`,
)

var etherealLightRe = regexp.MustCompile(
	`^(.+?)'s body is covered in ethereal light\.$`,
)

var actorVanishesCompletelyRe = regexp.MustCompile(
	`^(.+?) vanishes completely\.$`,
)

var actorCoatsBladesRe = regexp.MustCompile(
	`^(.+?) coats their blades in (.+?)!$`,
)

var imageBlursRe = regexp.MustCompile(
	`^(.+?)'s image blurs\.$`,
)

var youHaveBeenStruckRe = regexp.MustCompile(
	`^You have been struck\.$`,
)

var gaspBreathRe = regexp.MustCompile(
	`^You gasp for breath\.$`,
)

var stopGaspingRe = regexp.MustCompile(
	`^You stop gasping\.$`,
)

var reelsPainRe = regexp.MustCompile(
	`^(.+?) reels in pain\.$`,
)

var donsChainmailRe = regexp.MustCompile(
	`^(.+?) dons chainmail armor\.$`,
)

var stepsIntoShadowsRe = regexp.MustCompile(
	`^(.+?) steps into the shadows and disappears\.$`,
)

var itemCommitMemoryRe = regexp.MustCompile(
	`^(.+?) vanishes as you commit its details to memory\.$`,
)

var staggerDarkCurseRe = regexp.MustCompile(
	`^(.+?) staggers under a dark curse\.$`,
)

var weakensRe = regexp.MustCompile(
	`^(.+?) weakens\.$`,
)

var unbelievableStenchRe = regexp.MustCompile(
	`^An unbelievable stench fills the air\.$`,
)

var foulSlimeRe = regexp.MustCompile(
	`^A layer of foul smelling slime coats the floors here, as well as your feet\.$`,
)

var beginsSnowRe = regexp.MustCompile(
	`^It begins to snow\.$`,
)

var imageFadesShadowsRe = regexp.MustCompile(
	`^(.+?)'s image fades into the shadows\.$`,
)

var rageBloodRe = regexp.MustCompile(
	`^Filled with rage, you can hardly wait until you are able to spill blood again\..+$`,
)

var clutchesChestRe = regexp.MustCompile(
	`^(.+?) clutches their chest\.$`,
)

var stenchDecayRe = regexp.MustCompile(
	`^The stench of decay is overpowering\.?$`,
)

var screamsPainRe = regexp.MustCompile(
	`^(.+?) screams in pain\.$`,
)

var beginsWalkFasterRe = regexp.MustCompile(
	`^(.+?) begins to walk faster\.$`,
)

var floatsAirRe = regexp.MustCompile(
	`^(.+?) floats into the air\.$`,
)

var snortsContemptRe = regexp.MustCompile(
	`^(.+?) snorts in contempt, .+$`,
)

var evilEggsRe = regexp.MustCompile(
	`^Little eggs of evil hatch from inside your brain!$`,
)

var chantsHatredRe = regexp.MustCompile(
	`^(.+?) chants twisted words of hatred\. '.+'$`,
)

var spiritualLightAuraRe = regexp.MustCompile(
	`^An aura of spiritual light envelops you\.$`,
)

var burstSpeedRe = regexp.MustCompile(
	`^A burst of speed surges through your body\.$`,
)

var simmersFuryRe = regexp.MustCompile(
	`^(.+?) simmers with fury\.$`,
)

var holyEnergyBurnRe = regexp.MustCompile(
	`^(.+?) begins to burn as it is infused with holy energy\.$`,
)

var bonesSetAblazeRe = regexp.MustCompile(
	`^(.+?) shrieks as their bones are set ablaze\.$`,
)

var yourMagicalSkinAbsorbsRe = regexp.MustCompile(
	`^YOUR magical skin absorbs the damage of (.+?)'s (.+?)\.$`,
)

var risesChaoticallyRe = regexp.MustCompile(
	`^(.+?) rises chaotically into the air\.$`,
)

var skinBlistersSimpleRe = regexp.MustCompile(
	`^(.+?)'s skin blisters\.$`,
)

var holyLightExplosionRe = regexp.MustCompile(
	`^(.+?) explodes in a burst of holy light\.$`,
)

var returnToLifeRe = regexp.MustCompile(
	`^You return to life\.$`,
)

var takesDrinkRe = regexp.MustCompile(
	`^(.+?) takes a drink from their (.+?)\.$`,
)

var startsRetchRe = regexp.MustCompile(
	`^(.+?) starts to retch\.$`,
)

var summonCompanionRe = regexp.MustCompile(
	`^You summon your companion to your side\.$`,
)

var mendWoundsRe = regexp.MustCompile(
	`^You mend your wounds and heal some damage\.$`,
)

var cannotSkillStunnedRe = regexp.MustCompile(
	`^You cannot use a skill while stunned!$`,
)

var thistlesSkinRe = regexp.MustCompile(
	`^Thistles spring from your skin\.$`,
)

var bramblesSkinRe = regexp.MustCompile(
	`^Brambles spring from your skin\.$`,
)

var scarabBurrowsRe = regexp.MustCompile(
	`^A scarab burrows into your flesh\.$`,
)

var npcScowlsQuoteRe = regexp.MustCompile(
	`^(.+?) scowls at you\. '.+'$`,
)

var hurtSelfRe = regexp.MustCompile(
	`^You hurt yourself for (\d+) points?\.$`,
)

var clattersTurnsRe = regexp.MustCompile(
	`^(.+?) clatters as it turns towards you\.$`,
)

var corpseSplintersRe = regexp.MustCompile(
	`^(.+?)'s corpse splinters into hundreds of tiny bone fragments\.$`,
)

var youTakeDrinkRe = regexp.MustCompile(
	`^Glug, glug, glug\.\.\. You take a swig of (.+?)\.$`,
)

var refreshingRe = regexp.MustCompile(
	`^Ahhh\. That was refreshing\.$`,
)

var guildMasterGreetingRe = regexp.MustCompile(
	`^As you enter .+ Guild Master .+ Read the note .+$`,
)

var swoopsAttackRe = regexp.MustCompile(
	`^(.+?) screeches shrilly as it swoops in to attack\.$`,
)

var actorGaspsBreathRe = regexp.MustCompile(
	`^(.+?) gasps for breath\.$`,
)

var sighsTranquilityRe = regexp.MustCompile(
	`^(.+?) sighs in tranquility\.$`,
)

var eyesTingleRe = regexp.MustCompile(
	`^(.+?)'s eyes tingle\.$`,
)

var handsDullGoldRe = regexp.MustCompile(
	`^(.+?)'s hands have a dull gold glow\.$`,
)

var echoingHowlChargeRe = regexp.MustCompile(
	`^(.+?) growls viciously and charges into battle with an echoing howl$`,
)

var resumesPatrolKeyringRe = regexp.MustCompile(
	`^(.+?)\s+resumes his patrol, his keyring jangling noisily at his side\.$`,
)

func parseEffects(msg string, rawLine string) *CombatEvent {
	if matches := divineRetributionRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "proc", EventType: "divine_retribution", Target: normalizeName(matches[1]), SourceKind: "proc", RawLine: rawLine}
	}

	if matches := autoAttackRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "combat_mode", EventType: matches[1], SourceKind: "system", RawLine: rawLine}
	}

	if matches := activateRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "activate", AbilityName: matches[1], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := coatWeaponInRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "coat_weapon", AbilityName: matches[1], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := coatWeaponWithRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "coat_weapon", AbilityName: matches[1], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := bleedProfuselyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "bleed", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := protectedByRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "protected_by", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := hasBeenProtectedByRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "protected_by", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := youHaveBeenProtectedByRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "protected_by", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := genericFadeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "fade", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := staggerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stagger", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if strings.Contains(msg, " is fulfilled.") ||
		strings.Contains(msg, " skin ignites.") ||
		strings.Contains(msg, " begins to sway!") ||
		strings.Contains(msg, " limbs move slower!") ||
		strings.Contains(msg, " screams as poison burns their veins!") ||
		strings.Contains(msg, " are burning!") ||
		strings.Contains(msg, " returns to your legs.") ||
		strings.Contains(msg, " washes over you.") ||
		strings.Contains(msg, " flashes before your eyes.") ||
		strings.Contains(msg, " writhe in the grip of ") ||
		strings.Contains(msg, " slow down.") ||
		strings.Contains(msg, " hear the barking of ") {
		return &CombatEvent{EventFamily: "effect", EventType: "message", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := struckDownByWrathRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "wrath",
			Target:      normalizeName(matches[1]),
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := livingShieldRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "living_shield", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "effect", RawLine: rawLine}
	}

	if forceKnockbackRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "knockback", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if bonesAblazeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "bones_ablaze", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := radiateDivineStrengthRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "radiate_divine_strength", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := cloakShimmerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "cloak_shimmer", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := favorGodsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "favor_gods", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := handsGlowRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "hands_glow", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := auraGrowsColdRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "aura_cold", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := handAuraRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "hand_aura", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := thunderboltStrikeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "thunderbolt", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := youStruckByForceRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "force_struck", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := stunnedByGustRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stunned_gust", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := disarmedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "disarmed", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := spellFizzlesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "fizzle", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if wrathGodsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "wrath_gods", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feelsMuchBetterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "feels_better", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if sporesExpireRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "spores_expire", SourceKind: "effect", RawLine: rawLine}
	}

	if poisonSkinRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "poison_skin", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := envelopedByFlameRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "enveloped_flame", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if stoneFormRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "stone_form", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if elementalStormDepartsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "elemental_storm_departs", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := protectedCastRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "protected_cast",
			Actor:       normalizeName(matches[1]),
			Target:      "You",
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := sparkleSkinRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "sparkle_skin",
			Target:      normalizeName(matches[1]),
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := envelopedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "enveloped",
			Target:      normalizeName(matches[1]),
			AbilityName: matches[2],
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := surroundedAuraRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "surrounded_aura",
			Target:      normalizeName(matches[1]),
			AbilityName: matches[2],
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := bodyPulsesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "body_pulses",
			Target:      normalizeName(matches[1]),
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := auraSurroundsYouRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "aura_surrounds_you",
			Target:      "You",
			AbilityName: matches[1],
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if poisonDriesRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "poison_expires",
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if spiritLeavesRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "spirit_leaves",
			Target:      "You",
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := departsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "departs",
			AbilityName: matches[1],
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := fadesAwayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "fades_away",
			Target:      normalizeName(matches[1]),
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if defensesPiercedRe.MatchString(msg) {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "defenses_pierced",
			Target:      "You",
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := wincesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "wince",
			Target:      normalizeName(matches[1]),
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := bloodBoilsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "blood_boil",
			Target:      normalizeName(matches[1]),
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := resistantToRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "resistant",
			Target:      normalizeName(matches[1]),
			Special:     matches[2],
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := beginsChokeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "choke", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := burningRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "burning", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := staggerBackRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stagger_back", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := embersPulseRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "embers_pulse", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if embersFadeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "embers_fade", SourceKind: "effect", RawLine: rawLine}
	}

	if bloodPainRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "blood_pain", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := thrownBackwardsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "thrown_backwards", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feelsFasterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "feels_faster", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := letsLooseRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "lets_loose", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := cloakedBlessingRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "cloaked", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := bodyCoveredRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "body_covered", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := promisedRenewalRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "promised", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := palesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "pales", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := auraCoversHandRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "aura_covers_hand", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := writhesGripRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "writhes", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := lavaBlistersRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "lava_blisters", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feelsBlessingRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "feels_blessing", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if youStruckDownByWrathRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "wrath", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if lightningArcsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "lightning_arcs", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := partialAttentionRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "attention_partial", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := capturedAttentionRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "attention_captured", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := enthralledRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "enthralled", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := auraCoversHandLooseRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "aura_covers_hand", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := bloodSimmersRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "blood_simmers", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := ceasesProtectingRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "ceases_protecting", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "effect", RawLine: rawLine}
	}

	if beginsRainRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "rain_begin", SourceKind: "effect", RawLine: rawLine}
	}

	if mysticalPathRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "mystical_path", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := hasBeenPoisonedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "poisoned", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if frostSlamYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "frost_slam", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if iceSlamYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "ice_slam", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := frostSlamThemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "frost_slam", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if tanglingWeedsSlowRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "tangling_weeds", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if tanglingWeedsFadeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "tangling_weeds_fade", SourceKind: "effect", RawLine: rawLine}
	}

	if flamesExtinguishedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "flames_extinguished", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinStoneRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_stone", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := sinksIntoGroundRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "sink_ground", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsRegenerateRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "regenerate_begin", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := struckByForceRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "struck_by_force", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := restoredRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "restored", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := yawnsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "yawn", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := thrownBackwardsNoIsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "thrown_backwards", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := spiritGenericLeavesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "spirit_leaves", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if poisonRunCourseRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "poison_ended", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feelsBetterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "feels_better", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feverishRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "feverish", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := glancesNervouslyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "glances_nervously", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := fistBurstsFlameRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "fist_flame", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := corpseStillRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "corpse_still", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := experiencesQuickeningRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "quickening", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := animatesServantRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "animate_servant", Actor: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := invulnerableAvoidRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "invulnerable_avoid", Actor: normalizeName(matches[1]), Skill: matches[2], Target: "YOU", SourceKind: "effect", RawLine: rawLine}
	}

	if cantAttackInvulnerableRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "cant_attack_invulnerable", Actor: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinGlowsTintRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_glow", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinTurnsHardRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_harden", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := glancesNervouslyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "glances_nervously", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if magicForceRendsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "magic_force_rends", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if rootsFallRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "roots_fall", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := protectedFromRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "protected_from", Target: normalizeName(matches[1]), Special: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinSproutsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_sprouts", Target: normalizeName(matches[1]), Special: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := bathedInRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "bathed_in", Target: normalizeName(matches[1]), Special: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := mesmerizedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "mesmerized", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := slowsDownRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "slows_down", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := adheresGroundRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "adheres_ground", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := frostSlamThemSpiritsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "frost_slam", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if lightningSurgesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "lightning_surges", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := woundsDisappearRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "wounds_disappear", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := woundsTurnBlackRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "wounds_turn_black", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if frostDaggerYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "frost_dagger", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := writhesPainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "writhes_pain", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := runeCoatRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "rune_coat", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if poisonLeavesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "poison_leaves", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := bodyPulsesWithRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "body_pulses", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinGleamsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_gleams", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if godsInvulnerableRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "invulnerable", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := magicForceRendsTheirRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "magic_force_rends", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := eyesGlazeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "eyes_glaze", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := eyesGleamMadnessRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "eyes_gleam_madness", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinFreezesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_freezes", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := summonsSpiritRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "summons", Actor: normalizeName(matches[1]), Target: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := filledWithRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "filled_with", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := becomeOneWeaponsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "one_with_weapons", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := weaponsGleamRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "weapons_gleam", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feelsProtectedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "feels_protected", Target: normalizeName(matches[1]), Special: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinShinesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_shines", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := imageShimmersRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "image_shimmers", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinShimmersPowerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_shimmers", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinPeelsAwayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_peels", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := turnsIntoWolfRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "wolf_form", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if becomeLikeDeadRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "lich_form", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if callEarthRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "call_of_earth", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := gainsFlashInsightRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "flash_insight", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := staringNothingnessRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "staring_nothingness", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if coolBreezeMindRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "cool_breeze_mind", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := surroundedColdDarknessRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "surrounded", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := struckByLightningRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "struck_lightning", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := woundsHealRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "wounds_heal", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := stumblesHeadRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stumble_head", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := wavesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "waves", Actor: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := wavesAtRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "social", EventType: "wave", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "social", RawLine: rawLine}
	}

	if guardianSpiritReassuresRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "guardian_spirit", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if rageBerserkRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "rage_berserk", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if hotAirRiseRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "hot_air_rise", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if beginRegenerateYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "regenerate_begin", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if stoppedRegenerateRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "regenerate_stop", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := movementSlowWeedsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "tangling_weeds", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feelsVeryDispelledRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "dispelled", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if songInspirationRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "song_inspiration", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := channelsMagicFamiliarRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "channel_familiar", Actor: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := bloodIgnitesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "blood_ignites", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := struckWrathGodsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "wrath_gods", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := animatesUndeadServantRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "animate_servant", Actor: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := bodyCombustsLavaRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "body_combusts_lava", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := magicalSkinAbsorbsDamageRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "magical_skin_absorb_damage", Target: normalizeName(matches[1]), Actor: normalizeName(matches[2]), AbilityName: matches[3], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := missedNoteSongCloseRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "song_close_missed_note", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsMoveFasterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "move_faster_begin", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsMoveSpeedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "move_speed_begin", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := eyesGlowRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "eyes_glow", Target: normalizeName(matches[1]), Special: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := ensnaredRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "ensnared", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := frostShardYouRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stagger_slam", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := magicalSkinAbsorbsYourDamageRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "magical_skin_absorb_damage", Target: normalizeName(matches[1]), Actor: "You", AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if reallyHatePlaceRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "hate_place", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if perfectlyHiddenRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "hide_must_stand_still", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if resumeBreathingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "resume_breathing", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := isStruckRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "struck", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if debrisSmashesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "debris_smash", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if bramblesFallRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "brambles_fall", SourceKind: "effect", RawLine: rawLine}
	}

	if paranoidPartyRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "paranoia", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if cosmicFlareRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "cosmic_flare", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinGleamsGlowRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_gleams", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if jigEnergyRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "jig_energy", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := hissesStrikesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "hiss_strike", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := corpseFallsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "corpse_falls", Target: normalizeName(matches[1]), Special: matches[2], SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := feelsLittleBetterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "feels_little_better", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := doublesPainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "doubles_pain", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := healingTouchRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "healing_touch", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := coveredFlamesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "covered_flames", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinBlistersFireRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_blisters_fire", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := forceStruckRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "force_struck", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := lightningArcsThemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "lightning_arcs", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinSmoldersRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_smolders", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if ghoulCombustsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "combusts", Target: "A ghoul", SourceKind: "effect", RawLine: rawLine}
	}

	if magicForceRendsYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "magic_force_rends", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := combustsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "combusts", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := brainSmolderRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "brain_smolder", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := musclesBulgeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "muscles_bulge", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := mindSharpensRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "mind_sharpens", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if translucentArmorRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "translucent_armor", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if comeIntoFocusRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "focus_return", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := healingTouchActorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "healing_touch", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if burstStrengthRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "burst_strength", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinFreezesSimpleRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_freezes", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := stumblesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stumbles", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := smittenRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "smitten", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := fallenGroundRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "fallen_ground", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := imbuedWithSpiritRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "imbued_spirit", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := handsGainGlowRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "hands_glow", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsRadiateFavorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "radiate_divine_favor", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := createsPortalRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "creates_portal", Actor: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := createsMysticPortalRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "creates_portal", Actor: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := fadesLittleRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "fades_little", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := worldAnarchyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "world_anarchy", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := entrancedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "entranced", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := awakenedByRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "awakened", Target: normalizeName(matches[1]), Actor: normalizeName(matches[2]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := coatedArmorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "translucent_armor", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := weaponInstrumentRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "weapon_instrument", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := handsCoveredNimbusRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "hands_nimbus", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := stateOfRancorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "rancor", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := stateOfStoicismRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stoicism", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if youStoicismRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "stoicism", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinGoesNumbRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_numb", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if spiritBearBlessesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "spirit_bear_blessing", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if protectiveAuraSettlesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "protective_aura", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if spiritMonkeyLeavesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "spirit_monkey_fade", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := moveMoreGracefullyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "move_gracefully", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := scorpionRipsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "scorpion_spirit", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := swampHobbledRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "swamp_hobbled", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if spiritShieldSurroundsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "spirit_shield", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := cursedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "cursed", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := leaptUponRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "leapt_upon", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := coveredRagingEnergyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "raging_energy", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if doorFlavorRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "door_flavor", SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := acceleratedFrenzyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "accelerated_frenzy", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := torrentFireRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "torrent_fire", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := blinksConfusedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "confused", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if returnGroundRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "return_ground", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if scaleWolfLeavesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "scale_wolf_fade", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if innoruukRealmWarningRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "innoruuk_realm_warning", SourceKind: "flavor", RawLine: rawLine}
	}

	if hellishDimensionWarningRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "hellish_dimension_warning", SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := startsLimpingRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "limping", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feetWontBudgeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "rooted", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if feelStrangeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "strange_feeling", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := infusedPrimalElementsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "primal_elements", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsScreamRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "scream_begin", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := screamsAgonyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "screams_agony", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := turnsIntoBearRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "bear_form", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if shardIceYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "ice_shard", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := growsStrongerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "grows_stronger", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinFreezesOverRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_freezes", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := formPulsesRedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "form_pulses_red", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := formShimmersRedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "form_shimmers_red", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := infusedHatredRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "infused_hatred", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := lostDespairRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "despair", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsRadiateSimpleRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "radiate", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := mournsDeadRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "mourn_dead", Actor: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if magicalMendRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "healing", EventType: "mend_wounds", Actor: "You", SourceKind: "healing", RawLine: rawLine}
	}

	if matches := beginsMendRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "healing", EventType: "mend_begin", Actor: normalizeName(matches[1]), SourceKind: "healing", RawLine: rawLine}
	}

	if youSimmersFuryRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "simmers_fury", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if youRancorRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "rancor", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if magicalHammerRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "magical_hammer", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if energyFlamesDieRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "energy_flames_fade", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := shrieksPainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "shrieks_pain", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := infusedPainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "infused_pain", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if harpoonIcePiercesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "ice_harpoon", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if venomDripsAwayRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "venom_fade", SourceKind: "effect", RawLine: rawLine}
	}

	if poxRunCourseRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "pox_fade", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := markedWithRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "raid_mark", Target: normalizeName(matches[1]), Special: matches[2], SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := wondrousRapidityRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "wondrous_rapidity", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if ariaLiftsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "aria_lift", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinShredsRainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_shreds", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsSpinRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "spin_begin", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if stopFloatingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "stop_floating", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := judgmentGodsActorRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "judgment_gods", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := gapesAweRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "gapes_awe", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if youForceNatureRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "force_nature", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if keyDoorGroansRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "door_flavor", SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := purulentPustulesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "purulent_pustules", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if flamesDieDownRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "flames_fade", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := noLongerMarkedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "targeting", EventType: "raid_mark_removed", Target: normalizeName(matches[1]), SourceKind: "targeting", RawLine: rawLine}
	}

	if matches := iceShardsThemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "ice_shards", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if etherealLightPumpsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "ethereal_light", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := losesFightingEdgeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "fighting_edge_lost", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := blastedChlorophyllRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "chlorophyll_blast", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if stunnedByThunderRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "stunned_thunder", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if twistedLogicRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "twisted_logic", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if softMistRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "soft_mist", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if hatredBurnsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "hatred_burns", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := bloodSearedHatredRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "blood_seared_hatred", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := torrentOfRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "torrent", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if felineFeaturesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "feline_features", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := legsEntangledRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "entangled", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := entwinedRootsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "rooted", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := staggersBackStunnedPossessiveRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stunned", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := woundsFadeAwayRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "wounds_fade", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := coveredScintillatingFlamesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "scintillating_flames", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if scintillatingFlamesYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "scintillating_flames", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := healingPowerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "healing", EventType: "healing_power", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "healing", RawLine: rawLine}
	}

	if matches := skinShredsElementalRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "elemental_skin_shreds", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if bileWellsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "bile", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if healingWaterRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "healing", EventType: "healing_water", Target: "You", SourceKind: "healing", RawLine: rawLine}
	}

	if matches := spurtsBloodStillRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "blood_still", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := succumbsFlameRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "flame_enticement", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := encasedStaticPulseRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "static_pulse", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := corpseDiesMoreAboutRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "corpse_dies_more", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := diesMoreAboutRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "dies_more", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := attemptsKillYouRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "aggro", Actor: normalizeName(matches[1]), Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := woundsFesterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "wounds_fester", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if mimicNotChestRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "mimic_not_chest", SourceKind: "flavor", RawLine: rawLine}
	}

	if mimicCorpseCoinsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "mimic_coins", SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := corpseCeasesMoveRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "corpse_ceases_move", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if moldSporesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "mold_spores", SourceKind: "flavor", RawLine: rawLine}
	}

	if fireEngulfsYouRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "fire_engulf", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if ogreTrainerGreetingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "chat", EventType: "trainer_greeting", SourceKind: "chat", RawLine: rawLine}
	}

	if matches := imageShiftsFocusRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "image_shift_focus", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := meditativeTranceRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "meditative_trance", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := npcSpeaksToYouPeriodRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "speaks_to_you", Actor: normalizeName(matches[1]), Target: "You", SourceKind: "chat", RawLine: rawLine}
	}

	if matches := coveredStoneRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "stone_skin", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := foamsMouthRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "foams_mouth", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := shrinksRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "shrinks", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feelsDispelledRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "dispelled", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := encasedFireRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "encased_fire", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if youEncasedFireRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "encased_fire", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := imageFadesEdgesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "image_fades", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := faceGlowsRadiantlyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "face_glows", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if celestialLightRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "celestial_light", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := feelsLethargicRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "lethargic", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := consumedVerminRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "consumed_by_vermin", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := forceOfNatureRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "force_of_nature", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := protectiveAuraRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "protective_aura", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := avianPresenceRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "avian_presence", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := fallingInjuryRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "falling_injury", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := paleFearRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "pale_fear", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := hairStandsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "hair_stands", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := eyesFilledFlameRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "divine_purpose", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinBlistersBurnsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_blisters_burns", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if stoneDoorRumblesRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "door_rumbles", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := ratmanBloodClawsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "blood_claws", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := strengthenedByRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "strengthened", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := engulfedInRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "engulfed", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := surroundedInRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "surrounded", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := encasedFrostRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "encased_frost", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := consumedFlamesWildRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "consumed_flames_wild", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := coveredSwarmRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "covered_swarm", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := boundAreaRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "bound_area", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := overcomeSpellRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "overcome_spell", Target: "You", AbilityName: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsShiverViolentlyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "shiver_violently", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := fleshBeginsRotRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "flesh_rot", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := invulnerableAvoidSpecialRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "invulnerable_avoid", Actor: normalizeName(matches[1]), Skill: matches[2], Target: "You", Special: matches[3], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := takesBiteRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "eat", Actor: normalizeName(matches[1]), Target: matches[2], SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := divineWordsStaggerRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "divine_words_stagger", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := faceContortsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "face_contorts", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := growlsSpiritRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "spirit_form", Target: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := shiversAnticipationRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "shivers_anticipation", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := capturedAttentionApproachRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "capture_attention", Actor: normalizeName(matches[1]), Target: normalizeName(matches[2]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := panicsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "panic", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if youRadiateDivineStrengthRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "radiate_divine_strength", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := fliesBackwardsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "flies_backwards", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := brainMeltRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "brain_melt", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := frostShardThemRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "frost_shard", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if bonesPulseRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "bones_pulse", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := eyesDarkShadowsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "dark_shadows", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if youVanishEffectRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "vanish", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if judgmentGodsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "judgment_gods", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := hotWindRiseRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "hot_wind_rise", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := weaponsGlowRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "weapons_glow", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := blessingsWitherRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "blessings_wither", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := etherealLightRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "ethereal_light", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := actorVanishesCompletelyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "vanish", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := actorCoatsBladesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "ability", EventType: "coat_weapon", Actor: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "ability", RawLine: rawLine}
	}

	if matches := imageBlursRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "image_blur", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if youHaveBeenStruckRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "struck", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if gaspBreathRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "gasp_breath", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if stopGaspingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "stop_gasping", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := reelsPainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "reels_pain", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := donsChainmailRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "dons_chainmail", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := stepsIntoShadowsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "shadow_disappear", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := itemCommitMemoryRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "commit_memory", Target: matches[1], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := staggerDarkCurseRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "dark_curse_stagger", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := weakensRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "weakens", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if unbelievableStenchRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "unbelievable_stench", SourceKind: "flavor", RawLine: rawLine}
	}

	if foulSlimeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "foul_slime", SourceKind: "flavor", RawLine: rawLine}
	}

	if beginsSnowRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "snow_begin", SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := imageFadesShadowsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "image_fades_shadows", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if rageBloodRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "rage_bloodlust", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := clutchesChestRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "clutches_chest", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if stenchDecayRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "stench_decay", SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := screamsPainRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "screams_pain", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := beginsWalkFasterRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "walk_faster_begin", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := floatsAirRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "floats_air", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := snortsContemptRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "snorts_contempt", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if evilEggsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "evil_eggs", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := chantsHatredRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "chants_hatred", Actor: normalizeName(matches[1]), SourceKind: "chat", RawLine: rawLine}
	}

	if spiritualLightAuraRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "spiritual_light", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if burstSpeedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "burst_speed", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := simmersFuryRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "simmers_fury", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := holyEnergyBurnRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "holy_energy_burn", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := bonesSetAblazeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "bones_ablaze", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := yourMagicalSkinAbsorbsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "magical_skin_absorb_damage", Target: "You", Actor: normalizeName(matches[1]), AbilityName: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := risesChaoticallyRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "rises_chaotically", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := skinBlistersSimpleRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "skin_blisters", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := holyLightExplosionRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "holy_light_explosion", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if returnToLifeRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "return_to_life", Target: "You", SourceKind: "status", RawLine: rawLine}
	}

	if matches := takesDrinkRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "drink", Actor: normalizeName(matches[1]), Target: matches[2], SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := startsRetchRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "retch", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if summonCompanionRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "summon_companion", Actor: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if mendWoundsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "healing", EventType: "mend_wounds", Actor: "You", SourceKind: "healing", RawLine: rawLine}
	}

	if cannotSkillStunnedRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "status", EventType: "stunned_cannot_skill", Target: "You", SourceKind: "status", RawLine: rawLine}
	}

	if thistlesSkinRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "thistles_skin", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if bramblesSkinRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "brambles_skin", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if scarabBurrowsRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "effect", EventType: "scarab_burrow", Target: "You", SourceKind: "effect", RawLine: rawLine}
	}

	if matches := npcScowlsQuoteRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "chat", EventType: "scowls_quote", Actor: normalizeName(matches[1]), Target: "You", SourceKind: "chat", RawLine: rawLine}
	}

	if matches := hurtSelfRe.FindStringSubmatch(msg); matches != nil {
		amount, _ := strconv.Atoi(matches[1])
		return &CombatEvent{EventFamily: "damage", EventType: "self_harm", Actor: "You", Target: "You", Amount: amount, SourceKind: "damage", RawLine: rawLine}
	}

	if matches := clattersTurnsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "clatters_turns", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := corpseSplintersRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "corpse_splinters", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := youTakeDrinkRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "drink", Actor: "You", Target: matches[1], SourceKind: "flavor", RawLine: rawLine}
	}

	if refreshingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "flavor", EventType: "refreshing", Target: "You", SourceKind: "flavor", RawLine: rawLine}
	}

	if guildMasterGreetingRe.MatchString(msg) {
		return &CombatEvent{EventFamily: "chat", EventType: "guildmaster_greeting", SourceKind: "chat", RawLine: rawLine}
	}

	if matches := swoopsAttackRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "swoops_attack", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := actorGaspsBreathRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "gasp_breath", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := sighsTranquilityRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "tranquility", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := eyesTingleRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "eyes_tingle", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := handsDullGoldRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "hands_gold_glow", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := echoingHowlChargeRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "echoing_howl_charge", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := resumesPatrolKeyringRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "flavor", EventType: "patrol_resumes", Target: normalizeName(matches[1]), SourceKind: "flavor", RawLine: rawLine}
	}

	if matches := buffAppliedRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{
			EventFamily: "effect",
			EventType:   "buff_applied",
			Target:      normalizeName(matches[1]),
			Special:     matches[2],
			AbilityName: matches[3],
			SourceKind:  "effect",
			RawLine:     rawLine,
		}
	}

	if matches := genericLooksRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "looks", Target: normalizeName(matches[1]), Special: matches[2], SourceKind: "effect", RawLine: rawLine}
	}

	if matches := genericRagesRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "rage", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := genericAuraRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "aura", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	if matches := genericVoiceBoomsRe.FindStringSubmatch(msg); matches != nil {
		return &CombatEvent{EventFamily: "effect", EventType: "voice_booms", Target: normalizeName(matches[1]), SourceKind: "effect", RawLine: rawLine}
	}

	return nil
}
