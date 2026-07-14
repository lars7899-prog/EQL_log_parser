package main

import (
	eventdb "EQParser/internal/db"
	eqparser "EQParser/internal/parser"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSelectingNewLiveLogStopsPreviousTail(t *testing.T) {
	app := NewApp()
	dir := t.TempDir()
	first := filepath.Join(dir, "eqlog_First.txt")
	second := filepath.Join(dir, "eqlog_Second.txt")
	if err := os.WriteFile(first, nil, 0o600); err != nil {
		t.Fatalf("WriteFile first: %v", err)
	}
	if err := os.WriteFile(second, nil, 0o600); err != nil {
		t.Fatalf("WriteFile second: %v", err)
	}

	if _, err := app.StartLiveTail(first); err != nil {
		t.Fatalf("StartLiveTail: %v", err)
	}
	if _, err := app.SetLiveLogFile(second); err != nil {
		t.Fatalf("SetLiveLogFile: %v", err)
	}

	file, err := os.OpenFile(first, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("OpenFile first: %v", err)
	}
	if _, err := file.WriteString("[Fri Jun 19 10:00:01 2026] You slash a death beetle for 42 points of damage.\n"); err != nil {
		file.Close()
		t.Fatalf("WriteString first: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close first: %v", err)
	}
	time.Sleep(350 * time.Millisecond)

	status := app.GetLiveTailStatus()
	if status.Running {
		t.Fatal("tail remained running after selecting a new log")
	}
	if status.LogPath != second {
		t.Fatalf("LogPath = %q, want %q", status.LogPath, second)
	}
	if status.TotalLines != 0 {
		t.Fatalf("TotalLines = %d, old tail updated the new selection", status.TotalLines)
	}
}

func TestLiveTailRestartsOnNewLog(t *testing.T) {
	app := NewApp()
	dir := t.TempDir()
	first := filepath.Join(dir, "eqlog_First.txt")
	second := filepath.Join(dir, "eqlog_Second.txt")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatalf("WriteFile %s: %v", path, err)
		}
	}

	if _, err := app.StartLiveTail(first); err != nil {
		t.Fatalf("StartLiveTail first: %v", err)
	}
	if _, err := app.StopLiveTail(); err != nil {
		t.Fatalf("StopLiveTail first: %v", err)
	}
	if _, err := app.SetLiveLogFile(second); err != nil {
		t.Fatalf("SetLiveLogFile second: %v", err)
	}
	if _, err := app.StartLiveTail(second); err != nil {
		t.Fatalf("StartLiveTail second: %v", err)
	}
	defer app.StopLiveTail()

	file, err := os.OpenFile(second, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("OpenFile second: %v", err)
	}
	if _, err := file.WriteString("[Fri Jun 19 10:00:01 2026] You slash a death beetle for 42 points of damage.\n"); err != nil {
		file.Close()
		t.Fatalf("WriteString second: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close second: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		status := app.GetLiveTailStatus()
		if status.TotalLines == 1 {
			if status.ParsedLines != 1 {
				t.Fatalf("ParsedLines = %d, want 1", status.ParsedLines)
			}
			if status.LogPath != second {
				t.Fatalf("LogPath = %q, want %q", status.LogPath, second)
			}
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("replacement tail did not process appended line: %#v", app.GetLiveTailStatus())
}

func TestRestartLiveSessionResetsCountersAndKeepsTailing(t *testing.T) {
	app := NewApp()
	path := filepath.Join(t.TempDir(), "eqlog_Test.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := app.StartLiveTail(path); err != nil {
		t.Fatalf("StartLiveTail: %v", err)
	}
	app.processLiveLine(deadLetterPath(path), "[Fri Jun 19 10:00:01 2026] You slash a death beetle for 42 points of damage.")

	status, err := app.RestartLiveSession()
	if err != nil {
		t.Fatalf("RestartLiveSession: %v", err)
	}
	defer app.StopLiveTail()
	if !status.Running {
		t.Fatal("tail was not running after session restart")
	}
	if status.LogPath != path {
		t.Fatalf("LogPath = %q, want %q", status.LogPath, path)
	}
	if status.TotalLines != 0 || status.ParsedLines != 0 {
		t.Fatalf("session counters were not reset: %#v", status)
	}
}

func TestAnalyzeLogClearsPreviousLiveSessionState(t *testing.T) {
	app := NewApp()
	store, err := eventdb.Open(filepath.Join(t.TempDir(), "archive.db"))
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}
	defer store.Close()
	app.store = store
	app.liveStatus = LiveTailStatus{LogPath: "live.log", DeadLetterPath: "live.deadletter.txt", TotalLines: 53, ParsedLines: 53}
	app.liveSessionStarted = true

	archivePath := filepath.Join(t.TempDir(), "archive.txt")
	line := "[Fri Jun 19 10:00:01 2026] You slash a death beetle for 42 points of damage.\n"
	if err := os.WriteFile(archivePath, []byte(line), 0o600); err != nil {
		t.Fatalf("WriteFile archive: %v", err)
	}
	if _, err := app.AnalyzeLog(archivePath); err != nil {
		t.Fatalf("AnalyzeLog: %v", err)
	}

	status := app.GetLiveTailStatus()
	if status.TotalLines != 0 || status.ParsedLines != 0 {
		t.Fatalf("live counters survived archive load: %#v", status)
	}
	if app.liveSessionStarted {
		t.Fatal("live session remained active after archive load")
	}
	if status.LogPath != "live.log" {
		t.Fatalf("selected live log was not preserved: %q", status.LogPath)
	}
}

func TestLiveTailProcessesCompleteLinesAndDeadLettersUnknowns(t *testing.T) {
	app := NewApp()
	deadPath := filepath.Join(t.TempDir(), "eqlog.deadletter.txt")

	remainder := app.processLiveChunk(deadPath, "[Fri May 29 21:50:59 2026] You must wait 5 minutes between switching zones using /pickzone. Remaining wait: 281 seconds.\n")
	if remainder != "" {
		t.Fatalf("unexpected remainder after complete line: %q", remainder)
	}

	remainder = app.processLiveChunk(deadPath, "[Fri Jun 19 10:00:00 2026] Totally new")
	if remainder == "" {
		t.Fatalf("expected partial line to remain buffered")
	}

	remainder = app.processLiveChunk(deadPath, remainder+" mystery text.\n")
	if remainder != "" {
		t.Fatalf("unexpected remainder after completing partial line: %q", remainder)
	}

	status := app.GetLiveTailStatus()
	if status.TotalLines != 2 {
		t.Fatalf("TotalLines = %d, want 2", status.TotalLines)
	}
	if status.ParsedLines != 1 {
		t.Fatalf("ParsedLines = %d, want 1", status.ParsedLines)
	}
	if status.UnknownLines != 1 {
		t.Fatalf("UnknownLines = %d, want 1", status.UnknownLines)
	}

	data, err := os.ReadFile(deadPath)
	if err != nil {
		t.Fatalf("ReadFile(deadPath): %v", err)
	}
	if !strings.Contains(string(data), "Totally new mystery text.") {
		t.Fatalf("dead letter file did not contain unknown line: %q", string(data))
	}
}

func TestLiveTailEntityListsExcludeLootItems(t *testing.T) {
	app := NewApp()
	deadPath := filepath.Join(t.TempDir(), "eqlog.deadletter.txt")

	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:00 2026] You have looted Bone Chips from a death beetle's corpse.")
	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:01 2026] You slash a death beetle for 42 points of damage.")

	status := app.GetLiveTailStatus()
	if status.TargetsFound != 1 {
		t.Fatalf("TargetsFound = %d, want 1", status.TargetsFound)
	}
	if len(status.TargetNames) != 1 || status.TargetNames[0] != "a death beetle" {
		t.Fatalf("TargetNames = %#v, want only a death beetle", status.TargetNames)
	}
}

