package db

import (
	"context"
	"math"
	"path/filepath"
	"testing"

	eqparser "EQParser/internal/parser"
)

func TestResetSessionDataPreservesActors(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "reset.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	line := "[Fri Jun 19 10:00:01 2026] You slash a death beetle for 42 points of damage."
	event := eqparser.ParseCombatLine(line)
	if err := store.SaveLine(context.Background(), "test.log", 1, line, event); err != nil {
		t.Fatalf("SaveLine: %v", err)
	}
	if err := store.SetManualClassification(context.Background(), "a death beetle", "npc"); err != nil {
		t.Fatalf("SetManualClassification: %v", err)
	}
	if err := store.ResetSessionData(context.Background()); err != nil {
		t.Fatalf("ResetSessionData: %v", err)
	}

	var rawLines, parsedEvents int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM raw_log_lines`).Scan(&rawLines); err != nil {
		t.Fatalf("count raw lines: %v", err)
	}
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM parsed_events`).Scan(&parsedEvents); err != nil {
		t.Fatalf("count parsed events: %v", err)
	}
	if rawLines != 0 || parsedEvents != 0 {
		t.Fatalf("transient rows remain: raw=%d parsed=%d", rawLines, parsedEvents)
	}
	entities, err := store.EntityClassifications(context.Background(), []string{"a death beetle"})
	if err != nil {
		t.Fatalf("EntityClassifications: %v", err)
	}
	if len(entities) != 1 || entities[0].Classification != "npc" {
		t.Fatalf("classification was not preserved: %#v", entities)
	}
}

func TestHistoricalNamedLootPersistsAcrossSessionReset(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "named-loot.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	line := "[Fri Jun 19 10:00:01 2026] You have looted Bone Chips from a death beetle's corpse."
	event := eqparser.ParseCombatLine(line)
	if event == nil {
		t.Fatal("expected loot event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 1, line, event); err != nil {
		t.Fatalf("SaveLine: %v", err)
	}
	if err := store.SetManualClassification(context.Background(), "a death beetle", "named_npc"); err != nil {
		t.Fatalf("SetManualClassification named: %v", err)
	}
	if err := store.ResetSessionData(context.Background()); err != nil {
		t.Fatalf("ResetSessionData: %v", err)
	}

	history, err := store.HistoricalNamedLoot(context.Background())
	if err != nil {
		t.Fatalf("HistoricalNamedLoot: %v", err)
	}
	if len(history) != 1 || history[0].NPC != "a death beetle" || len(history[0].Items) != 1 || history[0].Items[0].Name != "Bone Chips" {
		t.Fatalf("unexpected named loot history: %#v", history)
	}
	if err := store.SetManualClassification(context.Background(), "a death beetle", "npc"); err != nil {
		t.Fatalf("SetManualClassification npc: %v", err)
	}
	history, err = store.HistoricalNamedLoot(context.Background())
	if err != nil {
		t.Fatalf("HistoricalNamedLoot after correction: %v", err)
	}
	if len(history) != 0 {
		t.Fatalf("corrected NPC remained in named loot history: %#v", history)
	}
}

func TestStoreSavesParsedEventAndActorTargetStats(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	line := "[Fri Jun 19 10:00:00 2026] You slash a skeleton for 42 points of damage."
	event := eqparser.ParseCombatLine(line)
	if event == nil {
		t.Fatalf("expected parser event")
	}

	if err := store.SaveLine(context.Background(), "test.log", 1, line, event); err != nil {
		t.Fatalf("SaveLine: %v", err)
	}

	stats, err := store.ActorTargetStats(context.Background())
	if err != nil {
		t.Fatalf("ActorTargetStats: %v", err)
	}
	if stats.Actors != 1 {
		t.Fatalf("Actors = %d, want 1", stats.Actors)
	}
	if stats.Targets != 1 {
		t.Fatalf("Targets = %d, want 1", stats.Targets)
	}
}

func TestStoreCanonicalizesActorTargetNames(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] A death beetle hits YOU for 8 points of damage.",
		"[Fri Jun 19 10:00:01 2026] a death beetle hits YOU for 9 points of damage.",
	}

	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	var actorRows int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM actors WHERE name = 'a death beetle'`).Scan(&actorRows); err != nil {
		t.Fatalf("count canonical actor: %v", err)
	}
	if actorRows != 1 {
		t.Fatalf("canonical actor rows = %d, want 1", actorRows)
	}

	var targetRows int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM actors WHERE name = 'You'`).Scan(&targetRows); err != nil {
		t.Fatalf("count canonical target: %v", err)
	}
	if targetRows != 1 {
		t.Fatalf("canonical target rows = %d, want 1", targetRows)
	}
}

