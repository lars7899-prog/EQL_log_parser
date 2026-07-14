package parser

import "testing"

func TestParseBandageDeadLetterLines(t *testing.T) {
	tests := []struct {
		line      string
		eventType string
		special   string
	}{
		{
			line:      "[Thu Jun 25 13:26:41 2026] You must target a player to bandage.",
			eventType: "bandage_requires_player_target",
		},
		{
			line:      "[Thu Jun 25 13:26:44 2026] You begin to bandage yourself.",
			eventType: "bandage_begin",
		},
		{
			line:      "[Thu Jun 25 13:26:55 2026] The bandaging is complete.",
			eventType: "bandage_complete",
		},
		{
			line:      "[Thu Jun 25 13:51:22 2026] You cannot be bandaged past 70 percent of your max hit points. ",
			eventType: "bandage_self_cap",
			special:   "70",
		},
		{
			line:      "[Thu Jun 25 13:51:22 2026] You cannot bandage your target past 70 percent of their hit points. ",
			eventType: "bandage_target_cap",
			special:   "70",
		},
	}

	for _, tt := range tests {
		t.Run(tt.eventType, func(t *testing.T) {
			event := ParseCombatLine(tt.line)
			if event == nil {
				t.Fatalf("ParseCombatLine(%q) returned nil", tt.line)
			}
			if event.EventFamily != "healing" || event.EventType != tt.eventType {
				t.Fatalf("event = %s/%s, want healing/%s", event.EventFamily, event.EventType, tt.eventType)
			}
			if tt.eventType != "bandage_requires_player_target" && event.AbilityName != "Bandage" {
				t.Fatalf("AbilityName = %q, want Bandage", event.AbilityName)
			}
			if event.Special != tt.special {
				t.Fatalf("Special = %q, want %q", event.Special, tt.special)
			}
		})
	}
}
