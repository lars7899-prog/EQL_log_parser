package parser

import "testing"

func TestParserOrderingKeepsStructuredEventsAheadOfBroadFallbacks(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		eventFamily string
		eventType   string
	}{
		{
			name:        "non melee damage before broad prose",
			line:        "[Fri Jun 19 10:00:00 2026] YOU are burned by a fire giant wizard's Flame Shock for 455 points of non-melee damage!",
			eventFamily: "damage",
			eventType:   "non_melee",
		},
		{
			name:        "current zone before broad you are status",
			line:        "[Fri Jun 19 10:00:01 2026] You are currently in: Nagafen's Lair",
			eventFamily: "zone",
			eventType:   "current_zone",
		},
		{
			name:        "specific effect before broad you are status",
			line:        "[Fri Jun 19 10:00:02 2026] You are encased in fire.",
			eventFamily: "effect",
			eventType:   "encased_fire",
		},
		{
			name:        "merchant purchase before broad status fallback",
			line:        "[Fri Jun 19 10:00:03 2026] You purchased 1 Efreeti's Key from Key Master for .",
			eventFamily: "merchant",
			eventType:   "purchase",
		},
		{
			name:        "fallback status still works after specific status checks",
			line:        "[Fri Jun 19 10:00:04 2026] You are hungry.",
			eventFamily: "status",
			eventType:   "you_are",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := ParseCombatLine(tt.line)
			if event == nil {
				t.Fatalf("ParseCombatLine(%q) returned nil", tt.line)
			}
			if event.EventFamily != tt.eventFamily || event.EventType != tt.eventType {
				t.Fatalf("ParseCombatLine(%q) = %s/%s, want %s/%s", tt.line, event.EventFamily, event.EventType, tt.eventFamily, tt.eventType)
			}
		})
	}
}

func TestPragmaticPatternsAreRehomedToSharperFamilies(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		eventFamily string
		eventType   string
	}{
		{
			name:        "personal depot is inventory",
			line:        "[Fri Jun 19 10:01:00 2026] You have taken Bat Wing from your personal depot.",
			eventFamily: "inventory",
			eventType:   "personal_depot_take",
		},
		{
			name:        "item move restriction is inventory",
			line:        "[Fri Jun 19 10:01:01 2026] Large Bag cannot be moved into Small Bag because it is too big to fit.",
			eventFamily: "inventory",
			eventType:   "item_too_big",
		},
		{
			name:        "drowning is environment",
			line:        "[Fri Jun 19 10:01:02 2026] YOU are drowning!",
			eventFamily: "environment",
			eventType:   "drowning",
		},
		{
			name:        "trap text is environment",
			line:        "[Fri Jun 19 10:01:03 2026] A sharp rock falls from the low ceiling, banging you on the head! Why are you here again?",
			eventFamily: "environment",
			eventType:   "sharp_rock",
		},
		{
			name:        "spell purchase is merchant",
			line:        "[Fri Jun 19 10:01:04 2026] You purchased 1 Spell: Nullify Magic from Apostate Cakazu for 2 platinum.",
			eventFamily: "merchant",
			eventType:   "purchase_spell",
		},
		{
			name:        "stored corpse loot stays loot",
			line:        "[Fri Jun 19 10:01:05 2026] You looted an Amanita Phalloide from a jack o lantern's corpse and stored it in your tradeskill depot!",
			eventFamily: "loot",
			eventType:   "corpse_loot_stored",
		},
		{
			name:        "dragon hoard corpse loot stays loot",
			line:        "[Fri Jun 19 10:01:05 2026] You looted a Flaming Fist +2 from Unbound Flame's corpse and stored it in your Dragon Hoard.",
			eventFamily: "loot",
			eventType:   "corpse_loot_stored",
		},
		{
			name:        "created corpse loot stays loot",
			line:        "[Fri Jun 19 10:01:06 2026] You looted a Ringmail Gloves +1 from a dark boned skeleton's corpse to create a Ringmail Gloves +2",
			eventFamily: "loot",
			eventType:   "corpse_loot_created",
		},
		{
			name:        "no spell heal over time is healing",
			line:        "[Fri Jun 19 10:01:07 2026] The echo of healing healed Breaker over time for 54 hit points.",
			eventFamily: "healing",
			eventType:   "hot",
		},
		{
			name:        "bandage requires player target is healing status",
			line:        "[Fri Jun 19 10:01:08 2026] You must target a player to bandage.",
			eventFamily: "healing",
			eventType:   "bandage_requires_player_target",
		},
		{
			name:        "bandage begin is healing status",
			line:        "[Fri Jun 19 10:01:09 2026] You begin to bandage yourself.",
			eventFamily: "healing",
			eventType:   "bandage_begin",
		},
		{
			name:        "bandage complete is healing status",
			line:        "[Fri Jun 19 10:01:10 2026] The bandaging is complete.",
			eventFamily: "healing",
			eventType:   "bandage_complete",
		},
		{
			name:        "bandage self cap is healing status",
			line:        "[Fri Jun 19 10:01:11 2026] You cannot be bandaged past 70 percent of your max hit points. ",
			eventFamily: "healing",
			eventType:   "bandage_self_cap",
		},
		{
			name:        "bandage target cap is healing status",
			line:        "[Fri Jun 19 10:01:12 2026] You cannot bandage your target past 70 percent of their hit points. ",
			eventFamily: "healing",
			eventType:   "bandage_target_cap",
		},
		{
			name:        "map find mode auto zoom warning is system",
			line:        `[Mon Jun 22 12:50:43 2026] Manually zooming and panning is disabled when the map is in Find mode and the "Auto-Zoom" button is active.  If you wish to manually adjust the map while in Find mode, then uncheck the "Auto-Zoom" button or use the right click re-center.`,
			eventFamily: "system",
			eventType:   "map_find_mode_locked",
		},
		{
			name:        "cannot cast named spell on target is spell system",
			line:        "[Mon Jun 22 13:05:56 2026] You cannot cast Benevolence on Hierophant Sebanlea.",
			eventFamily: "spell_system",
			eventType:   "cannot_cast_on_target",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := ParseCombatLine(tt.line)
			if event == nil {
				t.Fatalf("ParseCombatLine(%q) returned nil", tt.line)
			}
			if event.EventFamily != tt.eventFamily || event.EventType != tt.eventType {
				t.Fatalf("ParseCombatLine(%q) = %s/%s, want %s/%s", tt.line, event.EventFamily, event.EventType, tt.eventFamily, tt.eventType)
			}
		})
	}
}

