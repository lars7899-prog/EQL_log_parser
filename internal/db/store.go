package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	eqparser "EQParser/internal/parser"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

type Store struct {
	db *sql.DB
	mu sync.Mutex
}

type ParsedLine struct {
	LogFile    string
	LineNumber int
	RawLine    string
	Event      *eqparser.CombatEvent
}

type ActorTargetStats struct {
	Actors  int `json:"actors"`
	Targets int `json:"targets"`
}

type EntityClassification struct {
	Name           string  `json:"name"`
	Classification string  `json:"classification"`
	Confidence     float64 `json:"confidence"`
	Source         string  `json:"source"`
}

type SeedClassification struct {
	Name           string
	Classification string
	Confidence     float64
	Source         string
}

type SeedImportResult struct {
	Loaded  int `json:"loaded"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
}

type LootSummary struct {
	CurrencyCopper int64             `json:"currencyCopper"`
	Currency       string            `json:"currency"`
	CurrencyEvents int               `json:"currencyEvents"`
	TotalDrops     int               `json:"totalDrops"`
	UniqueItems    int               `json:"uniqueItems"`
	ByNPC          []LootNPCSummary  `json:"byNpc"`
	ByItem         []LootItemSummary `json:"byItem"`
}

type LootNPCSummary struct {
	NPC            string      `json:"npc"`
	Classification string      `json:"classification"`
	TotalDrops     int         `json:"totalDrops"`
	ItemTypes      int         `json:"itemTypes"`
	Items          []LootCount `json:"items"`
}

type LootItemSummary struct {
	Item       string      `json:"item"`
	TotalDrops int         `json:"totalDrops"`
	NPCCount   int         `json:"npcCount"`
	NPCs       []LootCount `json:"npcs"`
}

type LootCount struct {
	Name           string `json:"name"`
	Count          int    `json:"count"`
	Classification string `json:"classification,omitempty"`
}

type SessionProgressionSummary struct {
	StartTime         string  `json:"startTime"`
	EndTime           string  `json:"endTime"`
	ExperiencePercent float64 `json:"experiencePercent"`
	ExperienceEvents  int     `json:"experienceEvents"`
	AAPoints          int     `json:"aaPoints"`
}

type MilestoneCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type SessionMilestonesSummary struct {
	LevelGains      int              `json:"levelGains"`
	HighestLevel    string           `json:"highestLevel"`
	Deaths          int              `json:"deaths"`
	ZonesVisited    []MilestoneCount `json:"zonesVisited"`
	NamedMobsKilled []MilestoneCount `json:"namedMobsKilled"`
	KillsByNPC      []MilestoneCount `json:"killsByNpc"`
}

type ChatSummary struct {
	TotalMessages int         `json:"totalMessages"`
	Sources       []ChatGroup `json:"sources"`
}

type ChatGroup struct {
	Name     string        `json:"name"`
	Kind     string        `json:"kind"`
	Count    int           `json:"count"`
	Messages []ChatMessage `json:"messages"`
}

type ChatMessage struct {
	Time    string `json:"time"`
	Actor   string `json:"actor"`
	Target  string `json:"target"`
	Message string `json:"message"`
	RawLine string `json:"rawLine"`
}

type EncounterActorTotal struct {
	Actor   string                  `json:"actor"`
	Damage  int                     `json:"damage"`
	DPS     float64                 `json:"dps"`
	Sources []EncounterDamageSource `json:"sources"`
}

type EncounterDamageSource struct {
	Name        string                    `json:"name"`
	Damage      int                       `json:"damage"`
	DPS         float64                   `json:"dps"`
	Landed      int                       `json:"landed"`
	Attempted   int                       `json:"attempted"`
	Accuracy    float64                   `json:"accuracy"`
	HasAccuracy bool                      `json:"hasAccuracy"`
	Criticals   int                       `json:"criticals"`
	CritRate    float64                   `json:"critRate"`
	HasCritRate bool                      `json:"hasCritRate"`
	IsMelee     bool                      `json:"isMelee"`
	Instances   []EncounterSourceInstance `json:"instances"`
}

type EncounterSourceInstance struct {
	Time      string `json:"time"`
	Target    string `json:"target"`
	EventType string `json:"eventType"`
	Amount    int    `json:"amount"`
	Detail    string `json:"detail"`
}

type EncounterSummary struct {
	ID              int                   `json:"id"`
	StartTime       string                `json:"startTime"`
	EndTime         string                `json:"endTime"`
	DurationSeconds int                   `json:"durationSeconds"`
	TotalDamage     int                   `json:"totalDamage"`
	TotalHealing    int                   `json:"totalHealing"`
	PrimaryTarget   string                `json:"primaryTarget"`
	Actors          []EncounterActorTotal `json:"actors"`
	HealingActors   []EncounterActorTotal `json:"healingActors"`
}

type damageEventRow struct {
	eventTime   string
	at          time.Time
	eventFamily string
	eventType   string
	actor       string
	target      string
	source      string
	detail      string
	special     string
	amount      int
}

func OpenDefault() (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	dbDir := filepath.Join(dir, "EQParser")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, err
	}

	return Open(filepath.Join(dbDir, "eqparser.db"))
}

func Open(path string) (*Store, error) {
	handle, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// WAL mode permits readers to run concurrently with the single serialized
	// writer. Live dashboard queries must not block tail ingestion.
	handle.SetMaxOpenConns(4)

	store := &Store{db: handle}
	if err := store.init(); err != nil {
		_ = handle.Close()
		return nil, err
	}

	return store, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.db.Close()
}

// ResetSessionData removes transient log history while preserving actors and
// their classifications. The application exposes only one active session, so
// retaining older raw lines and parsed events wastes space and slows queries.
func (s *Store) ResetSessionData(ctx context.Context) error {
	if s == nil || s.db == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, statement := range []string{
		`DELETE FROM parsed_events`,
		`DELETE FROM raw_log_lines`,
		`DELETE FROM fights`,
		`DELETE FROM sqlite_sequence WHERE name IN ('parsed_events', 'raw_log_lines', 'fights')`,
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `VACUUM`)
	return err
}

func (s *Store) SaveLine(ctx context.Context, logFile string, lineNumber int, rawLine string, event *eqparser.CombatEvent) error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.SaveLines(ctx, []ParsedLine{{
		LogFile:    logFile,
		LineNumber: lineNumber,
		RawLine:    rawLine,
		Event:      event,
	}})
}

func (s *Store) SaveLines(ctx context.Context, lines []ParsedLine) error {
	if s == nil || s.db == nil || len(lines) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	actorCounts := map[string]int{}
	targetCounts := map[string]int{}
	inferredChatPlayers := map[string]struct{}{}
	inferredNamedNPCs := map[string]struct{}{}
	for _, line := range lines {
		rawID, err := saveRawLine(ctx, tx, line.LogFile, line.LineNumber, line.RawLine)
		if err != nil {
			return err
		}

		if line.Event != nil {
			if err = saveEvent(ctx, tx, rawID, line.Event); err != nil {
				return err
			}
			if isSilentChatPlayerEvidence(line.Event) {
				if name := eqparser.EntityActorName(line.Event); name != "" {
					inferredChatPlayers[name] = struct{}{}
				}
			} else {
				if name := eqparser.EntityActorName(line.Event); name != "" {
					actorCounts[name]++
				}
				if name := eqparser.EntityTargetName(line.Event); name != "" {
					targetCounts[name]++
				}
			}
			if line.Event.EventFamily == "kill" && line.Event.EventType == "slain" {
				if name := eqparser.CanonicalEntityName(line.Event.Target); isNamedKillTarget(name) {
					inferredNamedNPCs[name] = struct{}{}
				}
			}
		}
	}
	for name := range inferredChatPlayers {
		if err = saveInferredClassification(ctx, tx, name, "player", 0.99, "chat_channel"); err != nil {
			return err
		}
	}
	for name := range inferredNamedNPCs {
		if err = saveInferredClassification(ctx, tx, name, "named_npc", 0.60, "named_heuristic"); err != nil {
			return err
		}
	}
	for name, count := range actorCounts {
		if err = saveActorNameCount(ctx, tx, name, true, count); err != nil {
			return err
		}
	}
	for name, count := range targetCounts {
		if err = saveActorNameCount(ctx, tx, name, false, count); err != nil {
			return err
		}
	}
	for _, line := range lines {
		npc, item := namedLootFromEvent(line.Event)
		if npc == "" || item == "" {
			continue
		}
		var classification string
		if err = tx.QueryRowContext(ctx, `SELECT classification FROM actors WHERE name = ?`, npc).Scan(&classification); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if classification == "named_npc" {
			if err = saveNamedLoot(ctx, tx, npc, item, extractTimestamp(line.RawLine), rawLineHash(line.LogFile, line.LineNumber, line.RawLine)); err != nil {
				return err
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	for name := range inferredNamedNPCs {
		var classification string
		if err := s.db.QueryRowContext(ctx, `SELECT classification FROM actors WHERE name = ?`, name).Scan(&classification); err != nil {
			return err
		}
		if classification == "named_npc" {
			if err := backfillNamedLoot(ctx, s.db, name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) ActorTargetStats(ctx context.Context) (ActorTargetStats, error) {
	if s == nil || s.db == nil {
		return ActorTargetStats{}, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	var stats ActorTargetStats
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM actors WHERE seen_as_actor_count > 0`).Scan(&stats.Actors); err != nil {
		return ActorTargetStats{}, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM actors WHERE seen_as_target_count > 0`).Scan(&stats.Targets); err != nil {
		return ActorTargetStats{}, err
	}

	return stats, nil
}

func (s *Store) EntityClassifications(ctx context.Context, names []string) ([]EntityClassification, error) {
	if s == nil || s.db == nil || len(names) == 0 {
		return nil, nil
	}
	entities := make([]EntityClassification, 0, len(names))
	for _, name := range names {
		name = eqparser.ClassifiableEntityName(name)
		if name == "" {
			continue
		}

		var entity EntityClassification
		err := s.db.QueryRowContext(
			ctx,
			`SELECT name, classification, classification_confidence, classification_source FROM actors WHERE name = ?`,
			name,
		).Scan(&entity.Name, &entity.Classification, &entity.Confidence, &entity.Source)
		if errors.Is(err, sql.ErrNoRows) {
			entities = append(entities, EntityClassification{Name: name, Classification: "unknown"})
			continue
		}
		if err != nil {
			return nil, err
		}
		entities = append(entities, entity)
	}

	return entities, nil
}

func (s *Store) SetManualClassification(ctx context.Context, name string, classification string) error {
	if s == nil || s.db == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	name = eqparser.ClassifiableEntityName(name)
	classification = strings.TrimSpace(classification)
	if name == "" {
		return nil
	}
	if !validClassification(classification) {
		return fmt.Errorf("invalid classification %q", classification)
	}

	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO actors (
			name, classification, classification_confidence, classification_source, last_seen_at
		) VALUES (?, ?, 1.0, 'manual', CURRENT_TIMESTAMP)
		ON CONFLICT(name) DO UPDATE SET
			classification = excluded.classification,
			classification_confidence = excluded.classification_confidence,
			classification_source = excluded.classification_source,
			last_seen_at = CURRENT_TIMESTAMP`,
		name,
		classification,
	)
	if err != nil {
		return err
	}
	if classification == "named_npc" {
		return backfillNamedLoot(ctx, s.db, name)
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM named_loot_history WHERE npc = ?`, name)
	return err
}

func (s *Store) HistoricalNamedLoot(ctx context.Context) ([]LootNPCSummary, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT npc, item, COUNT(*)
		FROM named_loot_history
		GROUP BY npc, item
		ORDER BY npc, COUNT(*) DESC, item`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byNPC := map[string]map[string]int{}
	for rows.Next() {
		var npc, item string
		var count int
		if err := rows.Scan(&npc, &item, &count); err != nil {
			return nil, err
		}
		if byNPC[npc] == nil {
			byNPC[npc] = map[string]int{}
		}
		byNPC[npc][item] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	summaries := buildLootNPCSummaries(byNPC)
	for index := range summaries {
		summaries[index].Classification = "named_npc"
	}
	return summaries, nil
}

func (s *Store) ImportSeedClassifications(ctx context.Context, seeds []SeedClassification) (SeedImportResult, error) {
	var result SeedImportResult
	if s == nil || s.db == nil || len(seeds) == 0 {
		return result, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	for _, seed := range seeds {
		name := eqparser.ClassifiableEntityName(seed.Name)
		classification := strings.TrimSpace(seed.Classification)
		source := strings.TrimSpace(seed.Source)
		confidence := seed.Confidence
		if confidence <= 0 {
			confidence = 0.75
		}
		if source == "" {
			source = "seed_file"
		}
		if name == "" {
			result.Skipped++
			continue
		}
		if !validClassification(classification) || classification == "unknown" {
			return result, fmt.Errorf("invalid seed classification %q", classification)
		}

		var currentConfidence float64
		var currentClassification string
		err = tx.QueryRowContext(ctx, `SELECT classification, classification_confidence FROM actors WHERE name = ?`, name).Scan(&currentClassification, &currentConfidence)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(
				ctx,
				`INSERT INTO actors (
					name, classification, classification_confidence, classification_source, last_seen_at
				) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`,
				name,
				classification,
				confidence,
				source,
			)
			if err != nil {
				return result, err
			}
			result.Loaded++
			continue
		}
		if err != nil {
			return result, err
		}

		if currentConfidence >= confidence {
			result.Skipped++
			continue
		}
		_, err = tx.ExecContext(
			ctx,
			`UPDATE actors SET
				classification = ?,
				classification_confidence = ?,
				classification_source = ?,
				last_seen_at = CURRENT_TIMESTAMP
			WHERE name = ?`,
			classification,
			confidence,
			source,
			name,
		)
		if err != nil {
			return result, err
		}
		result.Updated++
	}

	err = tx.Commit()
	return result, err
}

func (s *Store) MaxRawLineID(ctx context.Context, logFile string) (int64, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	var id sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM raw_log_lines WHERE log_file = ?`, logFile).Scan(&id); err != nil {
		return 0, err
	}
	if !id.Valid {
		return 0, nil
	}
	return id.Int64, nil
}

func (s *Store) LootSummary(ctx context.Context, logFile string) (LootSummary, error) {
	return s.LootSummarySinceRawID(ctx, logFile, 0)
}

func (s *Store) LootSummarySinceRawID(ctx context.Context, logFile string, afterRawLineID int64) (LootSummary, error) {
	var summary LootSummary
	if s == nil || s.db == nil {
		return summary, nil
	}
	where, args := rawLineWhere(logFile, afterRawLineID)
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT pe.event_family, pe.event_type, pe.target, pe.special, pe.ability_name
		FROM parsed_events pe
		INNER JOIN raw_log_lines rll ON rll.id = pe.raw_line_id
		WHERE (
				pe.event_family = 'loot'
				OR (pe.event_family = 'merchant' AND pe.event_type = 'sale')
			)
			AND `+where+`
		ORDER BY rll.log_file, rll.line_number, pe.id`, args...,
	)
	if err != nil {
		return summary, err
	}
	defer rows.Close()

	byNPC := map[string]map[string]int{}
	byItem := map[string]map[string]int{}
	for rows.Next() {
		var family sql.NullString
		var eventType sql.NullString
		var target sql.NullString
		var special sql.NullString
		var abilityName sql.NullString
		if err := rows.Scan(&family, &eventType, &target, &special, &abilityName); err != nil {
			return summary, err
		}

		familyValue := nullString(family)
		typeValue := nullString(eventType)
		targetValue := nullString(target)
		specialValue := nullString(special)
		abilityValue := nullString(abilityName)

		switch {
		case familyValue == "loot" && (typeValue == "corpse_loot" || typeValue == "corpse_loot_stored" || typeValue == "corpse_loot_created"):
			item := strings.TrimSpace(specialValue)
			npc := eqparser.CanonicalEntityName(targetValue)
			if item == "" || npc == "" {
				continue
			}
			addLootDrop(byNPC, byItem, npc, item)
			if copper := parseCurrencyCopper(abilityValue); typeValue == "corpse_loot" && copper > 0 {
				summary.CurrencyCopper += copper
				summary.CurrencyEvents++
			}
		case familyValue == "loot" && typeValue == "loot":
			item, npc, soldFor := parseBroadLootTarget(targetValue)
			if item != "" && npc != "" {
				addLootDrop(byNPC, byItem, npc, item)
			}
			if copper := parseCurrencyCopper(soldFor); copper > 0 {
				summary.CurrencyCopper += copper
				summary.CurrencyEvents++
			}
		case familyValue == "loot" && typeValue == "money":
			if copper := parseCurrencyCopper(specialValue); copper > 0 {
				summary.CurrencyCopper += copper
				summary.CurrencyEvents++
			}
		case familyValue == "merchant" && typeValue == "sale":
			if copper := parseCurrencyCopper(specialValue); copper > 0 {
				summary.CurrencyCopper += copper
				summary.CurrencyEvents++
			}
		}
	}
	if err := rows.Err(); err != nil {
		return summary, err
	}

	summary.ByNPC = buildLootNPCSummaries(byNPC)
	summary.ByItem = buildLootItemSummaries(byItem)
	npcNames := make([]string, 0, len(summary.ByNPC))
	for _, npc := range summary.ByNPC {
		npcNames = append(npcNames, npc.NPC)
	}
	classifications, err := s.EntityClassifications(ctx, npcNames)
	if err != nil {
		return summary, err
	}
	classByName := make(map[string]string, len(classifications))
	for _, entity := range classifications {
		classByName[entity.Name] = entity.Classification
	}
	for index := range summary.ByNPC {
		summary.ByNPC[index].Classification = classByName[summary.ByNPC[index].NPC]
	}
	for itemIndex := range summary.ByItem {
		for npcIndex := range summary.ByItem[itemIndex].NPCs {
			npc := &summary.ByItem[itemIndex].NPCs[npcIndex]
			npc.Classification = classByName[npc.Name]
		}
	}
	summary.TotalDrops = lootTotalDrops(summary.ByNPC)
	summary.UniqueItems = len(summary.ByItem)
	summary.Currency = formatCurrency(summary.CurrencyCopper)
	return summary, nil
}