func TestStoreSessionMilestonesSummary(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You are currently in: West Karana",
		"[Fri Jun 19 10:00:01 2026] You have gained a level! Welcome to level 12!",
		"[Fri Jun 19 10:00:02 2026] You have slain a skeleton!",
		"[Fri Jun 19 10:00:03 2026] You have slain Torklar Battlemaster!",
		"[Fri Jun 19 10:00:04 2026] You have slain an Ancient Cyclops!",
		"[Fri Jun 19 10:00:05 2026] You have been slain by Terror!",
		"[Fri Jun 19 10:00:06 2026] You have entered North Karana.",
		"[Fri Jun 19 10:00:07 2026] You have entered East Karana.",
	}

	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	summary, err := store.SessionMilestonesSummary(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("SessionMilestonesSummary: %v", err)
	}
	if summary.LevelGains != 1 || summary.HighestLevel != "12" {
		t.Fatalf("level summary = %+v, want one gain to 12", summary)
	}
	if summary.Deaths != 1 {
		t.Fatalf("Deaths = %d, want 1", summary.Deaths)
	}
	if len(summary.ZonesVisited) != 3 || summary.ZonesVisited[0].Name != "East Karana" || summary.ZonesVisited[1].Name != "North Karana" || summary.ZonesVisited[2].Name != "West Karana" {
		t.Fatalf("ZonesVisited = %+v, want newest zones first", summary.ZonesVisited)
	}
	liveSummary, err := store.SessionMilestonesSummarySinceRawID(context.Background(), "test.log", 1)
	if err != nil {
		t.Fatalf("SessionMilestonesSummarySinceRawID: %v", err)
	}
	if len(liveSummary.ZonesVisited) != 3 || liveSummary.ZonesVisited[0].Name != "East Karana" || liveSummary.ZonesVisited[1].Name != "North Karana" || liveSummary.ZonesVisited[2].Name != "West Karana" {
		t.Fatalf("live ZonesVisited = %+v, want seeded zone plus newest live zones first", liveSummary.ZonesVisited)
	}
	if len(summary.NamedMobsKilled) != 2 || summary.NamedMobsKilled[0].Name != "an Ancient Cyclops" || summary.NamedMobsKilled[1].Name != "Torklar Battlemaster" {
		t.Fatalf("NamedMobsKilled = %+v, want newest named kill first", summary.NamedMobsKilled)
	}
	if len(summary.KillsByNPC) != 3 {
		t.Fatalf("KillsByNPC = %+v, want three kill targets", summary.KillsByNPC)
	}
}