func TestLiveTailEntityListsExcludeChatChannels(t *testing.T) {
	app := NewApp()
	deadPath := filepath.Join(t.TempDir(), "eqlog.deadletter.txt")

	app.liveActors = map[string]struct{}{
		"General:2":             {},
		"General:2 tells group": {},
		"General":               {},
		"NewPlayers:1":          {},
		"NewPlayers channel":    {},
		"Your Shalee":           {},
		"Breaker":               {},
	}
	app.liveTargets = map[string]struct{}{
		"himself": {},
	}
	app.liveStatus.ActorNames = []string{"General:2", "General:2 tells group", "General", "NewPlayers:1", "NewPlayers channel", "Your Shalee", "Breaker"}
	app.liveStatus.TargetNames = []string{"himself"}
	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:00 2026] General:2 tells the group, 'not an entity'")
	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:01 2026] You slash a death beetle for 42 points of damage.")
	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:02 2026] NewPlayers:1 tells the group, 'also not an entity'")
	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:03 2026] \u200eNewPlayers:1 tells the group, 'hidden marker not an entity'")

	status := app.GetLiveTailStatus()
	for _, name := range status.ActorNames {
		if name == "General:2" || name == "General:2 tells group" || name == "General" || name == "NewPlayers:1" || name == "NewPlayers channel" || name == "Your Shalee" {
			t.Fatalf("ActorNames contained non-entity label: %#v", status.ActorNames)
		}
	}
	if len(status.ActorNames) != 2 || status.ActorNames[0] != "Breaker" || status.ActorNames[1] != "You" {
		t.Fatalf("ActorNames = %#v, want Breaker and You", status.ActorNames)
	}
	for _, name := range status.TargetNames {
		if name == "General:2" || name == "NewPlayers:1" || name == "himself" {
			t.Fatalf("TargetNames contained non-entity label: %#v", status.TargetNames)
		}
	}
}