func (s *Store) SessionProgressionSummary(ctx context.Context, logFile string) (SessionProgressionSummary, error) {
	return s.SessionProgressionSummarySinceRawID(ctx, logFile, 0)
}

func (s *Store) SessionProgressionSummarySinceRawID(ctx context.Context, logFile string, afterRawLineID int64) (SessionProgressionSummary, error) {
	var summary SessionProgressionSummary
	if s == nil || s.db == nil {
		return summary, nil
	}
	var start sql.NullString
	var end sql.NullString
	where, args := rawLineWhere(logFile, afterRawLineID)
	err := s.db.QueryRowContext(ctx, `
		SELECT MIN(pe.event_time), MAX(pe.event_time)
		FROM parsed_events pe
		INNER JOIN raw_log_lines rll ON rll.id = pe.raw_line_id
		WHERE pe.event_time IS NOT NULL
			AND `+where, args...,
	).Scan(&start, &end)
	if err != nil {
		return summary, err
	}
	if start.Valid {
		summary.StartTime = start.String
	}
	if end.Valid {
		summary.EndTime = end.String
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT pe.event_family, pe.event_type, pe.special
		FROM parsed_events pe
		INNER JOIN raw_log_lines rll ON rll.id = pe.raw_line_id
		WHERE (
				pe.event_family = 'experience'
				OR (pe.event_family = 'ability' AND pe.event_type = 'ability_point')
			)
			AND `+where, args...,
	)
	if err != nil {
		return summary, err
	}
	defer rows.Close()

	for rows.Next() {
		var family sql.NullString
		var eventType sql.NullString
		var special sql.NullString
		if err := rows.Scan(&family, &eventType, &special); err != nil {
			return summary, err
		}
		if family.Valid && family.String == "experience" {
			summary.ExperienceEvents++
			if special.Valid {
				summary.ExperiencePercent += parseExperiencePercent(special.String)
			}
		}
		if family.Valid && family.String == "ability" && eventType.Valid && eventType.String == "ability_point" {
			summary.AAPoints++
		}
	}
	return summary, rows.Err()
}

func (s *Store) SessionMilestonesSummary(ctx context.Context, logFile string) (SessionMilestonesSummary, error) {
	return s.SessionMilestonesSummarySinceRawID(ctx, logFile, 0)
}

func (s *Store) SessionMilestonesSummarySinceRawID(ctx context.Context, logFile string, afterRawLineID int64) (SessionMilestonesSummary, error) {
	var summary SessionMilestonesSummary
	if s == nil || s.db == nil {
		return summary, nil
	}
	zones := map[string]int{}
	zoneLastLineIDs := map[string]int64{}
	if afterRawLineID > 0 {
		var startingZoneLineID int64
		var startingZone sql.NullString
		err := s.db.QueryRowContext(ctx, `
			SELECT rll.id, pe.target
			FROM parsed_events pe
			INNER JOIN raw_log_lines rll ON rll.id = pe.raw_line_id
			WHERE pe.event_family = 'zone'
				AND pe.event_type IN ('enter', 'current_zone')
				AND (? = '' OR rll.log_file = ?)
				AND rll.id <= ?
			ORDER BY rll.id DESC
			LIMIT 1`,
			logFile, logFile, afterRawLineID,
		).Scan(&startingZoneLineID, &startingZone)
		if err != nil && err != sql.ErrNoRows {
			return summary, err
		}
		if zone := strings.TrimSpace(nullString(startingZone)); zone != "" {
			zones[zone]++
			zoneLastLineIDs[zone] = startingZoneLineID
		}
	}

	where, args := rawLineWhere(logFile, afterRawLineID)
	rows, err := s.db.QueryContext(ctx, `
		SELECT rll.id, pe.event_family, pe.event_type, pe.target, pe.special
		FROM parsed_events pe
		INNER JOIN raw_log_lines rll ON rll.id = pe.raw_line_id
		WHERE (
				pe.event_family IN ('kill', 'zone', 'status', 'environment')
				OR (pe.event_family = 'progression' AND pe.event_type = 'level_gain')
			)
			AND `+where+`
		ORDER BY rll.id ASC`, args...,
	)
	if err != nil {
		return summary, err
	}
	defer rows.Close()

	kills := map[string]int{}
	killLastLineIDs := map[string]int64{}
	namedKills := map[string]int{}
	namedKillLastLineIDs := map[string]int64{}
	for rows.Next() {
		var rawLineID int64
		var family sql.NullString
		var eventType sql.NullString
		var target sql.NullString
		var special sql.NullString
		if err := rows.Scan(&rawLineID, &family, &eventType, &target, &special); err != nil {
			return summary, err
		}
		familyValue := nullString(family)
		typeValue := nullString(eventType)
		targetValue := strings.TrimSpace(nullString(target))
		specialValue := strings.TrimSpace(nullString(special))

		switch {
		case familyValue == "progression" && typeValue == "level_gain":
			summary.LevelGains++
			if specialValue != "" {
				summary.HighestLevel = specialValue
			}
		case (familyValue == "status" || familyValue == "environment") && typeValue == "death":
			summary.Deaths++
		case familyValue == "zone" && (typeValue == "enter" || typeValue == "current_zone"):
			if targetValue != "" {
				zones[targetValue]++
				zoneLastLineIDs[targetValue] = rawLineID
			}
		case familyValue == "kill" && typeValue == "slain":
			if targetValue != "" {
				name := eqparser.CanonicalEntityName(targetValue)
				if name == "" {
					name = targetValue
				}
				kills[name]++
				killLastLineIDs[name] = rawLineID
				if isNamedKillTarget(name) {
					namedKills[name]++
					namedKillLastLineIDs[name] = rawLineID
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return summary, err
	}
	if len(kills) > 0 {
		names := make([]string, 0, len(kills))
		for name := range kills {
			names = append(names, name)
		}
		entities, err := s.EntityClassifications(ctx, names)
		if err != nil {
			return summary, err
		}
		for _, entity := range entities {
			if entity.Classification == "named_npc" && namedKills[entity.Name] == 0 {
				namedKills[entity.Name] = kills[entity.Name]
				namedKillLastLineIDs[entity.Name] = killLastLineIDs[entity.Name]
			}
		}
	}

	summary.ZonesVisited = sortedMilestoneCountsByLastSeen(zones, zoneLastLineIDs)
	summary.NamedMobsKilled = sortedMilestoneCountsByLastSeen(namedKills, namedKillLastLineIDs)
	summary.KillsByNPC = sortedMilestoneCounts(kills, true)
	return summary, nil
}

func (s *Store) ChatSummary(ctx context.Context, logFile string) (ChatSummary, error) {
	return s.ChatSummarySinceRawID(ctx, logFile, 0)
}

func (s *Store) ChatSummarySinceRawID(ctx context.Context, logFile string, afterRawLineID int64) (ChatSummary, error) {
	var summary ChatSummary
	if s == nil || s.db == nil {
		return summary, nil
	}
	where, args := rawLineWhere(logFile, afterRawLineID)
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT pe.event_time, pe.event_type, pe.actor, pe.target, pe.special, rll.raw_line
		FROM parsed_events pe
		INNER JOIN raw_log_lines rll ON rll.id = pe.raw_line_id
		WHERE pe.event_family = 'chat'
			AND pe.event_type IN ('group', 'raid', 'ooc', 'shout', 'channel')
			AND `+where+`
		ORDER BY rll.log_file DESC, rll.line_number DESC, pe.id DESC`, args...,
	)
	if err != nil {
		return summary, err
	}
	defer rows.Close()

	groups := map[string]*ChatGroup{}
	groupOrder := make([]string, 0)
	for rows.Next() {
		var eventTime sql.NullString
		var eventType sql.NullString
		var actor sql.NullString
		var target sql.NullString
		var special sql.NullString
		var rawLine sql.NullString
		if err := rows.Scan(&eventTime, &eventType, &actor, &target, &special, &rawLine); err != nil {
			return summary, err
		}

		kind := nullString(eventType)
		source := chatSourceName(kind, nullString(special))
		if source == "" {
			continue
		}
		kind = chatSourceKind(kind, source)
		group, ok := groups[source]
		if !ok {
			group = &ChatGroup{Name: source, Kind: kind}
			groups[source] = group
			groupOrder = append(groupOrder, source)
		}
		group.Count++
		group.Messages = append(group.Messages, ChatMessage{
			Time:    nullString(eventTime),
			Actor:   nullString(actor),
			Target:  nullString(target),
			Message: chatMessageText(nullString(rawLine)),
			RawLine: nullString(rawLine),
		})
		summary.TotalMessages++
	}
	if err := rows.Err(); err != nil {
		return summary, err
	}

	summary.Sources = make([]ChatGroup, 0, len(groupOrder))
	for _, source := range groupOrder {
		summary.Sources = append(summary.Sources, *groups[source])
	}
	sort.Slice(summary.Sources, func(i, j int) bool {
		if summary.Sources[i].Count == summary.Sources[j].Count {
			return summary.Sources[i].Name < summary.Sources[j].Name
		}
		return summary.Sources[i].Count > summary.Sources[j].Count
	})
	return summary, nil
}