func TestStoreEntityRegistryExcludesLootItemTargets(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lootLine := "[Fri Jun 19 10:00:00 2026] You have looted Bone Chips from a death beetle's corpse."
	lootEvent := eqparser.ParseCombatLine(lootLine)
	if lootEvent == nil {
		t.Fatalf("expected loot event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 1, lootLine, lootEvent); err != nil {
		t.Fatalf("SaveLine loot: %v", err)
	}

	stats, err := store.ActorTargetStats(context.Background())
	if err != nil {
		t.Fatalf("ActorTargetStats: %v", err)
	}
	if stats.Actors != 0 || stats.Targets != 0 {
		t.Fatalf("stats after loot item = %+v, want zero entity rows", stats)
	}

	stealLine := "[Fri Jun 19 10:00:01 2026] --Sneaky failed to steal from A death beetle.--"
	stealEvent := eqparser.ParseCombatLine(stealLine)
	if stealEvent == nil {
		t.Fatalf("expected steal event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 2, stealLine, stealEvent); err != nil {
		t.Fatalf("SaveLine steal: %v", err)
	}

	stats, err = store.ActorTargetStats(context.Background())
	if err != nil {
		t.Fatalf("ActorTargetStats: %v", err)
	}
	if stats.Actors != 1 || stats.Targets != 1 {
		t.Fatalf("stats after steal = %+v, want one actor and one target", stats)
	}
}

func TestStoreEntityRegistryExcludesHealingEntities(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	line := "[Fri Jun 19 10:00:00 2026] The echo of healing healed Breaker over time for 54 hit points."
	event := eqparser.ParseCombatLine(line)
	if event == nil {
		t.Fatalf("expected healing event")
	}
	if event.Target != "Breaker" {
		t.Fatalf("healing target = %q, want Breaker", event.Target)
	}
	if err := store.SaveLine(context.Background(), "test.log", 1, line, event); err != nil {
		t.Fatalf("SaveLine: %v", err)
	}

	stats, err := store.ActorTargetStats(context.Background())
	if err != nil {
		t.Fatalf("ActorTargetStats: %v", err)
	}
	if stats.Actors != 0 || stats.Targets != 0 {
		t.Fatalf("stats after healing = %+v, want no actor/target registry rows", stats)
	}
}

func TestStoreManualClassificationSetsConfidenceAndSource(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	if err := store.SetManualClassification(context.Background(), "Breaker", "player"); err != nil {
		t.Fatalf("SetManualClassification: %v", err)
	}

	entities, err := store.EntityClassifications(context.Background(), []string{"Breaker"})
	if err != nil {
		t.Fatalf("EntityClassifications: %v", err)
	}
	if len(entities) != 1 {
		t.Fatalf("entities len = %d, want 1", len(entities))
	}
	if entities[0].Classification != "player" {
		t.Fatalf("Classification = %q, want player", entities[0].Classification)
	}
	if entities[0].Confidence != 1 {
		t.Fatalf("Confidence = %f, want 1", entities[0].Confidence)
	}
	if entities[0].Source != "manual" {
		t.Fatalf("Source = %q, want manual", entities[0].Source)
	}
}

func TestStoreChannelChatSilentlyClassifiesPlayer(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	line := "[Fri Jun 19 10:00:00 2026] Trogdor tells General:2, 'mostly people did not keep a main inventory slot open'"
	event := eqparser.ParseCombatLine(line)
	if event == nil {
		t.Fatalf("expected parser event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 1, line, event); err != nil {
		t.Fatalf("SaveLine: %v", err)
	}

	stats, err := store.ActorTargetStats(context.Background())
	if err != nil {
		t.Fatalf("ActorTargetStats: %v", err)
	}
	if stats.Actors != 0 || stats.Targets != 0 {
		t.Fatalf("stats = %+v, want no gameplay actor/target counts", stats)
	}

	entities, err := store.EntityClassifications(context.Background(), []string{"Trogdor"})
	if err != nil {
		t.Fatalf("EntityClassifications: %v", err)
	}
	if len(entities) != 1 {
		t.Fatalf("entities len = %d, want 1", len(entities))
	}
	if entities[0].Classification != "player" {
		t.Fatalf("Classification = %q, want player", entities[0].Classification)
	}
	if entities[0].Confidence != 0.99 {
		t.Fatalf("Confidence = %f, want 0.99", entities[0].Confidence)
	}
	if entities[0].Source != "chat_channel" {
		t.Fatalf("Source = %q, want chat_channel", entities[0].Source)
	}
}

func TestStoreChannelChatDoesNotOverrideManualClassification(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	if err := store.SetManualClassification(context.Background(), "Trogdor", "npc"); err != nil {
		t.Fatalf("SetManualClassification: %v", err)
	}

	line := "[Fri Jun 19 10:00:00 2026] Trogdor tells General:2, 'mostly people did not keep a main inventory slot open'"
	event := eqparser.ParseCombatLine(line)
	if event == nil {
		t.Fatalf("expected parser event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 1, line, event); err != nil {
		t.Fatalf("SaveLine: %v", err)
	}

	entities, err := store.EntityClassifications(context.Background(), []string{"Trogdor"})
	if err != nil {
		t.Fatalf("EntityClassifications: %v", err)
	}
	if entities[0].Classification != "npc" || entities[0].Confidence != 1 || entities[0].Source != "manual" {
		t.Fatalf("entity = %+v, want manual npc unchanged", entities[0])
	}
}

func TestStoreImportSeedClassificationsUsesConfidenceRules(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	if err := store.SetManualClassification(context.Background(), "Keeper", "player"); err != nil {
		t.Fatalf("SetManualClassification: %v", err)
	}
	if _, err := store.db.ExecContext(
		context.Background(),
		`INSERT INTO actors (
			name, classification, classification_confidence, classification_source
		) VALUES ('a beetle', 'unknown', 0, '')`,
	); err != nil {
		t.Fatalf("insert unknown actor: %v", err)
	}

	result, err := store.ImportSeedClassifications(context.Background(), []SeedClassification{
		{Name: "a beetle", Classification: "npc", Confidence: 0.75, Source: "seed_file"},
		{Name: "Keeper", Classification: "npc", Confidence: 0.75, Source: "seed_file"},
		{Name: "a warder", Classification: "npc_pet", Confidence: 0.75, Source: "seed_file"},
	})
	if err != nil {
		t.Fatalf("ImportSeedClassifications: %v", err)
	}
	if result.Loaded != 1 || result.Updated != 1 || result.Skipped != 1 {
		t.Fatalf("result = %+v, want 1 loaded / 1 updated / 1 skipped", result)
	}

	entities, err := store.EntityClassifications(context.Background(), []string{"a beetle", "Keeper", "a warder"})
	if err != nil {
		t.Fatalf("EntityClassifications: %v", err)
	}
	byName := map[string]EntityClassification{}
	for _, entity := range entities {
		byName[entity.Name] = entity
	}
	if byName["a beetle"].Classification != "npc" || byName["a beetle"].Confidence != 0.75 || byName["a beetle"].Source != "seed_file" {
		t.Fatalf("a beetle = %+v, want npc seed classification", byName["a beetle"])
	}
	if byName["Keeper"].Classification != "player" || byName["Keeper"].Confidence != 1 || byName["Keeper"].Source != "manual" {
		t.Fatalf("Keeper = %+v, want manual classification preserved", byName["Keeper"])
	}
	if byName["a warder"].Classification != "npc_pet" || byName["a warder"].Confidence != 0.75 || byName["a warder"].Source != "seed_file" {
		t.Fatalf("a warder = %+v, want npc_pet seed classification", byName["a warder"])
	}
}

func TestStoreLootSummaryPivotsDropsAndTotalsCurrency(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You looted a Cloth Sleeves +1 from a greater skeleton's corpse and sold it for 3 copper.",
		"[Fri Jun 19 10:00:01 2026] You have looted Bone Chips from a greater skeleton's corpse.",
		"[Fri Jun 19 10:00:02 2026] You have looted Bone Chips from a death beetle's corpse.",
		"[Fri Jun 19 10:00:03 2026] You receive 1 platinum, 2 gold, 3 silver and 4 copper from the corpse.",
		"[Fri Jun 19 10:00:04 2026] You receive 2 platinum from Captain Rohand for the Dark Mail Gauntlets(s).",
		"[Fri Jun 19 10:00:05 2026] You looted an Amanita Phalloide from a jack o lantern's corpse and stored it in your tradeskill depot!",
		"[Fri Jun 19 10:00:06 2026] You looted a Ringmail Gloves +1 from a dark boned skeleton's corpse to create a Ringmail Gloves +2",
		"[Fri Jun 19 10:00:07 2026] You looted 2 Bone Chips from a greater skeleton's corpse.",
		"[Fri Jun 19 10:00:08 2026] You looted a Bone Chips from a death beetle's corpse.",
		"[Fri Jun 19 10:00:09 2026] You looted 2 Gargoyle Eye from a death beetle's corpse.",
		"[Fri Jun 19 10:00:10 2026] You looted a Gargoyle Eye from a greater skeleton's corpse.",
		"[Fri Jun 19 10:00:11 2026] You looted a Flaming Fist +2 from Unbound Flame's corpse and stored it in your Dragon Hoard.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	summary, err := store.LootSummary(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("LootSummary: %v", err)
	}
	if summary.TotalDrops != 12 || summary.UniqueItems != 6 {
		t.Fatalf("summary = %+v, want 12 drops and 6 unique items", summary)
	}
	if summary.CurrencyCopper != 3237 || summary.Currency != "3 pp 2 gp 3 sp 7 cp" || summary.CurrencyEvents != 3 {
		t.Fatalf("currency = %d %q events=%d, want 3237 / 3 pp 2 gp 3 sp 7 cp / 3", summary.CurrencyCopper, summary.Currency, summary.CurrencyEvents)
	}
	if len(summary.ByNPC) != 5 || summary.ByNPC[0].NPC != "a greater skeleton" || summary.ByNPC[0].TotalDrops != 5 {
		t.Fatalf("ByNPC = %+v, want greater skeleton first with 5 drops", summary.ByNPC)
	}
	if len(summary.ByItem) != 6 || summary.ByItem[0].Item != "Bone Chips" || summary.ByItem[0].TotalDrops != 5 || summary.ByItem[0].NPCCount != 2 {
		t.Fatalf("ByItem = %+v, want Bone Chips first with 5 drops across 2 NPCs", summary.ByItem)
	}
	if !lootSummaryHasDrop(summary, "a jack o lantern", "Amanita Phalloide", 1) {
		t.Fatalf("summary = %+v, want tradeskill depot corpse drop under jack o lantern", summary)
	}
	if !lootSummaryHasDrop(summary, "a death beetle", "Gargoyle Eye", 2) {
		t.Fatalf("summary = %+v, want quantity loot under death beetle", summary)
	}
	if !lootSummaryHasDrop(summary, "a greater skeleton", "Gargoyle Eye", 1) {
		t.Fatalf("summary = %+v, want article-normalized loot under greater skeleton", summary)
	}
	if !lootSummaryHasDrop(summary, "a dark boned skeleton", "Ringmail Gloves +1", 1) {
		t.Fatalf("summary = %+v, want merged loot source under dark boned skeleton", summary)
	}
	if !lootSummaryHasDrop(summary, "Unbound Flame", "Flaming Fist +2", 1) {
		t.Fatalf("summary = %+v, want dragon hoard corpse drop under Unbound Flame", summary)
	}
}

func TestStoreChatSummaryGroupsMessagesNewestFirst(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] Trogdor tells General:2, 'first channel message'",
		"[Fri Jun 19 10:00:01 2026] Lanab tells the group, 'group message'",
		"[Fri Jun 19 10:00:02 2026] Trogdor tells General:2, 'newest channel message'",
		"[Fri Jun 19 10:00:03 2026] Cazic-Thule shouts, 'shout message'",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	summary, err := store.ChatSummary(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("ChatSummary: %v", err)
	}
	if summary.TotalMessages != 4 {
		t.Fatalf("TotalMessages = %d, want 4", summary.TotalMessages)
	}
	general := findChatGroup(summary.Sources, "General:2")
	if general == nil {
		t.Fatalf("sources = %+v, want General:2 group", summary.Sources)
	}
	if general.Count != 2 || len(general.Messages) != 2 {
		t.Fatalf("General:2 = %+v, want two messages", general)
	}
	if general.Messages[0].Message != "Trogdor tells General:2, 'newest channel message'" {
		t.Fatalf("messages = %+v, want newest channel message first", general.Messages)
	}
	if findChatGroup(summary.Sources, "Group") == nil || findChatGroup(summary.Sources, "Shout") == nil {
		t.Fatalf("sources = %+v, want group and shout buckets", summary.Sources)
	}
}

func lootSummaryHasDrop(summary LootSummary, npcName string, itemName string, count int) bool {
	for _, npc := range summary.ByNPC {
		if npc.NPC != npcName {
			continue
		}
		for _, item := range npc.Items {
			if item.Name == itemName && item.Count == count {
				return true
			}
		}
	}
	return false
}

func TestStoreCombatEncountersGroupsDamageByTimeGap(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a death beetle for 10 points of damage.",
		"[Fri Jun 19 10:00:05 2026] You kick a death beetle for 20 points of damage.",
		"[Fri Jun 19 10:00:12 2026] You slash a skeleton for 30 points of damage.",
	}

	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 2 {
		t.Fatalf("encounters len = %d, want 2: %+v", len(encounters), encounters)
	}
	if encounters[0].TotalDamage != 30 {
		t.Fatalf("first total damage = %d, want 30", encounters[0].TotalDamage)
	}
	if encounters[0].PrimaryTarget != "a death beetle" {
		t.Fatalf("first primary target = %q, want a death beetle", encounters[0].PrimaryTarget)
	}
	if encounters[0].DurationSeconds != 5 {
		t.Fatalf("first duration = %d, want 5", encounters[0].DurationSeconds)
	}
	if len(encounters[0].Actors) != 1 || encounters[0].Actors[0].Actor != "You" || encounters[0].Actors[0].Damage != 30 {
		t.Fatalf("first actors = %+v, want You with 30 damage", encounters[0].Actors)
	}
	if math.Abs(encounters[0].Actors[0].DPS-6) > 0.001 {
		t.Fatalf("first actor DPS = %f, want 6", encounters[0].Actors[0].DPS)
	}
	if encounters[1].TotalDamage != 30 || encounters[1].PrimaryTarget != "a skeleton" {
		t.Fatalf("second encounter = %+v, want 30 damage against a skeleton", encounters[1])
	}
}

func TestStoreCombatEncountersMissesKeepFightAlive(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a death beetle for 10 points of damage.",
		"[Fri Jun 19 10:00:05 2026] a death beetle tries to hit YOU, but misses!",
		"[Fri Jun 19 10:00:11 2026] Lanab slash a death beetle for 20 points of damage.",
	}

	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters len = %d, want 1: %+v", len(encounters), encounters)
	}
	if encounters[0].DurationSeconds != 11 {
		t.Fatalf("duration = %d, want 11", encounters[0].DurationSeconds)
	}
	if encounters[0].TotalDamage != 30 {
		t.Fatalf("total damage = %d, want 30", encounters[0].TotalDamage)
	}
	if len(encounters[0].Actors) != 2 {
		t.Fatalf("actors = %+v, want only damage actors while miss keeps fight alive", encounters[0].Actors)
	}
}