func TestClassifiableEntityNameExcludesPseudoEntities(t *testing.T) {
	for _, name := range []string{
		"Torklar Battlemaster's corpse",
		"Khrix Fritchoff's skin",
		"The echo of healing",
	} {
		if got := ClassifiableEntityName(name); got != "" {
			t.Fatalf("ClassifiableEntityName(%q) = %q, want empty", name, got)
		}
	}
}

func TestEventFieldSemantics(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		eventFamily string
		eventType   string
		actor       string
		target      string
		abilityName string
		special     string
	}{
		{
			name:        "non melee damage uses canonical you target",
			line:        "[Fri Jun 19 10:02:00 2026] YOU are burned by a fire giant wizard's Flame Shock for 455 points of non-melee damage!",
			eventFamily: "damage",
			eventType:   "non_melee",
			actor:       "a fire giant wizard",
			target:      "You",
			abilityName: "Flame Shock",
		},
		{
			name:        "trade item is special not ability",
			line:        "[Fri Jun 19 10:02:01 2026] You offered Bat Wing to Merchant Bob.",
			eventFamily: "trade",
			eventType:   "offer_item",
			actor:       "You",
			target:      "Merchant Bob",
			special:     "Bat Wing",
		},
		{
			name:        "target difficulty prose is special not ability",
			line:        "[Fri Jun 19 10:02:02 2026] a skeleton scowls at you, ready to attack -- looks like it would wipe the floor with you! (Lvl: 12)",
			eventFamily: "targeting",
			eventType:   "difficulty",
			target:      "a skeleton",
			special:     "looks like it would wipe the floor with you! (Lvl: 12)",
		},
		{
			name:        "chat channel label is special not target",
			line:        "[Fri Jun 19 10:02:03 2026] Kire tells General:2, 'hello there'",
			eventFamily: "chat",
			eventType:   "channel",
			actor:       "Kire",
			special:     "General:2",
		},
		{
			name:        "uppercase you is canonical target",
			line:        "[Fri Jun 19 10:02:04 2026] a death beetle hits YOU for 8 points of damage.",
			eventFamily: "melee",
			eventType:   "hit",
			actor:       "a death beetle",
			target:      "You",
		},
		{
			name:        "uppercase npc article is canonical actor",
			line:        "[Fri Jun 19 10:02:05 2026] A death beetle hits YOU for 8 points of damage.",
			eventFamily: "melee",
			eventType:   "hit",
			actor:       "a death beetle",
			target:      "You",
		},
		{
			name:        "you heal over time is hot not direct",
			line:        "[Fri Jun 19 10:02:06 2026] You healed Breaker over time for 21 (56) hit points by Echoing Light.",
			eventFamily: "healing",
			eventType:   "hot",
			actor:       "You",
			target:      "Breaker",
			abilityName: "Echoing Light",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := ParseCombatLine(tt.line)
			if event == nil {
				t.Fatalf("ParseCombatLine(%q) returned nil", tt.line)
			}
			if event.EventFamily != tt.eventFamily || event.EventType != tt.eventType {
				t.Fatalf("ParseCombatLine(%q) = %s/%s, want %s/%s", tt.line, event.EventFamily, event.EventType, tt.eventFamily, tt.eventType)
			}
			if event.Actor != tt.actor {
				t.Fatalf("Actor = %q, want %q", event.Actor, tt.actor)
			}
			if event.Target != tt.target {
				t.Fatalf("Target = %q, want %q", event.Target, tt.target)
			}
			if event.AbilityName != tt.abilityName {
				t.Fatalf("AbilityName = %q, want %q", event.AbilityName, tt.abilityName)
			}
			if event.Special != tt.special {
				t.Fatalf("Special = %q, want %q", event.Special, tt.special)
			}
		})
	}
}