func (s *Store) CombatEncounters(ctx context.Context, logFile string) ([]EncounterSummary, error) {
	return s.CombatEncountersSinceRawID(ctx, logFile, 0)
}

func (s *Store) CombatEncountersSinceRawID(ctx context.Context, logFile string, afterRawLineID int64) ([]EncounterSummary, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	where, args := rawLineWhere(logFile, afterRawLineID)
	query := `
		SELECT pe.event_time, pe.event_family, pe.event_type, pe.actor, pe.target, pe.skill, pe.ability_name, pe.damage_type, pe.special, pe.amount
		FROM parsed_events pe
		INNER JOIN raw_log_lines rll ON rll.id = pe.raw_line_id
		WHERE (
				pe.event_family = 'melee'
				OR pe.event_family = 'damage'
				OR (pe.event_family = 'spell' AND (pe.amount > 0 OR pe.event_type = 'resist'))
				OR (pe.event_family = 'dot' AND pe.amount > 0)
				OR (pe.event_family = 'healing' AND pe.amount > 0)
				OR (pe.event_family = 'casting' AND pe.ability_name IS NOT NULL AND pe.event_type IN ('begin', 'npc_begin', 'song_begin', 'protected', 'interrupted'))
			)
			AND ` + where + `
		ORDER BY rll.log_file, rll.line_number, pe.id`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []damageEventRow
	for rows.Next() {
		var row damageEventRow
		var eventTime sql.NullString
		var eventFamily sql.NullString
		var eventType sql.NullString
		var actor sql.NullString
		var target sql.NullString
		var skill sql.NullString
		var abilityName sql.NullString
		var damageType sql.NullString
		var special sql.NullString
		var amount sql.NullInt64
		if err := rows.Scan(&eventTime, &eventFamily, &eventType, &actor, &target, &skill, &abilityName, &damageType, &special, &amount); err != nil {
			return nil, err
		}
		if !eventTime.Valid {
			continue
		}
		at, err := time.Parse("Mon Jan 02 15:04:05 2006", eventTime.String)
		if err != nil {
			continue
		}
		row.eventTime = eventTime.String
		row.at = at
		if eventType.Valid {
			row.eventType = eventType.String
		}
		if eventFamily.Valid {
			row.eventFamily = eventFamily.String
		}
		if actor.Valid {
			row.actor = eqparser.ClassifiableEntityName(actor.String)
		}
		if row.actor == "" && amount.Valid && amount.Int64 > 0 {
			row.actor = "Unknown source"
		}
		if target.Valid {
			row.target = eqparser.CanonicalEntityName(target.String)
		}
		if amount.Valid {
			row.amount = int(amount.Int64)
		}
		if special.Valid {
			row.special = strings.TrimSpace(special.String)
		}
		row.source = damageSourceName(skill, abilityName, damageType, eventType)
		row.detail = eventDetail(eventFamily, eventType, special)
		events = append(events, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return buildEncounters(events), nil
}

func (s *Store) init() error {
	if _, err := s.db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		return err
	}
	if _, err := s.db.Exec(`PRAGMA busy_timeout=30000;`); err != nil {
		return err
	}
	if _, err := s.db.Exec(schemaSQL); err != nil {
		return err
	}
	return s.migrate()
}

func (s *Store) migrate() error {
	if err := s.ensureActorColumn("classification_confidence", "REAL DEFAULT 0"); err != nil {
		return err
	}
	return s.ensureActorColumn("classification_source", "TEXT DEFAULT ''")
}

func (s *Store) ensureActorColumn(name string, definition string) error {
	rows, err := s.db.Query(`PRAGMA table_info(actors)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var colName string
		var colType string
		var notNull int
		var defaultValue any
		var pk int
		if err := rows.Scan(&cid, &colName, &colType, &notNull, &defaultValue, &pk); err != nil {
			return err
		}
		if colName == name {
			return rows.Err()
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	_, err = s.db.Exec(fmt.Sprintf("ALTER TABLE actors ADD COLUMN %s %s", name, definition))
	return err
}

func saveRawLine(ctx context.Context, tx *sql.Tx, logFile string, lineNumber int, rawLine string) (int64, error) {
	hash := rawLineHash(logFile, lineNumber, rawLine)
	_, err := tx.ExecContext(
		ctx,
		`INSERT OR IGNORE INTO raw_log_lines (log_file, line_number, raw_line, log_timestamp, raw_hash) VALUES (?, ?, ?, ?, ?)`,
		logFile,
		lineNumber,
		rawLine,
		extractTimestamp(rawLine),
		hash,
	)
	if err != nil {
		return 0, err
	}

	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM raw_log_lines WHERE raw_hash = ?`, hash).Scan(&id)
	return id, err
}

func rawLineWhere(logFile string, afterRawLineID int64) (string, []any) {
	if logFile != "" && afterRawLineID > 0 {
		return "rll.log_file = ? AND rll.id > ?", []any{logFile, afterRawLineID}
	}
	if logFile != "" {
		return "rll.log_file = ?", []any{logFile}
	}
	if afterRawLineID > 0 {
		return "rll.id > ?", []any{afterRawLineID}
	}
	return "1 = 1", nil
}

func namedLootFromEvent(event *eqparser.CombatEvent) (string, string) {
	if event == nil || event.EventFamily != "loot" {
		return "", ""
	}
	switch event.EventType {
	case "corpse_loot", "corpse_loot_stored", "corpse_loot_created":
		return eqparser.CanonicalEntityName(event.Target), strings.TrimSpace(event.Special)
	case "loot":
		item, npc, _ := parseBroadLootTarget(event.Target)
		return eqparser.CanonicalEntityName(npc), strings.TrimSpace(item)
	default:
		return "", ""
	}
}

type namedLootExecer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func saveNamedLoot(ctx context.Context, execer namedLootExecer, npc string, item string, eventTime sql.NullString, sourceHash string) error {
	_, err := execer.ExecContext(ctx, `
		INSERT OR IGNORE INTO named_loot_history (npc, item, event_time, source_hash)
		VALUES (?, ?, ?, ?)`, npc, item, nullString(eventTime), sourceHash)
	return err
}

func backfillNamedLoot(ctx context.Context, db *sql.DB, namedNPC string) error {
	rows, err := db.QueryContext(ctx, `
		SELECT rll.raw_hash, pe.event_time, pe.event_type, pe.target, pe.special
		FROM parsed_events pe
		INNER JOIN raw_log_lines rll ON rll.id = pe.raw_line_id
		WHERE pe.event_family = 'loot'`)
	if err != nil {
		return err
	}
	type candidate struct {
		hash      string
		eventTime sql.NullString
		eventType string
		target    string
		special   string
	}
	var candidates []candidate
	for rows.Next() {
		var row candidate
		var eventType, target, special sql.NullString
		if err := rows.Scan(&row.hash, &row.eventTime, &eventType, &target, &special); err != nil {
			rows.Close()
			return err
		}
		row.eventType = nullString(eventType)
		row.target = nullString(target)
		row.special = nullString(special)
		candidates = append(candidates, row)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, row := range candidates {
		event := &eqparser.CombatEvent{EventFamily: "loot", EventType: row.eventType, Target: row.target, Special: row.special}
		npc, item := namedLootFromEvent(event)
		if npc == namedNPC && item != "" {
			if err := saveNamedLoot(ctx, db, npc, item, row.eventTime, row.hash); err != nil {
				return err
			}
		}
	}
	return nil
}

func saveEvent(ctx context.Context, tx *sql.Tx, rawID int64, event *eqparser.CombatEvent) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM parsed_events WHERE raw_line_id = ?`, rawID); err != nil {
		return err
	}

	_, err := tx.ExecContext(
		ctx,
		`INSERT INTO parsed_events (
			raw_line_id, event_time, event_family, event_type, actor, target, skill,
			ability_name, amount, damage_type, source_kind, special, parser_version
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rawID,
		extractTimestamp(event.RawLine),
		event.EventFamily,
		event.EventType,
		emptyToNil(event.Actor),
		emptyToNil(event.Target),
		emptyToNil(event.Skill),
		emptyToNil(event.AbilityName),
		event.Amount,
		emptyToNil(event.DamageType),
		event.SourceKind,
		emptyToNil(event.Special),
		eqparser.Version,
	)
	return err
}

func saveActorName(ctx context.Context, tx *sql.Tx, name string, seenAsActor bool) error {
	return saveActorNameCount(ctx, tx, name, seenAsActor, 1)
}

func saveActorNameCount(ctx context.Context, tx *sql.Tx, name string, seenAsActor bool, count int) error {
	name = strings.TrimSpace(name)
	if name == "" || count <= 0 {
		return nil
	}

	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO actors (name) VALUES (?)`, name); err != nil {
		return err
	}

	if seenAsActor {
		_, err := tx.ExecContext(ctx, `UPDATE actors SET seen_as_actor_count = seen_as_actor_count + ?, last_seen_at = CURRENT_TIMESTAMP WHERE name = ?`, count, name)
		return err
	}

	_, err := tx.ExecContext(ctx, `UPDATE actors SET seen_as_target_count = seen_as_target_count + ?, last_seen_at = CURRENT_TIMESTAMP WHERE name = ?`, count, name)
	return err
}

func saveInferredClassification(ctx context.Context, tx *sql.Tx, name string, classification string, confidence float64, source string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO actors (name) VALUES (?)`, name); err != nil {
		return err
	}

	_, err := tx.ExecContext(
		ctx,
		`UPDATE actors SET
			classification = ?,
			classification_confidence = ?,
			classification_source = ?,
			last_seen_at = CURRENT_TIMESTAMP
		WHERE name = ?
			AND classification_source <> 'manual'
			AND classification_confidence < ?`,
		classification,
		confidence,
		source,
		name,
		confidence,
	)
	return err
}