func TestStoreCombatEncountersTracksMeleeLandedAndAttemptedBySource(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a death beetle for 10 points of damage.",
		"[Fri Jun 19 10:00:02 2026] You try to slash a death beetle, but miss!",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	source := encounters[0].Actors[0].Sources[0]
	if !source.IsMelee || !source.HasAccuracy || source.Landed != 1 || source.Attempted != 2 || math.Abs(source.Accuracy-50) > 0.001 {
		t.Fatalf("source = %+v, want melee source with 1 landed / 2 attempted / 50%% accuracy", source)
	}
}

func TestStoreCombatEncountersTracksCriticalRateBySource(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a skeleton for 10 points of damage. (Critical)",
		"[Fri Jun 19 10:00:01 2026] You slash a skeleton for 10 points of damage.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 || len(encounters[0].Actors) != 1 || len(encounters[0].Actors[0].Sources) != 1 {
		t.Fatalf("encounters = %+v, want one actor/source", encounters)
	}
	source := encounters[0].Actors[0].Sources[0]
	if source.Name != "slash" || !source.HasCritRate || source.Criticals != 1 || math.Abs(source.CritRate-50) > 0.001 {
		t.Fatalf("source = %+v, want slash with 1 critical / 50%% crit rate", source)
	}
}

func TestStoreCombatEncountersNormalizesMeleeSkillSources(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] a dry bone skeleton bashes You for 3 points of damage.",
		"[Fri Jun 19 10:00:02 2026] a dry bone skeleton tries to bash You, but misses!",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 || len(encounters[0].Actors) != 1 || len(encounters[0].Actors[0].Sources) != 1 {
		t.Fatalf("encounters = %+v, want one actor/source", encounters)
	}
	source := encounters[0].Actors[0].Sources[0]
	if source.Name != "bash" || source.Landed != 1 || source.Attempted != 2 {
		t.Fatalf("source = %+v, want bash with 1 landed / 2 attempted", source)
	}
}

