package parser

// CombatEvent is the shared event envelope for every parsed log line.
// Some fields only apply to particular families, but keeping one shape makes
// the UI and later persistence/enrichment code simple while coverage is still
// evolving.
type CombatEvent struct {
	// EventFamily is the broad domain used for grouping: melee, damage, healing,
	// spell, casting, loot, merchant, inventory, effect, status, and so on.
	EventFamily string `json:"eventFamily"`

	// EventType is the specific action or outcome within the family.
	EventType string `json:"eventType"`

	// Actor is the entity responsible for the event when the log line names one.
	// Target is the entity or object acted on or affected by the event.
	Actor  string `json:"actor"`
	Target string `json:"target"`

	// Skill is a physical skill/weapon verb. AbilityName is a named spell,
	// discipline, song, AA, proc, or effect; item names should use Target.
	Skill       string `json:"skill"`
	AbilityName string `json:"abilityName"`

	// Amount is a parsed numeric value. DamageType is a damage school/cause.
	Amount     int    `json:"amount"`
	DamageType string `json:"damageType"`

	// SourceKind mirrors EventFamily unless a legacy UI grouping requires a
	// separate source bucket. Special is a short qualifier or secondary context
	// that does not fit the typed fields above.
	SourceKind string `json:"sourceKind"`
	Special    string `json:"special"`

	RawLine string `json:"rawLine"`
}