func isSilentChatPlayerEvidence(event *eqparser.CombatEvent) bool {
	return event != nil && event.EventFamily == "chat" && event.EventType == "channel"
}

func buildEncounters(events []damageEventRow) []EncounterSummary {
	const encounterGap = 6 * time.Second

	var encounters []EncounterSummary
	var current *encounterBuilder
	appendCurrent := func() {
		if current == nil || !current.hasKnownDamage {
			return
		}
		encounters = append(encounters, current.summary(len(encounters)+1))
	}
	for _, event := range events {
		if current == nil || event.at.Sub(current.end) > encounterGap {
			appendCurrent()
			current = newEncounterBuilder(event)
			continue
		}
		current.add(event)
	}
	appendCurrent()

	return encounters
}

type encounterBuilder struct {
	start                 time.Time
	end                   time.Time
	startText             string
	endText               string
	totalDamage           int
	totalHealing          int
	hasKnownDamage        bool
	actorDamage           map[string]int
	actorSources          map[string]map[string]int
	actorSourceInstances  map[string]map[string][]EncounterSourceInstance
	actorSourceStats      map[string]map[string]sourceStats
	healingActorAmount    map[string]int
	healingActorSources   map[string]map[string]int
	healingActorInstances map[string]map[string][]EncounterSourceInstance
	healingActorStats     map[string]map[string]sourceStats
	targetDamage          map[string]int
	targetEvents          map[string]int
	pendingCasts          map[string][]pendingCast
}