func TestStoreCombatEncountersSkipsNonDamagingOnlyEncounters(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You begin casting Root.",
		"[Fri Jun 19 10:00:01 2026] Your Root spell is interrupted.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 0 {
		t.Fatalf("encounters = %+v, want no fight for non-damaging casts only", encounters)
	}
}

func TestStoreCombatEncountersTracksSpellCastAccuracy(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You begin casting Choke.",
		"[Fri Jun 19 10:00:01 2026] You hit a death beetle for 35 points of poison damage by Choke.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	source := encounters[0].Actors[0].Sources[0]
	if source.Name != "Choke" || !source.HasAccuracy || source.Landed != 1 || source.Attempted != 1 || math.Abs(source.Accuracy-100) > 0.001 {
		t.Fatalf("source = %+v, want Choke with 1 landed / 1 attempted / 100%% accuracy", source)
	}
	if len(source.Instances) < 2 || source.Instances[0].Target != "a death beetle" {
		t.Fatalf("instances = %+v, want casting begin target inferred from spell hit", source.Instances)
	}
}

func TestStoreCombatEncountersDoesNotInferInterruptedCastTarget(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You begin casting Choke.",
		"[Fri Jun 19 10:00:01 2026] Your Choke spell is interrupted.",
		"[Fri Jun 19 10:00:02 2026] You begin casting Choke.",
		"[Fri Jun 19 10:00:03 2026] You hit a death beetle for 35 points of poison damage by Choke.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	source := encounters[0].Actors[0].Sources[0]
	if len(source.Instances) != 4 {
		t.Fatalf("instances = %+v, want all begin/interrupt/hit rows retained", source.Instances)
	}
	if source.Instances[0].Target != "" {
		t.Fatalf("first interrupted begin target = %q, want empty", source.Instances[0].Target)
	}
	if source.Instances[2].Target != "a death beetle" {
		t.Fatalf("second begin target = %q, want inferred death beetle", source.Instances[2].Target)
	}
}