func TestLiveTailEntityListsExcludeChannelChatSpeakers(t *testing.T) {
	app := NewApp()
	deadPath := filepath.Join(t.TempDir(), "eqlog.deadletter.txt")

	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:00 2026] Trogdor tells General:2, 'yeah mostly people did not keep a main inventory slot open'")
	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:01 2026] Oakpine tells General:2, 'o lord lmao'")
	app.processLiveLine(deadPath, "[Fri Jun 19 10:00:02 2026] You slash a death beetle for 42 points of damage.")

	status := app.GetLiveTailStatus()
	for _, name := range status.ActorNames {
		if name == "Trogdor" || name == "Oakpine" {
			t.Fatalf("ActorNames contained channel chat speaker: %#v", status.ActorNames)
		}
	}
}

func TestGetCombatEncountersUsesLiveSessionBoundary(t *testing.T) {
	store, err := eventdb.Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	oldLine := "[Fri Jun 19 10:00:00 2026] You slash a skeleton for 42 points of damage."
	oldEvent := eqparser.ParseCombatLine(oldLine)
	if oldEvent == nil {
		t.Fatalf("expected old parser event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 1, oldLine, oldEvent); err != nil {
		t.Fatalf("SaveLine old: %v", err)
	}
	startID, err := store.MaxRawLineID(context.Background(), "test.log")
	if err != nil {
		t.Fatalf("MaxRawLineID: %v", err)
	}

	newLine := "[Fri Jun 19 10:00:01 2026] You slash a death beetle for 8 points of damage."
	newEvent := eqparser.ParseCombatLine(newLine)
	if newEvent == nil {
		t.Fatalf("expected new parser event")
	}
	if err := store.SaveLine(context.Background(), "test.log", 2, newLine, newEvent); err != nil {
		t.Fatalf("SaveLine new: %v", err)
	}
	if err := store.SetManualClassification(context.Background(), "You", "player"); err != nil {
		t.Fatalf("SetManualClassification: %v", err)
	}

	app := NewApp()
	app.store = store
	app.liveStatus.LogPath = "test.log"
	app.liveStartID = startID
	app.liveSessionStarted = true

	encounters, err := app.GetCombatEncounters("test.log")
	if err != nil {
		t.Fatalf("GetCombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters len = %d, want 1: %+v", len(encounters), encounters)
	}
	if encounters[0].TotalDamage != 8 || encounters[0].PrimaryTarget != "a death beetle" {
		t.Fatalf("encounter = %+v, want only current session death beetle damage", encounters[0])
	}
	if encounters[0].OutgoingDamage != 8 || encounters[0].IncomingDamage != 0 {
		t.Fatalf("encounter = %+v, want current session damage bucketed as outgoing", encounters[0])
	}
}

func TestGetCombatEncountersUsesHighestOutgoingDamageTarget(t *testing.T) {
	store, err := eventdb.Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash a weak add for 5 points of damage.",
		"[Fri Jun 19 10:00:01 2026] You slash EVIL Boss for 50 points of damage.",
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
	if err := store.SetManualClassification(context.Background(), "You", "player"); err != nil {
		t.Fatalf("SetManualClassification: %v", err)
	}

	app := NewApp()
	app.store = store

	encounters, err := app.GetCombatEncounters("test.log")
	if err != nil {
		t.Fatalf("GetCombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters len = %d, want 1: %+v", len(encounters), encounters)
	}
	if encounters[0].PrimaryTarget != "EVIL Boss" {
		t.Fatalf("PrimaryTarget = %q, want EVIL Boss", encounters[0].PrimaryTarget)
	}
}

func TestGetCombatEncountersSortsNewestFirst(t *testing.T) {
	store, err := eventdb.Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []string{
		"[Fri Jun 19 10:00:00 2026] You slash an old skeleton for 10 points of damage.",
		"[Fri Jun 19 10:00:10 2026] You slash a new skeleton for 10 points of damage.",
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
	if err := store.SetManualClassification(context.Background(), "You", "player"); err != nil {
		t.Fatalf("SetManualClassification: %v", err)
	}

	app := NewApp()
	app.store = store

	encounters, err := app.GetCombatEncounters("test.log")
	if err != nil {
		t.Fatalf("GetCombatEncounters: %v", err)
	}
	if len(encounters) != 2 {
		t.Fatalf("encounters len = %d, want 2: %+v", len(encounters), encounters)
	}
	if encounters[0].PrimaryTarget != "a new skeleton" || encounters[1].PrimaryTarget != "an old skeleton" {
		t.Fatalf("encounters = %+v, want newest encounter first", encounters)
	}
}

func TestGetCombatEncountersNormalizesHealingTargets(t *testing.T) {
	store, err := eventdb.Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []eventdb.ParsedLine{
		{LogFile: "test.log", LineNumber: 1, RawLine: "[Fri Jun 19 10:00:00 2026] You slash a skeleton for 10 points of damage.", Event: eqparser.ParseCombatLine("[Fri Jun 19 10:00:00 2026] You slash a skeleton for 10 points of damage.")},
		{LogFile: "test.log", LineNumber: 2, RawLine: "[Fri Jun 19 10:00:01 2026] You healed Breaker over time for 21 hit points by Echoing Light.", Event: &eqparser.CombatEvent{EventFamily: "healing", EventType: "hot", Actor: "You", Target: "Breaker over time", Amount: 21, AbilityName: "Echoing Light", SourceKind: "healing", RawLine: "[Fri Jun 19 10:00:01 2026] You healed Breaker over time for 21 hit points by Echoing Light."}},
		{LogFile: "test.log", LineNumber: 3, RawLine: "[Fri Jun 19 10:00:02 2026] You healed Breaker for 30 hit points by Echoing Light.", Event: eqparser.ParseCombatLine("[Fri Jun 19 10:00:02 2026] You healed Breaker for 30 hit points by Echoing Light.")},
		{LogFile: "test.log", LineNumber: 4, RawLine: "[Fri Jun 19 10:00:03 2026] You healed breaker for 14 hit points by Echoing Light.", Event: &eqparser.CombatEvent{EventFamily: "healing", EventType: "direct", Actor: "You", Target: "breaker", Amount: 14, AbilityName: "Echoing Light", SourceKind: "healing", RawLine: "[Fri Jun 19 10:00:03 2026] You healed breaker for 14 hit points by Echoing Light."}},
		{LogFile: "test.log", LineNumber: 5, RawLine: "[Fri Jun 19 10:00:04 2026] Cleric healed himself for 25 hit points by Light Healing.", Event: eqparser.ParseCombatLine("[Fri Jun 19 10:00:04 2026] Cleric healed himself for 25 hit points by Light Healing.")},
		{LogFile: "test.log", LineNumber: 6, RawLine: "[Fri Jun 19 10:00:05 2026] Cleric healed you for 15 hit points by Light Healing.", Event: eqparser.ParseCombatLine("[Fri Jun 19 10:00:05 2026] Cleric healed you for 15 hit points by Light Healing.")},
	}
	if err := store.SaveLines(context.Background(), lines); err != nil {
		t.Fatalf("SaveLines: %v", err)
	}
	if err := store.SetManualClassification(context.Background(), "You", "player"); err != nil {
		t.Fatalf("SetManualClassification You: %v", err)
	}

	app := NewApp()
	app.store = store

	encounters, err := app.GetCombatEncounters("test.log")
	if err != nil {
		t.Fatalf("GetCombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters len = %d, want 1: %+v", len(encounters), encounters)
	}
	targets := encounters[0].HealingTargets
	if findIncomingTarget(targets, "Breaker") == nil || findIncomingTarget(targets, "Breaker over time") != nil {
		t.Fatalf("healing targets = %+v, want Breaker and no Breaker over time", targets)
	}
	if breaker := findIncomingTarget(targets, "Breaker"); breaker == nil || breaker.Damage != 65 {
		t.Fatalf("Breaker target = %+v, want 65 healing", breaker)
	}
	if findIncomingTarget(targets, "breaker") != nil {
		t.Fatalf("healing targets = %+v, want no lowercase breaker", targets)
	}
	if findIncomingTarget(targets, "Cleric") == nil || findIncomingTarget(targets, "himself") != nil {
		t.Fatalf("healing targets = %+v, want Cleric and no himself", targets)
	}
	if findIncomingTarget(targets, "You") == nil || findIncomingTarget(targets, "you") != nil {
		t.Fatalf("healing targets = %+v, want You and no lowercase you", targets)
	}
}

func TestGetCombatEncountersNormalizesYouToInferredPlayerForHealing(t *testing.T) {
	store, err := eventdb.Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	logFile := filepath.Join("logs", "eqlog_Breaker_test.txt")
	lines := []eventdb.ParsedLine{
		{LogFile: logFile, LineNumber: 1, RawLine: "[Fri Jun 19 10:00:00 2026] You slash a skeleton for 10 points of damage.", Event: eqparser.ParseCombatLine("[Fri Jun 19 10:00:00 2026] You slash a skeleton for 10 points of damage.")},
		{LogFile: logFile, LineNumber: 2, RawLine: "[Fri Jun 19 10:00:01 2026] You healed you for 20 hit points by Light Healing.", Event: &eqparser.CombatEvent{EventFamily: "healing", EventType: "direct", Actor: "You", Target: "you", Amount: 20, AbilityName: "Light Healing", SourceKind: "healing", RawLine: "[Fri Jun 19 10:00:01 2026] You healed you for 20 hit points by Light Healing."}},
		{LogFile: logFile, LineNumber: 3, RawLine: "[Fri Jun 19 10:00:02 2026] You healed Breaker over time for 15 hit points by Echoing Light.", Event: &eqparser.CombatEvent{EventFamily: "healing", EventType: "hot", Actor: "You", Target: "Breaker over time", Amount: 15, AbilityName: "Echoing Light", SourceKind: "healing", RawLine: "[Fri Jun 19 10:00:02 2026] You healed Breaker over time for 15 hit points by Echoing Light."}},
	}
	if err := store.SaveLines(context.Background(), lines); err != nil {
		t.Fatalf("SaveLines: %v", err)
	}
	if err := store.SetManualClassification(context.Background(), "You", "player"); err != nil {
		t.Fatalf("SetManualClassification You: %v", err)
	}

	app := NewApp()
	app.store = store

	encounters, err := app.GetCombatEncounters(logFile)
	if err != nil {
		t.Fatalf("GetCombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters len = %d, want 1: %+v", len(encounters), encounters)
	}
	if len(encounters[0].HealingActors) != 1 || encounters[0].HealingActors[0].Actor != "Breaker" {
		t.Fatalf("healing actors = %+v, want single Breaker actor", encounters[0].HealingActors)
	}
	if target := findIncomingTarget(encounters[0].HealingTargets, "Breaker"); target == nil || target.Damage != 35 {
		t.Fatalf("Breaker healing target = %+v, want 35 healing", target)
	}
	if findIncomingTarget(encounters[0].HealingTargets, "You") != nil || findIncomingTarget(encounters[0].HealingTargets, "you") != nil {
		t.Fatalf("healing targets = %+v, want no You/you split", encounters[0].HealingTargets)
	}
}

func TestGetSessionSummaryAggregatesProgressionCurrencyDamageAndHealing(t *testing.T) {
	store, err := eventdb.Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	logFile := filepath.Join("logs", "eqlog_Breaker_test.txt")
	lines := []eventdb.ParsedLine{
		{LogFile: logFile, LineNumber: 1, RawLine: "[Fri Jun 19 10:00:00 2026] You gain experience! (1.25%)", Event: &eqparser.CombatEvent{EventFamily: "experience", EventType: "gain", Special: "1.25%", SourceKind: "experience", RawLine: "[Fri Jun 19 10:00:00 2026] You gain experience! (1.25%)"}},
		{LogFile: logFile, LineNumber: 2, RawLine: "[Fri Jun 19 10:00:10 2026] You have gained an ability point! You now have 3 ability points.", Event: &eqparser.CombatEvent{EventFamily: "ability", EventType: "ability_point", Actor: "You", Special: "3", SourceKind: "ability", RawLine: "[Fri Jun 19 10:00:10 2026] You have gained an ability point! You now have 3 ability points."}},
		{LogFile: logFile, LineNumber: 3, RawLine: "[Fri Jun 19 10:00:20 2026] You receive 1 platinum 2 gold.", Event: &eqparser.CombatEvent{EventFamily: "loot", EventType: "money", Actor: "You", Special: "1 platinum 2 gold", SourceKind: "loot", RawLine: "[Fri Jun 19 10:00:20 2026] You receive 1 platinum 2 gold."}},
		{LogFile: logFile, LineNumber: 4, RawLine: "[Fri Jun 19 10:00:30 2026] You slash a skeleton for 40 points of damage.", Event: eqparser.ParseCombatLine("[Fri Jun 19 10:00:30 2026] You slash a skeleton for 40 points of damage.")},
		{LogFile: logFile, LineNumber: 5, RawLine: "[Fri Jun 19 10:00:31 2026] You healed you for 20 hit points by Light Healing.", Event: &eqparser.CombatEvent{EventFamily: "healing", EventType: "direct", Actor: "You", Target: "you", Amount: 20, AbilityName: "Light Healing", SourceKind: "healing", RawLine: "[Fri Jun 19 10:00:31 2026] You healed you for 20 hit points by Light Healing."}},
		{LogFile: logFile, LineNumber: 6, RawLine: "[Fri Jun 19 10:00:32 2026] a skeleton hits YOU for 15 points of damage.", Event: eqparser.ParseCombatLine("[Fri Jun 19 10:00:32 2026] a skeleton hits YOU for 15 points of damage.")},
	}
	if err := store.SaveLines(context.Background(), lines); err != nil {
		t.Fatalf("SaveLines: %v", err)
	}
	if err := store.SetManualClassification(context.Background(), "You", "player"); err != nil {
		t.Fatalf("SetManualClassification You: %v", err)
	}

	app := NewApp()
	app.store = store

	summary, err := app.GetSessionSummary(logFile)
	if err != nil {
		t.Fatalf("GetSessionSummary: %v", err)
	}
	if summary.PlayerName != "Breaker" {
		t.Fatalf("PlayerName = %q, want Breaker", summary.PlayerName)
	}
	if summary.ExperiencePercent != 1.25 || summary.ExperienceEvents != 1 || summary.AAPoints != 1 {
		t.Fatalf("progression summary = %+v, want 1.25 exp, 1 event, 1 AA", summary)
	}
	if summary.CurrencyCopper != 1200 {
		t.Fatalf("CurrencyCopper = %d, want 1200", summary.CurrencyCopper)
	}
	if summary.FriendlyDamage != 40 || summary.FriendlyHealing != 20 {
		t.Fatalf("damage/healing = %d/%d, want 40/20", summary.FriendlyDamage, summary.FriendlyHealing)
	}
	if summary.IncomingDamage != 15 {
		t.Fatalf("IncomingDamage = %d, want 15", summary.IncomingDamage)
	}
	if target := findIncomingTarget(summary.IncomingTargets, "Breaker"); target == nil || target.Damage != 15 {
		t.Fatalf("summary Breaker incoming target = %+v, want 15", target)
	}
	if len(summary.HealingActors) != 1 || summary.HealingActors[0].Actor != "Breaker" {
		t.Fatalf("HealingActors = %+v, want Breaker", summary.HealingActors)
	}
	if target := findIncomingTarget(summary.HealingTargets, "Breaker"); target == nil || target.Damage != 20 {
		t.Fatalf("summary Breaker healing target = %+v, want 20", target)
	}
}

func TestGetCombatEncountersSkipsZeroDamageUnknownIncomingTargets(t *testing.T) {
	store, err := eventdb.Open(filepath.Join(t.TempDir(), "eqparser.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	lines := []eventdb.ParsedLine{
		{LogFile: "test.log", LineNumber: 1, RawLine: "[Fri Jun 19 10:00:00 2026] a pledge familiar hits YOU for 10 points of damage.", Event: &eqparser.CombatEvent{EventFamily: "melee", EventType: "hit", Actor: "a pledge familiar", Target: "You", Amount: 10, Skill: "hits", SourceKind: "melee", RawLine: "[Fri Jun 19 10:00:00 2026] a pledge familiar hits YOU for 10 points of damage."}},
		{LogFile: "test.log", LineNumber: 2, RawLine: "[Fri Jun 19 10:00:01 2026] a pledge familiar begins casting Root.", Event: &eqparser.CombatEvent{EventFamily: "casting", EventType: "npc_begin", Actor: "a pledge familiar", AbilityName: "Root", SourceKind: "casting", RawLine: "[Fri Jun 19 10:00:01 2026] a pledge familiar begins casting Root."}},
	}
	if err := store.SaveLines(context.Background(), lines); err != nil {
		t.Fatalf("SaveLines: %v", err)
	}
	if err := store.SetManualClassification(context.Background(), "You", "player"); err != nil {
		t.Fatalf("SetManualClassification You: %v", err)
	}
	if err := store.SetManualClassification(context.Background(), "a pledge familiar", "npc"); err != nil {
		t.Fatalf("SetManualClassification familiar: %v", err)
	}

	app := NewApp()
	app.store = store

	encounters, err := app.GetCombatEncounters("test.log")
	if err != nil {
		t.Fatalf("GetCombatEncounters: %v", err)
	}
	if len(encounters) != 1 {
		t.Fatalf("encounters len = %d, want 1: %+v", len(encounters), encounters)
	}
	if target := findIncomingTarget(encounters[0].IncomingTargets, "You"); target == nil || target.Damage != 10 {
		t.Fatalf("incoming You target = %+v, want 10 damage", target)
	}
	if target := findIncomingTarget(encounters[0].IncomingTargets, "Unknown target"); target != nil {
		t.Fatalf("unexpected zero-damage Unknown target bucket: %+v", target)
	}
}

func findIncomingTarget(targets []EncounterIncomingTarget, name string) *EncounterIncomingTarget {
	for idx := range targets {
		if targets[idx].Target == name {
			return &targets[idx]
		}
	}
	return nil
}