type sourceStats struct {
	landed          int
	attempted       int
	hasAccuracy     bool
	isMelee         bool
	spellBegins     int
	spellInterrupts int
	spellOutcomes   int
	spellResists    int
	criticals       int
	critEligible    int
}

type pendingCast struct {
	actor  string
	source string
	at     time.Time
	index  int
}

func newEncounterBuilder(event damageEventRow) *encounterBuilder {
	builder := &encounterBuilder{
		actorDamage:           map[string]int{},
		actorSources:          map[string]map[string]int{},
		actorSourceInstances:  map[string]map[string][]EncounterSourceInstance{},
		actorSourceStats:      map[string]map[string]sourceStats{},
		healingActorAmount:    map[string]int{},
		healingActorSources:   map[string]map[string]int{},
		healingActorInstances: map[string]map[string][]EncounterSourceInstance{},
		healingActorStats:     map[string]map[string]sourceStats{},
		targetDamage:          map[string]int{},
		targetEvents:          map[string]int{},
		pendingCasts:          map[string][]pendingCast{},
	}
	builder.add(event)
	builder.start = event.at
	builder.startText = event.eventTime
	return builder
}

func (b *encounterBuilder) add(event damageEventRow) {
	if b.start.IsZero() {
		b.start = event.at
		b.startText = event.eventTime
	}
	b.end = event.at
	b.endText = event.eventTime
	if event.target != "" {
		b.targetEvents[event.target]++
	}
	if event.eventFamily == "healing" {
		b.addHealing(event)
		return
	}
	if event.eventFamily == "casting" && event.eventType == "interrupted" {
		if healingSource, ok := healingCastSource(event.source); ok {
			event.source = healingSource
			b.discardPendingHealingCast(event)
			return
		}
	}
	if event.eventFamily == "casting" {
		if healingSource, ok := healingCastSource(event.source); ok {
			event.source = healingSource
			b.addHealingCast(event)
			return
		}
	}
	if event.actor != "" && event.source != "" {
		if event.eventType == "interrupted" && !b.hasActorSource(event.actor, event.source) {
			return
		}
		if isCastOutcome(event) && event.target != "" {
			b.resolvePendingCastTarget(event)
		}
		if isCastInterrupt(event) {
			b.discardPendingCast(event)
		}
		if b.actorSourceInstances[event.actor] == nil {
			b.actorSourceInstances[event.actor] = map[string][]EncounterSourceInstance{}
		}
		if b.actorSourceStats[event.actor] == nil {
			b.actorSourceStats[event.actor] = map[string]sourceStats{}
		}
		stats := b.actorSourceStats[event.actor][event.source]
		if event.amount > 0 && isCritEligibleEvent(event.eventFamily) {
			stats.critEligible++
			if isCriticalSpecial(event.special) {
				stats.criticals++
			}
		}
		switch event.eventFamily {
		case "melee":
			stats.isMelee = true
			stats.hasAccuracy = true
			stats.attempted++
			if event.amount > 0 {
				stats.landed++
			}
		case "casting":
			switch event.eventType {
			case "interrupted":
				stats.spellInterrupts++
			default:
				stats.hasAccuracy = true
				stats.spellBegins++
			}
		case "spell":
			if event.eventType == "resist" {
				stats.hasAccuracy = true
				stats.spellOutcomes++
				stats.spellResists++
			} else if event.amount > 0 {
				stats.hasAccuracy = true
				stats.spellOutcomes++
				stats.landed++
			}
		}
		b.actorSourceStats[event.actor][event.source] = stats
		instanceIndex := len(b.actorSourceInstances[event.actor][event.source])
		b.actorSourceInstances[event.actor][event.source] = append(b.actorSourceInstances[event.actor][event.source], EncounterSourceInstance{
			Time:      event.eventTime,
			Target:    event.target,
			EventType: event.eventType,
			Amount:    event.amount,
			Detail:    event.detail,
		})
		if isPendingCastBegin(event) {
			b.pendingCasts[castPendingKey(event.actor, event.source)] = append(b.pendingCasts[castPendingKey(event.actor, event.source)], pendingCast{
				actor:  event.actor,
				source: event.source,
				at:     event.at,
				index:  instanceIndex,
			})
		}
	}
	if event.amount <= 0 {
		return
	}

	b.totalDamage += event.amount
	if event.actor != "" && event.actor != "Unknown source" {
		b.hasKnownDamage = true
	}
	if event.actor != "" {
		b.actorDamage[event.actor] += event.amount
		if b.actorSources[event.actor] == nil {
			b.actorSources[event.actor] = map[string]int{}
		}
		b.actorSources[event.actor][event.source] += event.amount
	}
	if event.target != "" {
		b.targetDamage[event.target] += event.amount
	}
}