func TestStoreCombatEncountersCountsCompletedSpellBeginsAsAttempts(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You begin casting Choke.",
		"[Fri Jun 19 10:00:01 2026] a death beetle resisted your Choke!",
		"[Fri Jun 19 10:00:05 2026] You begin casting Choke.",
		"[Fri Jun 19 10:00:06 2026] You hit a death beetle for 35 points of poison damage by Choke.",
		"[Fri Jun 19 10:00:10 2026] You begin casting Choke.",
		"[Fri Jun 19 10:00:11 2026] Your Choke spell is interrupted.",
		"[Fri Jun 19 10:00:15 2026] You begin casting Choke.",
		"[Fri Jun 19 10:00:16 2026] You hit a death beetle for 35 points of poison damage by Choke.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 || len(encounters[0].Actors) != 1 || len(encounters[0].Actors[0].Sources) != 1 {
		t.Fatalf("encounters = %+v, want one actor/source", encounters)
	}
	source := encounters[0].Actors[0].Sources[0]
	if source.Name != "Choke" || !source.HasAccuracy || source.Landed != 2 || source.Attempted != 3 || math.Abs(source.Accuracy-66.6666667) > 0.001 {
		t.Fatalf("source = %+v, want Choke with 2 landed / 3 completed attempts / 66.7%% accuracy", source)
	}
	if len(source.Instances) != len(lines) {
		t.Fatalf("instances = %+v, want all begin/outcome/interrupt rows retained", source.Instances)
	}
}

func TestStoreCombatEncountersAssumesUnresolvedCompletedCastsLanded(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a skeleton for 10 points of damage.",
		"[Fri Jun 19 10:00:00 2026] You begin casting Walking Sleep.",
		"[Fri Jun 19 10:00:05 2026] You begin casting Walking Sleep.",
		"[Fri Jun 19 10:00:05 2026] Your Walking Sleep spell is interrupted.",
		"[Fri Jun 19 10:00:10 2026] You begin casting Walking Sleep.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 || len(encounters[0].Actors) != 1 || len(encounters[0].Actors[0].Sources) != 2 {
		t.Fatalf("encounters = %+v, want one actor with Walking Sleep plus slash sources", encounters)
	}
	source := findSource(encounters[0].Actors[0].Sources, "Walking Sleep")
	if source == nil {
		t.Fatalf("sources = %+v, want Walking Sleep source", encounters[0].Actors[0].Sources)
	}
	if source.Name != "Walking Sleep" || !source.HasAccuracy || source.Landed != 2 || source.Attempted != 2 || math.Abs(source.Accuracy-100) > 0.001 {
		t.Fatalf("source = %+v, want Walking Sleep with 2 landed / 2 completed attempts / 100%% accuracy", source)
	}
	if len(source.Instances) != len(lines)-1 {
		t.Fatalf("instances = %+v, want all begin/interrupt rows retained", source.Instances)
	}
}

func TestStoreCombatEncountersExcludesKnownHealingCasts(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You begin casting Echoing Light.",
		"[Fri Jun 19 10:00:01 2026] You begin casting Healing.",
		"[Fri Jun 19 10:00:02 2026] You begin casting Light Healing.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 0 {
		t.Fatalf("encounters = %+v, want no DPS encounter for healing cast", encounters)
	}
}

func TestStoreCombatEncountersAggregatesHealingEvents(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a skeleton for 10 points of damage.",
		"[Fri Jun 19 10:00:01 2026] You begin casting Echoing Light.",
		"[Fri Jun 19 10:00:02 2026] You healed You for 50 hit points by Echoing Light. (critical)",
		"[Fri Jun 19 10:00:02 2026] Cleric healed You for 25 hit points by Light.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters = %+v, want one encounter", encounters)
	}
	if encounters[0].TotalHealing != 75 || len(encounters[0].HealingActors) != 2 {
		t.Fatalf("encounter = %+v, want 75 healing across two actors", encounters[0])
	}
	source := findSource(encounters[0].HealingActors[0].Sources, "Echoing Light")
	if source == nil {
		t.Fatalf("healing actors = %+v, want Echoing Light source", encounters[0].HealingActors)
	}
	if source.Landed != 1 || source.Attempted != 1 || math.Abs(source.CritRate-100) > 0.001 {
		t.Fatalf("source = %+v, want 1 landed / 1 cast / 100%% crit", source)
	}
	if len(source.Instances) < 2 || source.Instances[0].Target != "You" {
		t.Fatalf("instances = %+v, want healing cast target inferred from heal result", source.Instances)
	}
}

func TestStoreCombatEncountersSkipsHealingOnlyEncounters(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You healed Breaker for 535 hit points by Symbol of Naltron.",
		"[Fri Jun 19 10:00:02 2026] You healed Breaker for 260 hit points by Armor of the Faithful.",
		"[Fri Jun 19 10:00:03 2026] You healed Breaker for 255 hit points by Resolution.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 0 {
		t.Fatalf("encounters = %+v, want no healing-only fights", encounters)
	}
}

func TestStoreCombatEncountersMapsPromisedRenewalCastsToTriggerHealing(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Thu May 28 21:55:55 2026] You slash a skeleton for 10 points of damage.",
		"[Thu May 28 21:55:56 2026] You begin casting Promised Renewal.",
		"[Thu May 28 21:56:01 2026] You slash a skeleton for 1 point of damage.",
		"[Thu May 28 21:56:06 2026] You slash a skeleton for 1 point of damage.",
		"[Thu May 28 21:56:11 2026] You slash a skeleton for 1 point of damage.",
		"[Thu May 28 21:56:16 2026] You slash a skeleton for 1 point of damage.",
		"[Thu May 28 21:56:21 2026] You slash a skeleton for 1 point of damage.",
		"[Thu May 28 21:56:26 2026] You slash a skeleton for 1 point of damage.",
		"[Thu May 28 21:56:31 2026] You slash a skeleton for 1 point of damage.",
		"[Thu May 28 21:56:36 2026] You slash a skeleton for 1 point of damage.",
		"[Thu May 28 21:56:40 2026] You healed Breaker for 2558 (12600) hit points by Promised Renewal Trigger I. (Critical)",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters = %+v, want one encounter", encounters)
	}
	if source := findSource(encounters[0].Actors[0].Sources, "Promised Renewal"); source != nil {
		t.Fatalf("damage sources = %+v, Promised Renewal should be healing-only", encounters[0].Actors[0].Sources)
	}
	healingSource := findSource(encounters[0].HealingActors[0].Sources, "Promised Renewal")
	if healingSource == nil {
		t.Fatalf("healing actors = %+v, want Promised Renewal source", encounters[0].HealingActors)
	}
	if healingSource.Landed != 1 || healingSource.Attempted != 1 || healingSource.Damage != 2558 || math.Abs(healingSource.CritRate-100) > 0.001 {
		t.Fatalf("healing source = %+v, want 1 cast / 1 landed / 100%% crit / 2558 healing", healingSource)
	}
	if len(healingSource.Instances) < 2 || healingSource.Instances[0].Target != "Breaker" {
		t.Fatalf("instances = %+v, want delayed healing cast target inferred from trigger", healingSource.Instances)
	}
}