func (b *encounterBuilder) addHealing(event damageEventRow) {
	if event.amount <= 0 || event.actor == "" || event.source == "" {
		return
	}
	if b.healingActorSources[event.actor] == nil {
		b.healingActorSources[event.actor] = map[string]int{}
	}
	if b.healingActorInstances[event.actor] == nil {
		b.healingActorInstances[event.actor] = map[string][]EncounterSourceInstance{}
	}
	if b.healingActorStats[event.actor] == nil {
		b.healingActorStats[event.actor] = map[string]sourceStats{}
	}
	if event.target != "" {
		b.resolvePendingHealingCastTarget(event)
	}
	b.totalHealing += event.amount
	b.healingActorAmount[event.actor] += event.amount
	b.healingActorSources[event.actor][event.source] += event.amount
	stats := b.healingActorStats[event.actor][event.source]
	stats.hasAccuracy = true
	stats.landed++
	stats.critEligible++
	if isCriticalSpecial(event.special) {
		stats.criticals++
	}
	b.healingActorStats[event.actor][event.source] = stats
	b.healingActorInstances[event.actor][event.source] = append(b.healingActorInstances[event.actor][event.source], EncounterSourceInstance{
		Time:      event.eventTime,
		Target:    event.target,
		EventType: event.eventType,
		Amount:    event.amount,
		Detail:    event.detail,
	})
}

func (b *encounterBuilder) addHealingCast(event damageEventRow) {
	if event.actor == "" || event.source == "" {
		return
	}
	if b.healingActorSources[event.actor] == nil {
		b.healingActorSources[event.actor] = map[string]int{}
	}
	if b.healingActorInstances[event.actor] == nil {
		b.healingActorInstances[event.actor] = map[string][]EncounterSourceInstance{}
	}
	if b.healingActorStats[event.actor] == nil {
		b.healingActorStats[event.actor] = map[string]sourceStats{}
	}
	stats := b.healingActorStats[event.actor][event.source]
	stats.hasAccuracy = true
	stats.attempted++
	b.healingActorStats[event.actor][event.source] = stats
	instanceIndex := len(b.healingActorInstances[event.actor][event.source])
	b.healingActorInstances[event.actor][event.source] = append(b.healingActorInstances[event.actor][event.source], EncounterSourceInstance{
		Time:      event.eventTime,
		Target:    event.target,
		EventType: event.eventType,
		Amount:    event.amount,
		Detail:    event.detail,
	})
	if event.target == "" {
		b.pendingCasts[healingCastPendingKey(event.actor, event.source)] = append(b.pendingCasts[healingCastPendingKey(event.actor, event.source)], pendingCast{
			actor:  event.actor,
			source: event.source,
			at:     event.at,
			index:  instanceIndex,
		})
	}
}

func (b *encounterBuilder) summary(id int) EncounterSummary {
	duration := int(b.end.Sub(b.start).Seconds())
	if duration < 1 {
		duration = 1
	}

	actors := make([]EncounterActorTotal, 0, len(b.actorDamage))
	for actor := range b.actorDamage {
		damage := b.actorDamage[actor]
		actors = append(actors, EncounterActorTotal{
			Actor:   actor,
			Damage:  damage,
			DPS:     float64(damage) / float64(duration),
			Sources: sourceTotals(b.actorSources[actor], b.actorSourceInstances[actor], b.actorSourceStats[actor], duration),
		})
	}
	sort.Slice(actors, func(i, j int) bool {
		if actors[i].Damage == actors[j].Damage {
			return actors[i].Actor < actors[j].Actor
		}
		return actors[i].Damage > actors[j].Damage
	})
	healingActors := make([]EncounterActorTotal, 0, len(b.healingActorAmount))
	for actor := range b.healingActorAmount {
		amount := b.healingActorAmount[actor]
		healingActors = append(healingActors, EncounterActorTotal{
			Actor:   actor,
			Damage:  amount,
			DPS:     float64(amount) / float64(duration),
			Sources: sourceTotals(b.healingActorSources[actor], b.healingActorInstances[actor], b.healingActorStats[actor], duration),
		})
	}
	sort.Slice(healingActors, func(i, j int) bool {
		if healingActors[i].Damage == healingActors[j].Damage {
			return healingActors[i].Actor < healingActors[j].Actor
		}
		return healingActors[i].Damage > healingActors[j].Damage
	})

	return EncounterSummary{
		ID:              id,
		StartTime:       b.startText,
		EndTime:         b.endText,
		DurationSeconds: duration,
		TotalDamage:     b.totalDamage,
		TotalHealing:    b.totalHealing,
		PrimaryTarget:   highestDamageName(b.targetDamage, b.targetEvents),
		Actors:          actors,
		HealingActors:   healingActors,
	}
}

func (b *encounterBuilder) hasActorSource(actor string, source string) bool {
	if b.actorSourceInstances[actor] == nil {
		return false
	}
	return len(b.actorSourceInstances[actor][source]) > 0
}

func (b *encounterBuilder) resolvePendingCastTarget(event damageEventRow) {
	const maxCastResolutionGap = 12 * time.Second

	key := castPendingKey(event.actor, event.source)
	pending := b.pendingCasts[key]
	for i := len(pending) - 1; i >= 0; i-- {
		if event.at.Before(pending[i].at) || event.at.Sub(pending[i].at) > maxCastResolutionGap {
			continue
		}
		instances := b.actorSourceInstances[pending[i].actor][pending[i].source]
		if pending[i].index >= 0 && pending[i].index < len(instances) {
			instances[pending[i].index].Target = event.target
			b.actorSourceInstances[pending[i].actor][pending[i].source] = instances
			b.targetEvents[event.target]++
		}
		b.pendingCasts[key] = append(pending[:i], pending[i+1:]...)
		return
	}
}

func (b *encounterBuilder) discardPendingCast(event damageEventRow) {
	key := castPendingKey(event.actor, event.source)
	pending := b.pendingCasts[key]
	if len(pending) == 0 {
		return
	}
	b.pendingCasts[key] = pending[:len(pending)-1]
}

func (b *encounterBuilder) discardPendingHealingCast(event damageEventRow) {
	key := healingCastPendingKey(event.actor, event.source)
	pending := b.pendingCasts[key]
	if len(pending) == 0 {
		return
	}
	b.pendingCasts[key] = pending[:len(pending)-1]
}

func castPendingKey(actor string, source string) string {
	return actor + "\x00" + source
}

func healingCastPendingKey(actor string, source string) string {
	return "healing\x00" + actor + "\x00" + source
}

func (b *encounterBuilder) resolvePendingHealingCastTarget(event damageEventRow) {
	maxCastResolutionGap := maxHealingCastResolutionGap(event.source)

	key := healingCastPendingKey(event.actor, event.source)
	pending := b.pendingCasts[key]
	for i := len(pending) - 1; i >= 0; i-- {
		if event.at.Before(pending[i].at) || event.at.Sub(pending[i].at) > maxCastResolutionGap {
			continue
		}
		instances := b.healingActorInstances[pending[i].actor][pending[i].source]
		if pending[i].index >= 0 && pending[i].index < len(instances) {
			instances[pending[i].index].Target = event.target
			b.healingActorInstances[pending[i].actor][pending[i].source] = instances
		}
		b.pendingCasts[key] = append(pending[:i], pending[i+1:]...)
		return
	}
}

func isPendingCastBegin(event damageEventRow) bool {
	return event.eventFamily == "casting" && event.eventType != "interrupted" && event.target == ""
}

func isCastInterrupt(event damageEventRow) bool {
	return event.eventFamily == "casting" && event.eventType == "interrupted"
}

func isCastOutcome(event damageEventRow) bool {
	switch event.eventFamily {
	case "spell":
		return event.eventType == "hit" || event.eventType == "resist"
	case "dot":
		return event.eventType == "tick"
	default:
		return false
	}
}

func highestDamageName(values map[string]int, fallback map[string]int) string {
	var name string
	var damage int
	for candidate, candidateDamage := range values {
		if candidateDamage > damage || (candidateDamage == damage && (name == "" || candidate < name)) {
			name = candidate
			damage = candidateDamage
		}
	}
	if name != "" {
		return name
	}
	for candidate, candidateEvents := range fallback {
		if candidateEvents > damage || (candidateEvents == damage && (name == "" || candidate < name)) {
			name = candidate
			damage = candidateEvents
		}
	}
	return name
}

func damageSourceName(skill sql.NullString, abilityName sql.NullString, damageType sql.NullString, eventType sql.NullString) string {
	if abilityName.Valid {
		name := strings.TrimSpace(abilityName.String)
		if name != "" {
			return name
		}
	}
	if skill.Valid {
		name := normalizeMeleeSourceName(skill.String)
		if name != "" {
			return name
		}
	}
	for _, candidate := range []sql.NullString{damageType, eventType} {
		if !candidate.Valid {
			continue
		}
		name := strings.TrimSpace(candidate.String)
		if name != "" {
			return name
		}
	}
	return "Unknown"
}

func healingCastSource(source string) (string, bool) {
	source = strings.TrimSpace(source)
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "blessing of the squire", "celestial echo", "echoing light", "healing", "light healing":
		return source, true
	case "promised renewal":
		return "Promised Renewal Trigger I", true
	default:
		return "", false
	}
}

func maxHealingCastResolutionGap(source string) time.Duration {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "promised renewal trigger i":
		return 120 * time.Second
	default:
		return 12 * time.Second
	}
}

func normalizeMeleeSourceName(skill string) string {
	skill = strings.ToLower(strings.TrimSpace(skill))
	switch skill {
	case "slashes":
		return "slash"
	case "pierces":
		return "pierce"
	case "bashes":
		return "bash"
	case "kicks":
		return "kick"
	case "hits":
		return "hit"
	case "crushes":
		return "crush"
	case "punches":
		return "punch"
	case "claws":
		return "claw"
	case "bites":
		return "bite"
	case "cleaves":
		return "cleave"
	case "backstabs":
		return "backstab"
	case "frenzies":
		return "frenzy"
	case "reaves":
		return "reave"
	case "strikes":
		return "strike"
	case "smites":
		return "smite"
	case "slices":
		return "slice"
	case "smashes":
		return "smash"
	case "stings":
		return "sting"
	case "mauls":
		return "maul"
	case "shoots":
		return "shoot"
	default:
		return skill
	}
}

func eventDetail(eventFamily sql.NullString, eventType sql.NullString, special sql.NullString) string {
	parts := make([]string, 0, 3)
	if eventFamily.Valid && strings.TrimSpace(eventFamily.String) != "" {
		parts = append(parts, strings.TrimSpace(eventFamily.String))
	}
	if eventType.Valid && strings.TrimSpace(eventType.String) != "" {
		parts = append(parts, strings.TrimSpace(eventType.String))
	}
	if special.Valid && strings.TrimSpace(special.String) != "" {
		parts = append(parts, strings.TrimSpace(special.String))
	}
	return strings.Join(parts, " / ")
}

func sourceTotals(values map[string]int, instances map[string][]EncounterSourceInstance, stats map[string]sourceStats, duration int) []EncounterDamageSource {
	names := map[string]struct{}{}
	for source := range values {
		names[source] = struct{}{}
	}
	for source := range instances {
		names[source] = struct{}{}
	}

	sources := make([]EncounterDamageSource, 0, len(names))
	for source := range names {
		damage := values[source]
		sourceInstances := append([]EncounterSourceInstance(nil), instances[source]...)
		sort.Slice(sourceInstances, func(i, j int) bool {
			return sourceInstances[i].Time < sourceInstances[j].Time
		})
		attempted := sourceAttempted(stats[source])
		landed := sourceLanded(stats[source], attempted)
		sources = append(sources, EncounterDamageSource{
			Name:        displaySourceName(source),
			Damage:      damage,
			DPS:         float64(damage) / float64(duration),
			Landed:      landed,
			Attempted:   attempted,
			Accuracy:    sourceAccuracy(landed, attempted),
			HasAccuracy: stats[source].hasAccuracy && (attempted > 0 || landed > 0),
			Criticals:   stats[source].criticals,
			CritRate:    sourceCritRate(stats[source]),
			HasCritRate: stats[source].critEligible > 0,
			IsMelee:     stats[source].isMelee,
			Instances:   sourceInstances,
		})
	}
	sort.Slice(sources, func(i, j int) bool {
		if sources[i].Damage == sources[j].Damage {
			return sources[i].Name < sources[j].Name
		}
		return sources[i].Damage > sources[j].Damage
	})
	return sources
}

func displaySourceName(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "promised renewal trigger i":
		return "Promised Renewal"
	default:
		return source
	}
}

func sourceAttempted(stats sourceStats) int {
	if stats.isMelee {
		return stats.attempted
	}
	if stats.attempted > 0 && stats.spellBegins == 0 && stats.spellOutcomes == 0 {
		return stats.attempted
	}
	if stats.spellBegins > 0 {
		attempted := stats.spellBegins - stats.spellInterrupts
		if attempted < 0 {
			return 0
		}
		return attempted
	}
	return stats.spellOutcomes
}

func sourceLanded(stats sourceStats, attempted int) int {
	if stats.isMelee || stats.spellBegins == 0 {
		return stats.landed
	}
	landed := attempted - stats.spellResists
	if landed < 0 {
		return 0
	}
	return landed
}

func sourceAccuracy(landed int, attempted int) float64 {
	if attempted <= 0 {
		return 0
	}
	return (float64(landed) / float64(attempted)) * 100
}

func sourceCritRate(stats sourceStats) float64 {
	if stats.critEligible <= 0 {
		return 0
	}
	return (float64(stats.criticals) / float64(stats.critEligible)) * 100
}

func isCritEligibleEvent(eventFamily string) bool {
	switch eventFamily {
	case "melee", "spell", "dot", "damage":
		return true
	default:
		return false
	}
}

func isCriticalSpecial(special string) bool {
	return strings.EqualFold(strings.TrimSpace(special), "critical")
}

var broadLootTargetRe = regexp.MustCompile(`^(.+?) from (.+?)'s corpse(?: and sold it for (.+?))?\.?$`)
var lootQuantityRe = regexp.MustCompile(`^(\d+)\s+(.+)$`)
var currencyPartRe = regexp.MustCompile(`(?i)(\d+)\s*(platinum|plat|pp|gold|gp|silver|sp|copper|cp|p|g|s|c)\b`)
var experiencePercentRe = regexp.MustCompile(`([-+]?\d+(?:\.\d+)?)\s*%`)