func TestStoreCombatEncountersDoesNotInferInterruptedHealingCastTarget(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a skeleton for 10 points of damage.",
		"[Fri Jun 19 10:00:01 2026] You begin casting Echoing Light.",
		"[Fri Jun 19 10:00:02 2026] Your Echoing Light spell is interrupted.",
		"[Fri Jun 19 10:00:03 2026] You begin casting Echoing Light.",
		"[Fri Jun 19 10:00:04 2026] You healed Breaker for 50 hit points by Echoing Light.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	source := findSource(encounters[0].HealingActors[0].Sources, "Echoing Light")
	if source == nil {
		t.Fatalf("healing actors = %+v, want Echoing Light source", encounters[0].HealingActors)
	}
	if len(source.Instances) != 3 {
		t.Fatalf("instances = %+v, want first cast, second cast, heal result", source.Instances)
	}
	if source.Instances[0].Target != "" {
		t.Fatalf("first interrupted healing cast target = %q, want empty", source.Instances[0].Target)
	}
	if source.Instances[1].Target != "Breaker" {
		t.Fatalf("second healing cast target = %q, want Breaker", source.Instances[1].Target)
	}
}

func TestStoreCombatEncountersSkipsUnknownSourceOnlyDamage(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	line := "[Fri Jun 19 10:00:00 2026] a death beetle has taken 7 damage from Sicken."
	event := eqparser.ParseCombatLine(line)
	if event == nil {
		t.Fatalf("expected parser event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 1, line, event); err != nil {
		t.Fatalf("SaveLine: %v", err)
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 0 {
		t.Fatalf("encounters = %+v, want no unknown-source-only fight", encounters)
	}
}

func TestStoreCombatEncountersKeepsUnknownSourceDamageInsideKnownFight(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a death beetle for 10 points of damage.",
		"[Fri Jun 19 10:00:01 2026] a death beetle has taken 7 damage from Sicken.",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters = %+v, want one known fight", encounters)
	}
	if findActor(encounters[0].Actors, "Unknown source") == nil {
		t.Fatalf("actors = %+v, want unknown-source damage retained inside known fight", encounters[0].Actors)
	}
}

func TestStoreCombatEncountersAttributesYourDotTicksToYou(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] a death beetle has taken 7 damage from your Sicken.",
		"[Fri Jun 19 10:00:03 2026] a death beetle resisted your Sicken!",
	}
	for idx, line := range lines {
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			t.Fatalf("expected parser event for %q", line)
		}
		if err := store.SaveLine(context.Background(), "test.log", idx+1, line, event); err != nil {
			t.Fatalf("SaveLine: %v", err)
		}
	}

	encounters, err := store.CombatEncounters(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("CombatEncounters: %v", err)
	}
	if len(encounters) != 1 || len(encounters[0].Actors) != 1 {
		t.Fatalf("encounters = %+v, want one encounter with one actor", encounters)
	}
	actor := encounters[0].Actors[0]
	if actor.Actor != "You" || actor.Damage != 7 {
		t.Fatalf("actor = %+v, want You with 7 damage", actor)
	}
	if len(actor.Sources) != 1 || actor.Sources[0].Name != "Sicken" {
		t.Fatalf("sources = %+v, want Sicken source", actor.Sources)
	}
	if len(actor.Sources[0].Instances) != 2 {
		t.Fatalf("instances = %+v, want tick plus resist", actor.Sources[0].Instances)
	}
}

func TestStoreCombatEncountersCanStartAfterRawLineID(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	oldLine := "[Fri Jun 19 10:00:00 2026] You slash a skeleton for 42 points of damage."
	oldEvent := eqparser.ParseCombatLine(oldLine)
	if oldEvent == nil {
		t.Fatalf("expected parser event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 1, oldLine, oldEvent); err != nil {
		t.Fatalf("SaveLine old: %v", err)
	}

	afterOld, err := store.MaxRawLineID(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("MaxRawLineID: %v", err)
	}

	newLine := "[Fri Jun 19 10:00:01 2026] You slash a death beetle for 8 points of damage."
	newEvent := eqparser.ParseCombatLine(newLine)
	if newEvent == nil {
		t.Fatalf("expected parser event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 2, newLine, newEvent); err != nil {
		t.Fatalf("SaveLine new: %v", err)
	}

	encounters, err := store.CombatEncountersSinceRawID(context.Background(), "test.log", afterOld)
	if err != nil {
		t.Fatalf("CombatEncountersSinceRawID: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters len = %d, want 1: %+v", len(encounters), encounters)
	}
	if encounters[0].TotalDamage != 8 || encounters[0].PrimaryTarget != "a death beetle" {
		t.Fatalf("encounter = %+v, want only new death beetle damage", encounters[0])
	}
}

func findSource(sources []EncounterDamageSource, name string) *EncounterDamageSource {
	for idx := range sources {
		if sources[idx].Name == name {
			return &sources[idx]
		}
	}
	return nil
}

func findActor(actors []EncounterActorTotal, name string) *EncounterActorTotal {
	for idx := range actors {
		if actors[idx].Actor == name {
			return &actors[idx]
		}
	}
	return nil
}

func findChatGroup(groups []ChatGroup, name string) *ChatGroup {
	for idx := range groups {
		if groups[idx].Name == name {
			return &groups[idx]
		}
	}
	return nil
}