func addLootDrop(byNPC map[string]map[string]int, byItem map[string]map[string]int, npc string, item string) {
	npc = eqparser.CanonicalEntityName(npc)
	item, count := normalizeLootItem(item)
	if npc == "" || item == "" || count <= 0 {
		return
	}
	if byNPC[npc] == nil {
		byNPC[npc] = map[string]int{}
	}
	if byItem[item] == nil {
		byItem[item] = map[string]int{}
	}
	byNPC[npc][item] += count
	byItem[item][npc] += count
}

func normalizeLootItem(item string) (string, int) {
	item = strings.TrimSpace(item)
	count := 1
	if matches := lootQuantityRe.FindStringSubmatch(item); matches != nil {
		if parsed, err := strconv.Atoi(matches[1]); err == nil && parsed > 0 {
			count = parsed
			item = strings.TrimSpace(matches[2])
		}
	}

	for {
		lower := strings.ToLower(item)
		switch {
		case strings.HasPrefix(lower, "a "):
			item = strings.TrimSpace(item[2:])
		case strings.HasPrefix(lower, "an "):
			item = strings.TrimSpace(item[3:])
		case strings.HasPrefix(lower, "the "):
			item = strings.TrimSpace(item[4:])
		default:
			return item, count
		}
	}
}

func parseExperiencePercent(value string) float64 {
	matches := experiencePercentRe.FindStringSubmatch(value)
	if matches == nil {
		return 0
	}
	amount, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0
	}
	return amount
}

func chatSourceName(eventType string, special string) string {
	switch strings.ToLower(strings.TrimSpace(eventType)) {
	case "group":
		return "Group"
	case "raid":
		return "Raid"
	case "ooc":
		return "OOC"
	case "shout":
		return "Shout"
	case "channel":
		special = strings.TrimSpace(special)
		switch strings.ToLower(special) {
		case "the group":
			return "Group"
		case "the raid":
			return "Raid"
		}
		if special != "" {
			return special
		}
		return "Channels"
	default:
		return ""
	}
}

func chatSourceKind(eventType string, source string) string {
	if strings.EqualFold(source, "Group") {
		return "group"
	}
	if strings.EqualFold(source, "Raid") {
		return "raid"
	}
	return strings.ToLower(strings.TrimSpace(eventType))
}

func chatMessageText(rawLine string) string {
	rawLine = strings.TrimSpace(rawLine)
	if strings.HasPrefix(rawLine, "[") {
		if idx := strings.Index(rawLine, "] "); idx > 1 {
			return strings.TrimSpace(rawLine[idx+2:])
		}
	}
	return rawLine
}

func parseBroadLootTarget(target string) (string, string, string) {
	target = strings.TrimSpace(target)
	matches := broadLootTargetRe.FindStringSubmatch(target)
	if matches == nil {
		return "", "", ""
	}
	return strings.TrimSpace(matches[1]), eqparser.CanonicalEntityName(matches[2]), optionalSubmatch(matches, 3)
}

func parseCurrencyCopper(value string) int64 {
	var total int64
	for _, match := range currencyPartRe.FindAllStringSubmatch(value, -1) {
		if len(match) < 3 {
			continue
		}
		amount, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			continue
		}
		switch strings.ToLower(match[2]) {
		case "platinum", "plat", "pp", "p":
			total += amount * 1000
		case "gold", "gp", "g":
			total += amount * 100
		case "silver", "sp", "s":
			total += amount * 10
		case "copper", "cp", "c":
			total += amount
		}
	}
	return total
}

func formatCurrency(copper int64) string {
	if copper <= 0 {
		return "0 cp"
	}
	pp := copper / 1000
	copper %= 1000
	gp := copper / 100
	copper %= 100
	sp := copper / 10
	cp := copper % 10
	parts := make([]string, 0, 4)
	if pp > 0 {
		parts = append(parts, fmt.Sprintf("%d pp", pp))
	}
	if gp > 0 {
		parts = append(parts, fmt.Sprintf("%d gp", gp))
	}
	if sp > 0 {
		parts = append(parts, fmt.Sprintf("%d sp", sp))
	}
	if cp > 0 {
		parts = append(parts, fmt.Sprintf("%d cp", cp))
	}
	return strings.Join(parts, " ")
}

func buildLootNPCSummaries(values map[string]map[string]int) []LootNPCSummary {
	summaries := make([]LootNPCSummary, 0, len(values))
	for npc, items := range values {
		counts := buildLootCounts(items)
		total := 0
		for _, count := range counts {
			total += count.Count
		}
		summaries = append(summaries, LootNPCSummary{NPC: npc, TotalDrops: total, ItemTypes: len(counts), Items: counts})
	}
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].TotalDrops == summaries[j].TotalDrops {
			return summaries[i].NPC < summaries[j].NPC
		}
		return summaries[i].TotalDrops > summaries[j].TotalDrops
	})
	return summaries
}

func buildLootItemSummaries(values map[string]map[string]int) []LootItemSummary {
	summaries := make([]LootItemSummary, 0, len(values))
	for item, npcs := range values {
		counts := buildLootCounts(npcs)
		total := 0
		for _, count := range counts {
			total += count.Count
		}
		summaries = append(summaries, LootItemSummary{Item: item, TotalDrops: total, NPCCount: len(counts), NPCs: counts})
	}
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].TotalDrops == summaries[j].TotalDrops {
			return summaries[i].Item < summaries[j].Item
		}
		return summaries[i].TotalDrops > summaries[j].TotalDrops
	})
	return summaries
}

func buildLootCounts(values map[string]int) []LootCount {
	counts := make([]LootCount, 0, len(values))
	for name, count := range values {
		counts = append(counts, LootCount{Name: name, Count: count})
	}
	sort.Slice(counts, func(i, j int) bool {
		if counts[i].Count == counts[j].Count {
			return counts[i].Name < counts[j].Name
		}
		return counts[i].Count > counts[j].Count
	})
	return counts
}

func sortedMilestoneCounts(values map[string]int, countFirst bool) []MilestoneCount {
	counts := make([]MilestoneCount, 0, len(values))
	for name, count := range values {
		name = strings.TrimSpace(name)
		if name == "" || count <= 0 {
			continue
		}
		counts = append(counts, MilestoneCount{Name: name, Count: count})
	}
	sort.Slice(counts, func(i, j int) bool {
		if countFirst && counts[i].Count != counts[j].Count {
			return counts[i].Count > counts[j].Count
		}
		return counts[i].Name < counts[j].Name
	})
	return counts
}

func sortedMilestoneCountsByLastSeen(values map[string]int, lastSeen map[string]int64) []MilestoneCount {
	counts := make([]MilestoneCount, 0, len(values))
	for name, count := range values {
		name = strings.TrimSpace(name)
		if name == "" || count <= 0 {
			continue
		}
		counts = append(counts, MilestoneCount{Name: name, Count: count})
	}
	sort.Slice(counts, func(i, j int) bool {
		left := lastSeen[counts[i].Name]
		right := lastSeen[counts[j].Name]
		if left != right {
			return left > right
		}
		return counts[i].Name < counts[j].Name
	})
	return counts
}

func isNamedKillTarget(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, r := range name {
		if r >= 'A' && r <= 'Z' {
			return true
		}
	}
	return false
}

func lootTotalDrops(npcs []LootNPCSummary) int {
	var total int
	for _, npc := range npcs {
		total += npc.TotalDrops
	}
	return total
}

func nullString(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return strings.TrimSpace(value.String)
}

func optionalSubmatch(matches []string, index int) string {
	if index >= 0 && index < len(matches) {
		return strings.TrimSpace(matches[index])
	}
	return ""
}

func validClassification(classification string) bool {
	switch classification {
	case "unknown", "player", "player_pet", "npc", "npc_pet", "named_npc":
		return true
	default:
		return false
	}
}

func rawLineHash(logFile string, lineNumber int, rawLine string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", logFile, lineNumber, rawLine)))
	return hex.EncodeToString(sum[:])
}

func extractTimestamp(rawLine string) sql.NullString {
	if strings.HasPrefix(rawLine, "[") {
		if idx := strings.Index(rawLine, "] "); idx > 1 {
			return sql.NullString{String: rawLine[1:idx], Valid: true}
		}
	}
	return sql.NullString{}
}

func emptyToNil(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}
