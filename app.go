package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	eventdb "EQParser/internal/db"
	eqparser "EQParser/internal/parser"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context

	liveMu             sync.Mutex
	liveCancel         context.CancelFunc
	liveStatus         LiveTailStatus
	liveActors         map[string]struct{}
	liveTargets        map[string]struct{}
	liveStartID        int64
	liveLineBase       int
	liveSessionStarted bool

	store *eventdb.Store
}

// LogSummary is the current UI-facing coverage report. It intentionally keeps
// unknown examples visible because the parser is being grown from real log
// feedback batches.
type LogSummary struct {
	ParserVersion             string   `json:"parserVersion"`
	ParserSelfCheck           string   `json:"parserSelfCheck"`
	LineCount                 int      `json:"lineCount"`
	ChatEvents                int      `json:"chatEvents"`
	CombatEvents              int      `json:"combatEvents"`
	CastingEvents             int      `json:"castingEvents"`
	MeleeHits                 int      `json:"meleeHits"`
	MeleeMisses               int      `json:"meleeMisses"`
	SpellHits                 int      `json:"spellHits"`
	DotTicks                  int      `json:"dotTicks"`
	TotalDamage               int      `json:"totalDamage"`
	MeleeAvoids               int      `json:"meleeAvoids"`
	UnknownLines              int      `json:"unknownLines"`
	UnknownExamples           []string `json:"unknownExamples"`
	UnknownNormalizedExamples []string `json:"unknownNormalizedExamples"`
	ZoneEvents                int      `json:"zoneEvents"`
	SystemEvents              int      `json:"systemEvents"`
	AchievementEvents         int      `json:"achievementEvents"`
	ChannelEvents             int      `json:"channelEvents"`
	LoadingEvents             int      `json:"loadingEvents"`
	SpellSystemEvents         int      `json:"spellSystemEvents"`
	HealEvents                int      `json:"healEvents"`
	TotalHealing              int      `json:"totalHealing"`
	StatusEvents              int      `json:"statusEvents"`
	EffectEvents              int      `json:"effectEvents"`
	ActorsFound               int      `json:"actorsFound"`
	TargetsFound              int      `json:"targetsFound"`
}

type LogFileEntry struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	IsDir        bool   `json:"isDir"`
	SizeBytes    int64  `json:"sizeBytes"`
	ModifiedAt   string `json:"modifiedAt"`
	modifiedUnix int64
}

type LogDirectoryListing struct {
	Path       string         `json:"path"`
	ParentPath string         `json:"parentPath"`
	Entries    []LogFileEntry `json:"entries"`
}

type EntityClassification struct {
	Name           string  `json:"name"`
	Classification string  `json:"classification"`
	Confidence     float64 `json:"confidence"`
	Source         string  `json:"source"`
}

type SeedImportResult struct {
	Loaded  int `json:"loaded"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
}

type LogArchiveResult struct {
	Renamed int      `json:"renamed"`
	Skipped int      `json:"skipped"`
	Files   []string `json:"files"`
}

type ArchiveLoadStatus struct {
	Path      string `json:"path"`
	Lines     int    `json:"lines"`
	Persisted int    `json:"persisted"`
	Done      bool   `json:"done"`
	Error     string `json:"error"`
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
	NPC        string      `json:"npc"`
	TotalDrops int         `json:"totalDrops"`
	ItemTypes  int         `json:"itemTypes"`
	Items      []LootCount `json:"items"`
}

type LootItemSummary struct {
	Item       string      `json:"item"`
	TotalDrops int         `json:"totalDrops"`
	NPCCount   int         `json:"npcCount"`
	NPCs       []LootCount `json:"npcs"`
}

type LootCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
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
	Actor          string                  `json:"actor"`
	Classification string                  `json:"classification"`
	Confidence     float64                 `json:"confidence"`
	Damage         int                     `json:"damage"`
	DPS            float64                 `json:"dps"`
	Sources        []EncounterDamageSource `json:"sources"`
}

type EncounterIncomingTarget struct {
	Target string                `json:"target"`
	Damage int                   `json:"damage"`
	DPS    float64               `json:"dps"`
	Actors []EncounterActorTotal `json:"actors"`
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
	ID              int                       `json:"id"`
	StartTime       string                    `json:"startTime"`
	EndTime         string                    `json:"endTime"`
	DurationSeconds int                       `json:"durationSeconds"`
	TotalDamage     int                       `json:"totalDamage"`
	OutgoingDamage  int                       `json:"outgoingDamage"`
	OutgoingDPS     float64                   `json:"outgoingDps"`
	IncomingDamage  int                       `json:"incomingDamage"`
	IncomingDPS     float64                   `json:"incomingDps"`
	OutgoingHealing int                       `json:"outgoingHealing"`
	OutgoingHPS     float64                   `json:"outgoingHps"`
	IncomingHealing int                       `json:"incomingHealing"`
	IncomingHPS     float64                   `json:"incomingHps"`
	PrimaryTarget   string                    `json:"primaryTarget"`
	Actors          []EncounterActorTotal     `json:"actors"`
	OutgoingActors  []EncounterActorTotal     `json:"outgoingActors"`
	IncomingActors  []EncounterActorTotal     `json:"incomingActors"`
	IncomingTargets []EncounterIncomingTarget `json:"incomingTargets"`
	HealingActors   []EncounterActorTotal     `json:"healingActors"`
	HealingTargets  []EncounterIncomingTarget `json:"healingTargets"`
}

type SessionSummary struct {
	LogPath           string                    `json:"logPath"`
	PlayerName        string                    `json:"playerName"`
	StartTime         string                    `json:"startTime"`
	EndTime           string                    `json:"endTime"`
	DurationSeconds   int                       `json:"durationSeconds"`
	ExperiencePercent float64                   `json:"experiencePercent"`
	ExperienceEvents  int                       `json:"experienceEvents"`
	AAPoints          int                       `json:"aaPoints"`
	ExperiencePerHour float64                   `json:"experiencePerHour"`
	CurrencyCopper    int64                     `json:"currencyCopper"`
	Currency          string                    `json:"currency"`
	FightSeconds      int                       `json:"fightSeconds"`
	FriendlyDamage    int                       `json:"friendlyDamage"`
	FriendlyDPS       float64                   `json:"friendlyDps"`
	IncomingDamage    int                       `json:"incomingDamage"`
	IncomingDPS       float64                   `json:"incomingDps"`
	FriendlyHealing   int                       `json:"friendlyHealing"`
	FriendlyHPS       float64                   `json:"friendlyHps"`
	OutgoingActors    []EncounterActorTotal     `json:"outgoingActors"`
	IncomingActors    []EncounterActorTotal     `json:"incomingActors"`
	IncomingTargets   []EncounterIncomingTarget `json:"incomingTargets"`
	HealingActors     []EncounterActorTotal     `json:"healingActors"`
	HealingTargets    []EncounterIncomingTarget `json:"healingTargets"`
	Milestones        SessionMilestones         `json:"milestones"`
}

type MilestoneCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type BiggestCritSummary struct {
	Time    string `json:"time"`
	Actor   string `json:"actor"`
	Target  string `json:"target"`
	Source  string `json:"source"`
	Amount  int    `json:"amount"`
	Details string `json:"details"`
}

type BestFightDPSSummary struct {
	ID              int     `json:"id"`
	StartTime       string  `json:"startTime"`
	PrimaryTarget   string  `json:"primaryTarget"`
	Damage          int     `json:"damage"`
	DPS             float64 `json:"dps"`
	DurationSeconds int     `json:"durationSeconds"`
}

type SessionMilestones struct {
	LevelGains      int                  `json:"levelGains"`
	HighestLevel    string               `json:"highestLevel"`
	AAGained        int                  `json:"aaGained"`
	Deaths          int                  `json:"deaths"`
	ZonesVisited    []MilestoneCount     `json:"zonesVisited"`
	NamedMobsKilled []MilestoneCount     `json:"namedMobsKilled"`
	TotalItemDrops  int                  `json:"totalItemDrops"`
	BiggestCrit     *BiggestCritSummary  `json:"biggestCrit,omitempty"`
	BestFightDPS    *BestFightDPSSummary `json:"bestFightDps,omitempty"`
	KillsByNPC      []MilestoneCount     `json:"killsByNpc"`
}

// LiveTailStatus is emitted while tailing a selected log. The tail starts at
// EOF and only counts lines appended after StartLiveTail is called.
type LiveTailStatus struct {
	Running        bool                   `json:"running"`
	LogPath        string                 `json:"logPath"`
	DeadLetterPath string                 `json:"deadLetterPath"`
	TotalLines     int                    `json:"totalLines"`
	ParsedLines    int                    `json:"parsedLines"`
	UnknownLines   int                    `json:"unknownLines"`
	ActorsFound    int                    `json:"actorsFound"`
	TargetsFound   int                    `json:"targetsFound"`
	ActorNames     []string               `json:"actorNames"`
	TargetNames    []string               `json:"targetNames"`
	ActorEntities  []EntityClassification `json:"actorEntities"`
	TargetEntities []EntityClassification `json:"targetEntities"`
	RecentUnknowns []string               `json:"recentUnknowns"`
	LastError      string                 `json:"lastError"`
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	store, err := eventdb.OpenDefault()
	if err != nil {
		runtime.LogErrorf(ctx, "database open failed: %v", err)
		return
	}
	a.store = store
}

func (a *App) shutdown(ctx context.Context) {
	_, _ = a.StopLiveTail()
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) SelectLogFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select EverQuest Log File",
		Filters: []runtime.FileFilter{
			{DisplayName: "Text Files (*.txt)", Pattern: "*.txt"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
}

func (a *App) SelectLiveLogFile() (string, error) {
	path, err := a.SelectLogFile()
	if err != nil || strings.TrimSpace(path) == "" {
		return path, err
	}

	return a.SetLiveLogFile(path)
}

func (a *App) BrowseLogDirectory(path string) (LogDirectoryListing, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		path = defaultLogDirectory()
	}

	info, err := os.Stat(path)
	if err != nil {
		return LogDirectoryListing{}, err
	}
	if !info.IsDir() {
		path = filepath.Dir(path)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return LogDirectoryListing{}, err
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return LogDirectoryListing{}, err
	}

	listing := LogDirectoryListing{
		Path:       path,
		ParentPath: parentDirectory(path),
		Entries:    make([]LogFileEntry, 0, len(entries)),
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if !info.IsDir() && !strings.EqualFold(filepath.Ext(info.Name()), ".txt") {
			continue
		}
		listing.Entries = append(listing.Entries, LogFileEntry{
			Name:         info.Name(),
			Path:         filepath.Join(path, info.Name()),
			IsDir:        info.IsDir(),
			SizeBytes:    info.Size(),
			ModifiedAt:   info.ModTime().Format("Jan 02 15:04"),
			modifiedUnix: info.ModTime().UnixNano(),
		})
	}
	sort.Slice(listing.Entries, func(i, j int) bool {
		if listing.Entries[i].IsDir != listing.Entries[j].IsDir {
			return listing.Entries[i].IsDir
		}
		if listing.Entries[i].modifiedUnix != listing.Entries[j].modifiedUnix {
			return listing.Entries[i].modifiedUnix > listing.Entries[j].modifiedUnix
		}
		return strings.ToLower(listing.Entries[i].Name) < strings.ToLower(listing.Entries[j].Name)
	})

	return listing, nil
}

func (a *App) SetLiveLogFile(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s is a directory", path)
	}

	a.liveMu.Lock()
	a.liveStatus = LiveTailStatus{
		LogPath:        path,
		DeadLetterPath: deadLetterPath(path),
	}
	a.liveActors = map[string]struct{}{}
	a.liveTargets = map[string]struct{}{}
	a.liveStartID = 0
	a.liveLineBase = 0
	a.liveSessionStarted = false
	a.liveMu.Unlock()
	a.emitLiveTailStatus()

	return path, nil
}

func (a *App) ArchiveActiveLogFiles(path string) (LogArchiveResult, error) {
	var result LogArchiveResult
	path = strings.TrimSpace(path)
	if path == "" {
		a.liveMu.Lock()
		path = a.liveStatus.LogPath
		a.liveMu.Unlock()
	}
	if path == "" {
		path = defaultLogDirectory()
	}

	info, err := os.Stat(path)
	if err == nil && !info.IsDir() {
		path = filepath.Dir(path)
	} else if err != nil && filepath.Ext(path) != "" {
		path = filepath.Dir(path)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return result, err
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return result, err
	}

	_, _ = a.StopLiveTail()

	stamp := time.Now().Format("20060102-150405")
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		lowerName := strings.ToLower(name)
		if !strings.HasPrefix(lowerName, "eqlog") || !strings.HasSuffix(lowerName, ".txt") || strings.HasSuffix(lowerName, ".old.txt") {
			result.Skipped++
			continue
		}

		source := filepath.Join(path, name)
		target := strings.TrimSuffix(source, filepath.Ext(source)) + ".old.txt"
		if _, err := os.Stat(target); err == nil {
			target = strings.TrimSuffix(source, filepath.Ext(source)) + ".old." + stamp + ".txt"
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return result, err
		}

		if err := os.Rename(source, target); err != nil {
			return result, err
		}
		result.Renamed++
		result.Files = append(result.Files, filepath.Base(target))
	}

	a.liveMu.Lock()
	selectedLog := a.liveStatus.LogPath
	deadPath := ""
	if selectedLog != "" {
		deadPath = deadLetterPath(selectedLog)
	}
	a.liveStatus = LiveTailStatus{
		LogPath:        selectedLog,
		DeadLetterPath: deadPath,
	}
	a.liveActors = map[string]struct{}{}
	a.liveTargets = map[string]struct{}{}
	a.liveStartID = 0
	a.liveLineBase = 0
	a.liveSessionStarted = false
	a.liveMu.Unlock()
	a.emitLiveTailStatus()

	return result, nil
}

func (a *App) StartLiveTail(path string) (LiveTailStatus, error) {
	if strings.TrimSpace(path) == "" {
		return LiveTailStatus{}, errors.New("no live log file selected")
	}

	info, err := os.Stat(path)
	if err != nil {
		return LiveTailStatus{}, err
	}
	if info.IsDir() {
		return LiveTailStatus{}, fmt.Errorf("%s is a directory", path)
	}

	a.StopLiveTail()

	liveStartID, err := a.maxRawLineID(path)
	if err != nil {
		return LiveTailStatus{}, err
	}
	lineBase, err := countCompleteLines(path, info.Size())
	if err != nil {
		return LiveTailStatus{}, err
	}

	ctx, cancel := context.WithCancel(a.ctx)
	status := LiveTailStatus{
		Running:        true,
		LogPath:        path,
		DeadLetterPath: deadLetterPath(path),
	}

	a.liveMu.Lock()
	a.liveCancel = cancel
	a.liveStatus = status
	a.liveActors = map[string]struct{}{}
	a.liveTargets = map[string]struct{}{}
	a.liveStartID = liveStartID
	a.liveLineBase = lineBase
	a.liveSessionStarted = true
	a.liveMu.Unlock()
	a.emitLiveTailStatus()

	go a.tailLog(ctx, path, status.DeadLetterPath, info.Size())

	return status, nil
}

func (a *App) StopLiveTail() (LiveTailStatus, error) {
	a.liveMu.Lock()
	cancel := a.liveCancel
	a.liveCancel = nil
	if cancel != nil {
		cancel()
	}
	a.liveStatus.Running = false
	status := a.liveStatus
	a.liveMu.Unlock()

	if cancel != nil {
		a.emitLiveTailStatus()
	}

	return status, nil
}

func (a *App) GetLiveTailStatus() LiveTailStatus {
	a.liveMu.Lock()
	status := cloneLiveTailStatus(a.liveStatus)
	a.liveMu.Unlock()
	return a.withEntityDetails(status)
}

func (a *App) SetEntityClassification(name string, classification string) (LiveTailStatus, error) {
	if a.store == nil {
		return LiveTailStatus{}, errors.New("database is not available")
	}

	if err := a.store.SetManualClassification(context.Background(), name, classification); err != nil {
		return LiveTailStatus{}, err
	}

	a.liveMu.Lock()
	status := cloneLiveTailStatus(a.liveStatus)
	a.liveMu.Unlock()

	status = a.withEntityDetails(status)
	a.emitLiveTailStatusValue(status)
	return status, nil
}

func (a *App) ImportEntitySeeds() (SeedImportResult, error) {
	if a.store == nil {
		return SeedImportResult{}, errors.New("database is not available")
	}

	seeds, err := readEntitySeedFiles()
	if err != nil {
		return SeedImportResult{}, err
	}
	result, err := a.store.ImportSeedClassifications(context.Background(), seeds)
	if err != nil {
		return SeedImportResult{}, err
	}

	a.liveMu.Lock()
	status := cloneLiveTailStatus(a.liveStatus)
	a.liveMu.Unlock()
	a.emitLiveTailStatusValue(a.withEntityDetails(status))

	return SeedImportResult{
		Loaded:  result.Loaded,
		Updated: result.Updated,
		Skipped: result.Skipped,
	}, nil
}

func (a *App) GetLootSummary(logPath string) (LootSummary, error) {
	if a.store == nil {
		return LootSummary{}, errors.New("database is not available")
	}
	logPath = strings.TrimSpace(logPath)
	a.liveMu.Lock()
	liveLogPath := a.liveStatus.LogPath
	liveStartID := a.liveStartID
	liveSessionStarted := a.liveSessionStarted
	a.liveMu.Unlock()

	var row eventdb.LootSummary
	var err error
	if logPath != "" && logPath == liveLogPath && liveSessionStarted {
		row, err = a.store.LootSummarySinceRawID(context.Background(), logPath, liveStartID)
	} else if logPath != "" && logPath == liveLogPath {
		row = eventdb.LootSummary{}
	} else {
		row, err = a.store.LootSummary(context.Background(), logPath)
	}
	if err != nil {
		return LootSummary{}, err
	}
	return convertLootSummary(row), nil
}

func (a *App) GetSessionSummary(logPath string) (SessionSummary, error) {
	if a.store == nil {
		return SessionSummary{}, errors.New("database is not available")
	}

	a.liveMu.Lock()
	liveLogPath := a.liveStatus.LogPath
	liveStartID := a.liveStartID
	liveSessionStarted := a.liveSessionStarted
	a.liveMu.Unlock()

	var progress eventdb.SessionProgressionSummary
	var err error
	if logPath != "" && logPath == liveLogPath && liveSessionStarted {
		progress, err = a.store.SessionProgressionSummarySinceRawID(context.Background(), logPath, liveStartID)
	} else if logPath != "" && logPath == liveLogPath {
		progress = eventdb.SessionProgressionSummary{}
	} else {
		progress, err = a.store.SessionProgressionSummary(context.Background(), logPath)
	}
	if err != nil {
		return SessionSummary{}, err
	}

	loot, err := a.GetLootSummary(logPath)
	if err != nil {
		return SessionSummary{}, err
	}
	encounters, err := a.GetCombatEncounters(logPath)
	if err != nil {
		return SessionSummary{}, err
	}
	var milestones eventdb.SessionMilestonesSummary
	if logPath != "" && logPath == liveLogPath && liveSessionStarted {
		milestones, err = a.store.SessionMilestonesSummarySinceRawID(context.Background(), logPath, liveStartID)
	} else if logPath != "" && logPath == liveLogPath {
		milestones = eventdb.SessionMilestonesSummary{}
	} else {
		milestones, err = a.store.SessionMilestonesSummary(context.Background(), logPath)
	}
	if err != nil {
		return SessionSummary{}, err
	}

	playerName := inferPlayerName(logPath)
	summary := SessionSummary{
		LogPath:           logPath,
		PlayerName:        playerName,
		StartTime:         progress.StartTime,
		EndTime:           progress.EndTime,
		ExperiencePercent: progress.ExperiencePercent,
		ExperienceEvents:  progress.ExperienceEvents,
		AAPoints:          progress.AAPoints,
		CurrencyCopper:    loot.CurrencyCopper,
		Currency:          loot.Currency,
		Milestones: SessionMilestones{
			LevelGains:      milestones.LevelGains,
			HighestLevel:    milestones.HighestLevel,
			AAGained:        progress.AAPoints,
			Deaths:          milestones.Deaths,
			ZonesVisited:    convertMilestoneCounts(milestones.ZonesVisited),
			NamedMobsKilled: convertMilestoneCounts(milestones.NamedMobsKilled),
			TotalItemDrops:  loot.TotalDrops,
			KillsByNPC:      convertMilestoneCounts(milestones.KillsByNPC),
		},
	}
	summary.DurationSeconds = sessionDurationSeconds(progress.StartTime, progress.EndTime)
	if summary.DurationSeconds > 0 {
		summary.ExperiencePerHour = progress.ExperiencePercent / (float64(summary.DurationSeconds) / 3600)
	}

	var outgoingActors []EncounterActorTotal
	var incomingActors []EncounterActorTotal
	var healingActors []EncounterActorTotal
	for _, encounter := range encounters {
		duration := encounter.DurationSeconds
		if duration < 1 {
			duration = 1
		}
		summary.FightSeconds += duration
		summary.FriendlyDamage += encounter.OutgoingDamage
		summary.IncomingDamage += encounter.IncomingDamage
		summary.FriendlyHealing += encounter.OutgoingHealing
		outgoingActors = append(outgoingActors, encounter.OutgoingActors...)
		incomingActors = append(incomingActors, encounter.IncomingActors...)
		healingActors = append(healingActors, encounter.HealingActors...)
		if summary.Milestones.BestFightDPS == nil || encounter.OutgoingDPS > summary.Milestones.BestFightDPS.DPS {
			summary.Milestones.BestFightDPS = &BestFightDPSSummary{
				ID:              encounter.ID,
				StartTime:       encounter.StartTime,
				PrimaryTarget:   encounter.PrimaryTarget,
				Damage:          encounter.OutgoingDamage,
				DPS:             encounter.OutgoingDPS,
				DurationSeconds: encounter.DurationSeconds,
			}
		}
		if crit := biggestEncounterCrit(encounter); crit != nil {
			if summary.Milestones.BiggestCrit == nil || crit.Amount > summary.Milestones.BiggestCrit.Amount {
				summary.Milestones.BiggestCrit = crit
			}
		}
	}
	if summary.FightSeconds < 1 {
		summary.FightSeconds = 0
	}
	rateDuration := summary.FightSeconds
	if rateDuration < 1 {
		rateDuration = 1
	}
	summary.FriendlyDPS = float64(summary.FriendlyDamage) / float64(rateDuration)
	summary.IncomingDPS = float64(summary.IncomingDamage) / float64(rateDuration)
	summary.FriendlyHPS = float64(summary.FriendlyHealing) / float64(rateDuration)
	summary.OutgoingActors = aggregateActorTotals(outgoingActors, rateDuration, playerName)
	summary.IncomingActors = aggregateActorTotals(incomingActors, rateDuration, playerName)
	summary.IncomingTargets = splitIncomingActorsByTarget(summary.IncomingActors, rateDuration)
	summary.HealingActors = aggregateActorTotals(healingActors, rateDuration, playerName)
	summary.HealingTargets = splitIncomingActorsByTargetFiltered(summary.HealingActors, rateDuration, true, true, playerName)
	return summary, nil
}

func (a *App) GetChatSummary(logPath string) (ChatSummary, error) {
	if a.store == nil {
		return ChatSummary{}, errors.New("database is not available")
	}
	logPath = strings.TrimSpace(logPath)
	a.liveMu.Lock()
	liveLogPath := a.liveStatus.LogPath
	liveStartID := a.liveStartID
	liveSessionStarted := a.liveSessionStarted
	a.liveMu.Unlock()

	var row eventdb.ChatSummary
	var err error
	if logPath != "" && logPath == liveLogPath && liveSessionStarted {
		row, err = a.store.ChatSummarySinceRawID(context.Background(), logPath, liveStartID)
	} else if logPath != "" && logPath == liveLogPath {
		row = eventdb.ChatSummary{}
	} else {
		row, err = a.store.ChatSummary(context.Background(), logPath)
	}
	if err != nil {
		return ChatSummary{}, err
	}
	return convertChatSummary(row), nil
}

func (a *App) GetCombatEncounters(logPath string) ([]EncounterSummary, error) {
	if a.store == nil {
		return nil, errors.New("database is not available")
	}
	logPath = strings.TrimSpace(logPath)
	a.liveMu.Lock()
	liveLogPath := a.liveStatus.LogPath
	liveStartID := a.liveStartID
	liveSessionStarted := a.liveSessionStarted
	a.liveMu.Unlock()

	var rows []eventdb.EncounterSummary
	var err error
	if logPath != "" && logPath == liveLogPath && liveSessionStarted {
		rows, err = a.store.CombatEncountersSinceRawID(context.Background(), logPath, liveStartID)
	} else if logPath != "" && logPath == liveLogPath {
		rows = nil
	} else {
		rows, err = a.store.CombatEncounters(context.Background(), logPath)
	}
	if err != nil {
		return nil, err
	}

	actorNames := make([]string, 0)
	seenActors := map[string]struct{}{}
	for _, row := range rows {
		for _, actor := range row.Actors {
			if _, seen := seenActors[actor.Actor]; seen {
				continue
			}
			seenActors[actor.Actor] = struct{}{}
			actorNames = append(actorNames, actor.Actor)
		}
		for _, actor := range row.HealingActors {
			if _, seen := seenActors[actor.Actor]; seen {
				continue
			}
			seenActors[actor.Actor] = struct{}{}
			actorNames = append(actorNames, actor.Actor)
		}
	}
	classifications, err := a.store.EntityClassifications(context.Background(), actorNames)
	if err != nil {
		return nil, err
	}
	classByName := map[string]EntityClassification{}
	for _, classification := range classifications {
		classByName[classification.Name] = EntityClassification{
			Name:           classification.Name,
			Classification: classification.Classification,
			Confidence:     classification.Confidence,
			Source:         classification.Source,
		}
	}

	encounters := make([]EncounterSummary, 0, len(rows))
	for _, row := range rows {
		actors := make([]EncounterActorTotal, 0, len(row.Actors))
		outgoingActors := make([]EncounterActorTotal, 0, len(row.Actors))
		incomingActors := make([]EncounterActorTotal, 0, len(row.Actors))
		var outgoingDamage int
		var incomingDamage int
		for _, actor := range row.Actors {
			sources := make([]EncounterDamageSource, 0, len(actor.Sources))
			for _, source := range actor.Sources {
				instances := make([]EncounterSourceInstance, 0, len(source.Instances))
				for _, instance := range source.Instances {
					instances = append(instances, EncounterSourceInstance{
						Time:      instance.Time,
						Target:    instance.Target,
						EventType: instance.EventType,
						Amount:    instance.Amount,
						Detail:    instance.Detail,
					})
				}
				sources = append(sources, EncounterDamageSource{
					Name:        source.Name,
					Damage:      source.Damage,
					DPS:         source.DPS,
					Landed:      source.Landed,
					Attempted:   source.Attempted,
					Accuracy:    source.Accuracy,
					HasAccuracy: source.HasAccuracy,
					Criticals:   source.Criticals,
					CritRate:    source.CritRate,
					HasCritRate: source.HasCritRate,
					IsMelee:     source.IsMelee,
					Instances:   instances,
				})
			}
			classification, confidence := encounterActorClassification(actor.Actor, classByName)
			actorTotal := EncounterActorTotal{
				Actor:          actor.Actor,
				Classification: classification,
				Confidence:     confidence,
				Damage:         actor.Damage,
				DPS:            actor.DPS,
				Sources:        sources,
			}
			actors = append(actors, actorTotal)
			if isOutgoingClassification(classification) {
				outgoingActors = append(outgoingActors, actorTotal)
				outgoingDamage += actor.Damage
			} else {
				incomingActors = append(incomingActors, actorTotal)
				incomingDamage += actor.Damage
			}
		}
		duration := row.DurationSeconds
		if duration < 1 {
			duration = 1
		}
		primaryTarget := highestOutgoingTarget(outgoingActors)
		if primaryTarget == "" {
			primaryTarget = row.PrimaryTarget
		}
		healingActors := convertEncounterActors(row.HealingActors, classByName)
		var healingTotal int
		for _, actor := range healingActors {
			healingTotal += actor.Damage
		}
		incomingTargets := splitIncomingActorsByTarget(incomingActors, duration)
		playerName := inferPlayerName(logPath)
		healingActors = normalizeActorTotalsForPlayer(healingActors, duration, playerName)
		healingTargets := splitIncomingActorsByTargetFiltered(healingActors, duration, true, true, playerName)
		encounters = append(encounters, EncounterSummary{
			ID:              row.ID,
			StartTime:       row.StartTime,
			EndTime:         row.EndTime,
			DurationSeconds: row.DurationSeconds,
			TotalDamage:     outgoingDamage,
			OutgoingDamage:  outgoingDamage,
			OutgoingDPS:     float64(outgoingDamage) / float64(duration),
			IncomingDamage:  incomingDamage,
			IncomingDPS:     float64(incomingDamage) / float64(duration),
			OutgoingHealing: healingTotal,
			OutgoingHPS:     float64(healingTotal) / float64(duration),
			IncomingHealing: healingTotal,
			IncomingHPS:     float64(healingTotal) / float64(duration),
			PrimaryTarget:   primaryTarget,
			Actors:          actors,
			OutgoingActors:  outgoingActors,
			IncomingActors:  incomingActors,
			IncomingTargets: incomingTargets,
			HealingActors:   healingActors,
			HealingTargets:  healingTargets,
		})
	}
	sort.Slice(encounters, func(i, j int) bool {
		left, leftOK := parseEncounterTime(encounters[i].StartTime)
		right, rightOK := parseEncounterTime(encounters[j].StartTime)
		if leftOK && rightOK && !left.Equal(right) {
			return left.After(right)
		}
		if leftOK != rightOK {
			return leftOK
		}
		return encounters[i].ID > encounters[j].ID
	})
	return encounters, nil
}

func (a *App) ReadDeadLetterTail(path string) ([]string, error) {
	if strings.TrimSpace(path) == "" {
		a.liveMu.Lock()
		path = a.liveStatus.DeadLetterPath
		a.liveMu.Unlock()
	}
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}

	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	lines := make([]string, 0, 200)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		if len(lines) > 200 {
			copy(lines, lines[len(lines)-200:])
			lines = lines[:200]
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func (a *App) AnalyzeLog(path string) (LogSummary, error) {
	a.emitArchiveLoadStatus(ArchiveLoadStatus{Path: path})
	file, err := os.Open(path)
	if err != nil {
		a.emitArchiveLoadStatus(ArchiveLoadStatus{Path: path, Error: err.Error(), Done: true})
		return LogSummary{}, err
	}
	defer file.Close()

	selfCheck := "pickzone=nil"
	if event := eqparser.ParseCombatLine("[Fri May 29 21:50:59 2026] You must wait 5 minutes between switching zones using /pickzone. Remaining wait: 281 seconds."); event != nil {
		selfCheck = event.EventFamily + "/" + event.EventType
	}

	summary := LogSummary{
		ParserVersion:   eqparser.Version,
		ParserSelfCheck: selfCheck,
	}
	actors := map[string]struct{}{}
	targets := map[string]struct{}{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	pendingLines := make([]eventdb.ParsedLine, 0, 250)
	persistedLines := 0
	flushPendingLines := func() error {
		if len(pendingLines) == 0 || a.store == nil {
			pendingLines = pendingLines[:0]
			return nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		if err := a.store.SaveLines(ctx, pendingLines); err != nil {
			return err
		}
		persistedLines += len(pendingLines)
		pendingLines = pendingLines[:0]
		a.emitArchiveLoadStatus(ArchiveLoadStatus{Path: path, Lines: summary.LineCount, Persisted: persistedLines})
		return nil
	}

	for scanner.Scan() {
		line := scanner.Text()
		summary.LineCount++

		event := eqparser.ParseCombatLine(line)
		if event == nil {
			// Try the normalized message body once more before counting the line
			// unknown. This catches odd timestamp/control-character cases without
			// hiding truly new message formats from the feedback loop.
			event = eqparser.ParseCombatLine(eqparser.StripTimestamp(line))
		}

		if event == nil {
			summary.UnknownLines++

			if len(summary.UnknownExamples) < 100 {
				summary.UnknownExamples = append(
					summary.UnknownExamples,
					line,
				)
				summary.UnknownNormalizedExamples = append(
					summary.UnknownNormalizedExamples,
					eqparser.StripTimestamp(line),
				)
			}

			continue
		}

		pendingLines = append(pendingLines, eventdb.ParsedLine{LogFile: path, LineNumber: summary.LineCount, RawLine: line, Event: event})
		if len(pendingLines) >= cap(pendingLines) {
			if err := flushPendingLines(); err != nil {
				return LogSummary{}, err
			}
		}
		addActorTarget(actors, targets, event)

		summary.CombatEvents++

		switch event.EventFamily {
		case "chat":
			summary.ChatEvents++

		case "zone":
			summary.ZoneEvents++

		case "effect":
			summary.EffectEvents++

		case "system":
			summary.SystemEvents++

		case "status":
			summary.StatusEvents++

		case "achievement":
			summary.AchievementEvents++

		case "channel":
			summary.ChannelEvents++

		case "loading":
			summary.LoadingEvents++

		case "spell_system":
			summary.SpellSystemEvents++

		case "healing":
			summary.HealEvents++
			summary.TotalHealing += event.Amount

		case "melee":

			if event.EventType == "hit" {
				summary.MeleeHits++
				summary.TotalDamage += event.Amount
			}

			if event.EventType == "miss" {
				summary.MeleeMisses++
			}

			if event.EventType == "dodges" ||
				event.EventType == "parries" ||
				event.EventType == "blocks" ||
				event.EventType == "riposte" {
				summary.MeleeAvoids++
			}

		case "spell":
			summary.SpellHits++
			summary.TotalDamage += event.Amount

		case "dot":
			summary.DotTicks++
			summary.TotalDamage += event.Amount
		case "casting":
			summary.CastingEvents++
		}

	}

	if err := scanner.Err(); err != nil {
		a.emitArchiveLoadStatus(ArchiveLoadStatus{Path: path, Lines: summary.LineCount, Persisted: persistedLines, Error: err.Error(), Done: true})
		return LogSummary{}, err
	}
	if err := flushPendingLines(); err != nil {
		a.emitArchiveLoadStatus(ArchiveLoadStatus{Path: path, Lines: summary.LineCount, Persisted: persistedLines, Error: err.Error(), Done: true})
		return LogSummary{}, err
	}

	summary.ActorsFound = len(actors)
	summary.TargetsFound = len(targets)
	a.emitArchiveLoadStatus(ArchiveLoadStatus{Path: path, Lines: summary.LineCount, Persisted: persistedLines, Done: true})

	return summary, nil
}

func (a *App) tailLog(ctx context.Context, logPath string, deadPath string, offset int64) {
	var pending string
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			info, err := os.Stat(logPath)
			if err != nil {
				a.setLiveTailError(err)
				continue
			}

			size := info.Size()
			if size < offset {
				offset = 0
				pending = ""
			}
			if size == offset {
				continue
			}

			chunk := make([]byte, size-offset)
			file, err := os.Open(logPath)
			if err != nil {
				a.setLiveTailError(err)
				continue
			}
			n, err := file.ReadAt(chunk, offset)
			closeErr := file.Close()
			if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
				a.setLiveTailError(err)
				continue
			}
			if closeErr != nil {
				a.setLiveTailError(closeErr)
				continue
			}

			offset += int64(n)
			pending = a.processLiveChunk(deadPath, pending+string(chunk[:n]))
		}
	}
}

func (a *App) processLiveChunk(deadPath string, chunk string) string {
	chunk = strings.ReplaceAll(chunk, "\r\n", "\n")
	chunk = strings.ReplaceAll(chunk, "\r", "\n")

	parts := strings.Split(chunk, "\n")
	remainder := parts[len(parts)-1]

	for _, line := range parts[:len(parts)-1] {
		if line == "" {
			continue
		}
		a.processLiveLine(deadPath, line)
	}

	return remainder
}

func (a *App) processLiveLine(deadPath string, line string) {
	event := eqparser.ParseCombatLine(line)
	if event == nil {
		event = eqparser.ParseCombatLine(eqparser.StripTimestamp(line))
	}

	a.liveMu.Lock()
	a.liveStatus.TotalLines++
	lineNumber := a.liveLineBase + a.liveStatus.TotalLines
	logPath := a.liveStatus.LogPath
	if event == nil {
		a.liveStatus.UnknownLines++
		a.liveStatus.RecentUnknowns = append(a.liveStatus.RecentUnknowns, line)
		if len(a.liveStatus.RecentUnknowns) > 200 {
			a.liveStatus.RecentUnknowns = a.liveStatus.RecentUnknowns[len(a.liveStatus.RecentUnknowns)-200:]
		}
	} else {
		a.liveStatus.ParsedLines++
		if a.liveActors == nil {
			a.liveActors = map[string]struct{}{}
		}
		if a.liveTargets == nil {
			a.liveTargets = map[string]struct{}{}
		}
		addActorTarget(a.liveActors, a.liveTargets, event)
		a.liveStatus.ActorsFound = len(a.liveActors)
		a.liveStatus.TargetsFound = len(a.liveTargets)
		a.liveStatus.ActorNames = sortedNames(a.liveActors)
		a.liveStatus.TargetNames = sortedNames(a.liveTargets)
	}
	a.liveStatus.LastError = ""
	a.liveMu.Unlock()

	if err := a.saveParsedLine(logPath, lineNumber, line, event); err != nil {
		a.setLiveTailError(err)
		return
	}

	if event == nil {
		if err := appendDeadLetter(deadPath, line); err != nil {
			a.setLiveTailError(err)
			return
		}
	}

	a.liveMu.Lock()
	status := cloneLiveTailStatus(a.liveStatus)
	a.liveMu.Unlock()
	status = a.withEntityDetails(status)
	a.emitLiveTailStatusValue(status)
}

func (a *App) setLiveTailError(err error) {
	a.liveMu.Lock()
	a.liveStatus.LastError = err.Error()
	status := cloneLiveTailStatus(a.liveStatus)
	a.liveMu.Unlock()
	status = a.withEntityDetails(status)
	a.emitLiveTailStatusValue(status)
}

func (a *App) emitLiveTailStatus() {
	a.liveMu.Lock()
	status := cloneLiveTailStatus(a.liveStatus)
	a.liveMu.Unlock()
	status = a.withEntityDetails(status)
	a.emitLiveTailStatusValue(status)
}

func (a *App) emitLiveTailStatusValue(status LiveTailStatus) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "live-tail-update", status)
	}
}

func (a *App) emitArchiveLoadStatus(status ArchiveLoadStatus) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "archive-load-update", status)
	}
}

func cloneLiveTailStatus(status LiveTailStatus) LiveTailStatus {
	status.ActorNames = append([]string(nil), status.ActorNames...)
	status.TargetNames = append([]string(nil), status.TargetNames...)
	status.ActorEntities = append([]EntityClassification(nil), status.ActorEntities...)
	status.TargetEntities = append([]EntityClassification(nil), status.TargetEntities...)
	status.RecentUnknowns = append([]string(nil), status.RecentUnknowns...)
	return status
}

func (a *App) withEntityDetails(status LiveTailStatus) LiveTailStatus {
	status.ActorNames = filterClassifiableNames(status.ActorNames)
	status.TargetNames = filterClassifiableNames(status.TargetNames)
	status.ActorsFound = len(status.ActorNames)
	status.TargetsFound = len(status.TargetNames)
	status.ActorEntities = a.entityDetails(status.ActorNames)
	status.TargetEntities = a.entityDetails(status.TargetNames)
	return status
}

func (a *App) entityDetails(names []string) []EntityClassification {
	if len(names) == 0 {
		return nil
	}
	if a.store == nil {
		return fallbackEntityDetails(names)
	}

	rows, err := a.store.EntityClassifications(context.Background(), names)
	if err != nil {
		return fallbackEntityDetails(names)
	}

	entities := make([]EntityClassification, 0, len(rows))
	for _, row := range rows {
		entities = append(entities, EntityClassification{
			Name:           row.Name,
			Classification: row.Classification,
			Confidence:     row.Confidence,
			Source:         row.Source,
		})
	}
	return entities
}

func fallbackEntityDetails(names []string) []EntityClassification {
	entities := make([]EntityClassification, 0, len(names))
	for _, name := range names {
		name = eqparser.ClassifiableEntityName(name)
		if name == "" {
			continue
		}
		entities = append(entities, EntityClassification{Name: name, Classification: "unknown"})
	}
	return entities
}

func convertLootSummary(row eventdb.LootSummary) LootSummary {
	byNPC := make([]LootNPCSummary, 0, len(row.ByNPC))
	for _, npc := range row.ByNPC {
		byNPC = append(byNPC, LootNPCSummary{
			NPC:        npc.NPC,
			TotalDrops: npc.TotalDrops,
			ItemTypes:  npc.ItemTypes,
			Items:      convertLootCounts(npc.Items),
		})
	}
	byItem := make([]LootItemSummary, 0, len(row.ByItem))
	for _, item := range row.ByItem {
		byItem = append(byItem, LootItemSummary{
			Item:       item.Item,
			TotalDrops: item.TotalDrops,
			NPCCount:   item.NPCCount,
			NPCs:       convertLootCounts(item.NPCs),
		})
	}
	return LootSummary{
		CurrencyCopper: row.CurrencyCopper,
		Currency:       row.Currency,
		CurrencyEvents: row.CurrencyEvents,
		TotalDrops:     row.TotalDrops,
		UniqueItems:    row.UniqueItems,
		ByNPC:          byNPC,
		ByItem:         byItem,
	}
}

func convertChatSummary(row eventdb.ChatSummary) ChatSummary {
	sources := make([]ChatGroup, 0, len(row.Sources))
	for _, source := range row.Sources {
		messages := make([]ChatMessage, 0, len(source.Messages))
		for _, message := range source.Messages {
			messages = append(messages, ChatMessage{
				Time:    message.Time,
				Actor:   message.Actor,
				Target:  message.Target,
				Message: message.Message,
				RawLine: message.RawLine,
			})
		}
		sources = append(sources, ChatGroup{
			Name:     source.Name,
			Kind:     source.Kind,
			Count:    source.Count,
			Messages: messages,
		})
	}
	return ChatSummary{TotalMessages: row.TotalMessages, Sources: sources}
}

func convertLootCounts(rows []eventdb.LootCount) []LootCount {
	counts := make([]LootCount, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, LootCount{Name: row.Name, Count: row.Count})
	}
	return counts
}

func convertMilestoneCounts(rows []eventdb.MilestoneCount) []MilestoneCount {
	counts := make([]MilestoneCount, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, MilestoneCount{Name: row.Name, Count: row.Count})
	}
	return counts
}

func biggestEncounterCrit(encounter EncounterSummary) *BiggestCritSummary {
	var biggest *BiggestCritSummary
	for _, actor := range encounter.OutgoingActors {
		for _, source := range actor.Sources {
			for _, instance := range source.Instances {
				if instance.Amount <= 0 || !strings.Contains(strings.ToLower(instance.Detail), "critical") {
					continue
				}
				if biggest == nil || instance.Amount > biggest.Amount {
					biggest = &BiggestCritSummary{
						Time:    instance.Time,
						Actor:   actor.Actor,
						Target:  instance.Target,
						Source:  source.Name,
						Amount:  instance.Amount,
						Details: instance.Detail,
					}
				}
			}
		}
	}
	return biggest
}

func convertEncounterActors(rows []eventdb.EncounterActorTotal, classifications map[string]EntityClassification) []EncounterActorTotal {
	actors := make([]EncounterActorTotal, 0, len(rows))
	for _, row := range rows {
		sources := make([]EncounterDamageSource, 0, len(row.Sources))
		for _, source := range row.Sources {
			instances := make([]EncounterSourceInstance, 0, len(source.Instances))
			for _, instance := range source.Instances {
				instances = append(instances, EncounterSourceInstance{
					Time:      instance.Time,
					Target:    instance.Target,
					EventType: instance.EventType,
					Amount:    instance.Amount,
					Detail:    instance.Detail,
				})
			}
			sources = append(sources, EncounterDamageSource{
				Name:        source.Name,
				Damage:      source.Damage,
				DPS:         source.DPS,
				Landed:      source.Landed,
				Attempted:   source.Attempted,
				Accuracy:    source.Accuracy,
				HasAccuracy: source.HasAccuracy,
				Criticals:   source.Criticals,
				CritRate:    source.CritRate,
				HasCritRate: source.HasCritRate,
				IsMelee:     source.IsMelee,
				Instances:   instances,
			})
		}
		classification, confidence := encounterActorClassification(row.Actor, classifications)
		actors = append(actors, EncounterActorTotal{
			Actor:          row.Actor,
			Classification: classification,
			Confidence:     confidence,
			Damage:         row.Damage,
			DPS:            row.DPS,
			Sources:        sources,
		})
	}
	return actors
}

func encounterActorClassification(name string, classifications map[string]EntityClassification) (string, float64) {
	classification, ok := classifications[name]
	if !ok || strings.TrimSpace(classification.Classification) == "" || classification.Classification == "unknown" {
		return "unknown", 0.50
	}
	return classification.Classification, classification.Confidence
}

func isOutgoingClassification(classification string) bool {
	return classification == "player" || classification == "player_pet"
}

func highestOutgoingTarget(actors []EncounterActorTotal) string {
	damageByTarget := map[string]int{}
	for _, actor := range actors {
		for _, source := range actor.Sources {
			for _, instance := range source.Instances {
				if instance.Amount <= 0 {
					continue
				}
				target := strings.TrimSpace(instance.Target)
				if target == "" {
					continue
				}
				damageByTarget[target] += instance.Amount
			}
		}
	}
	var name string
	var damage int
	for target, targetDamage := range damageByTarget {
		if targetDamage > damage || (targetDamage == damage && (name == "" || target < name)) {
			name = target
			damage = targetDamage
		}
	}
	return name
}

func aggregateActorTotals(actors []EncounterActorTotal, duration int, playerName string) []EncounterActorTotal {
	if duration < 1 {
		duration = 1
	}
	type actorBucket struct {
		classification string
		confidence     float64
		sources        map[string]*EncounterDamageSource
	}
	buckets := map[string]*actorBucket{}
	for _, actor := range actors {
		actorName := normalizePlayerDisplayName(actor.Actor, playerName)
		if actorName == "" {
			continue
		}
		bucket := buckets[actorName]
		if bucket == nil {
			bucket = &actorBucket{classification: actor.Classification, confidence: actor.Confidence, sources: map[string]*EncounterDamageSource{}}
			buckets[actorName] = bucket
		}
		if bucket.classification == "" || bucket.classification == "unknown" {
			bucket.classification = actor.Classification
			bucket.confidence = actor.Confidence
		}
		for _, source := range actor.Sources {
			sourceName := strings.TrimSpace(source.Name)
			if sourceName == "" {
				sourceName = "Unknown source"
			}
			targetSource := bucket.sources[sourceName]
			if targetSource == nil {
				targetSource = &EncounterDamageSource{Name: sourceName, IsMelee: source.IsMelee}
				bucket.sources[sourceName] = targetSource
			}
			if source.IsMelee {
				targetSource.IsMelee = true
			}
			for _, instance := range source.Instances {
				instance.Target = normalizePlayerDisplayName(instance.Target, playerName)
				targetSource.Instances = append(targetSource.Instances, instance)
			}
		}
	}

	totals := make([]EncounterActorTotal, 0, len(buckets))
	for actor, bucket := range buckets {
		sources := make([]EncounterDamageSource, 0, len(bucket.sources))
		var damage int
		for _, source := range bucket.sources {
			split := splitSourceForTarget(*source, source.Instances, duration)
			sources = append(sources, split)
			damage += split.Damage
		}
		sort.Slice(sources, func(i, j int) bool {
			if sources[i].Damage == sources[j].Damage {
				return sources[i].Name < sources[j].Name
			}
			return sources[i].Damage > sources[j].Damage
		})
		totals = append(totals, EncounterActorTotal{
			Actor:          actor,
			Classification: bucket.classification,
			Confidence:     bucket.confidence,
			Damage:         damage,
			DPS:            float64(damage) / float64(duration),
			Sources:        sources,
		})
	}
	sort.Slice(totals, func(i, j int) bool {
		if totals[i].Damage == totals[j].Damage {
			return totals[i].Actor < totals[j].Actor
		}
		return totals[i].Damage > totals[j].Damage
	})
	return totals
}

func normalizeActorTotalsForPlayer(actors []EncounterActorTotal, duration int, playerName string) []EncounterActorTotal {
	if strings.TrimSpace(playerName) == "" {
		return actors
	}
	return aggregateActorTotals(actors, duration, playerName)
}

func normalizePlayerDisplayName(name string, playerName string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	playerName = strings.TrimSpace(playerName)
	lower := strings.ToLower(name)
	switch lower {
	case "you", "yourself":
		if playerName != "" {
			return playerName
		}
		return "You"
	}
	if playerName != "" && strings.EqualFold(name, playerName) {
		return playerName
	}
	return name
}

func inferPlayerName(logPath string) string {
	base := filepath.Base(strings.TrimSpace(logPath))
	lower := strings.ToLower(base)
	if !strings.HasPrefix(lower, "eqlog_") {
		return ""
	}
	rest := base[len("eqlog_"):]
	for idx, char := range rest {
		if char == '_' || char == '.' {
			return strings.TrimSpace(rest[:idx])
		}
	}
	return strings.TrimSpace(rest)
}

func sessionDurationSeconds(start string, end string) int {
	startTime, startOK := parseEncounterTime(start)
	endTime, endOK := parseEncounterTime(end)
	if !startOK || !endOK || endTime.Before(startTime) {
		return 0
	}
	seconds := int(endTime.Sub(startTime).Seconds())
	if seconds < 0 {
		return 0
	}
	return seconds
}

func parseEncounterTime(value string) (time.Time, bool) {
	parsed, err := time.Parse("Mon Jan 02 15:04:05 2006", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}

func splitIncomingActorsByTarget(actors []EncounterActorTotal, duration int) []EncounterIncomingTarget {
	return splitIncomingActorsByTargetFiltered(actors, duration, false, false, "")
}

func splitIncomingActorsByTargetFiltered(actors []EncounterActorTotal, duration int, skipUnknownTarget bool, normalizeHealingTargets bool, playerName string) []EncounterIncomingTarget {
	if duration < 1 {
		duration = 1
	}
	healingTargetNames := map[string]string{}
	if normalizeHealingTargets {
		healingTargetNames = preferredHealingTargetNames(actors, playerName)
	}
	type targetBucket struct {
		damage int
		actors map[string]*EncounterActorTotal
	}
	buckets := map[string]*targetBucket{}
	for _, actor := range actors {
		for _, source := range actor.Sources {
			sourceInstancesByTarget := map[string][]EncounterSourceInstance{}
			for _, instance := range source.Instances {
				target := strings.TrimSpace(instance.Target)
				if normalizeHealingTargets {
					target = normalizeHealingDisplayTarget(target, actor.Actor, playerName)
					instance.Target = target
					if preferred := healingTargetNames[healingTargetLookupKey(target)]; preferred != "" {
						target = preferred
						instance.Target = preferred
					}
				}
				if target == "" {
					if skipUnknownTarget {
						continue
					}
					target = "Unknown target"
				}
				sourceInstancesByTarget[target] = append(sourceInstancesByTarget[target], instance)
			}
			for target, instances := range sourceInstancesByTarget {
				sourceForTarget := splitSourceForTarget(source, instances, duration)
				if target == "Unknown target" && sourceForTarget.Damage <= 0 {
					continue
				}
				if sourceForTarget.Damage <= 0 && len(sourceForTarget.Instances) == 0 {
					continue
				}
				bucket := buckets[target]
				if bucket == nil {
					bucket = &targetBucket{actors: map[string]*EncounterActorTotal{}}
					buckets[target] = bucket
				}
				targetActor := bucket.actors[actor.Actor]
				if targetActor == nil {
					copyActor := EncounterActorTotal{
						Actor:          actor.Actor,
						Classification: actor.Classification,
						Confidence:     actor.Confidence,
					}
					targetActor = &copyActor
					bucket.actors[actor.Actor] = targetActor
				}
				targetActor.Damage += sourceForTarget.Damage
				targetActor.Sources = append(targetActor.Sources, sourceForTarget)
				bucket.damage += sourceForTarget.Damage
			}
		}
	}

	targets := make([]EncounterIncomingTarget, 0, len(buckets))
	for target, bucket := range buckets {
		actorsForTarget := make([]EncounterActorTotal, 0, len(bucket.actors))
		for _, actor := range bucket.actors {
			actor.DPS = float64(actor.Damage) / float64(duration)
			sort.Slice(actor.Sources, func(i, j int) bool {
				if actor.Sources[i].Damage == actor.Sources[j].Damage {
					return actor.Sources[i].Name < actor.Sources[j].Name
				}
				return actor.Sources[i].Damage > actor.Sources[j].Damage
			})
			actorsForTarget = append(actorsForTarget, *actor)
		}
		sort.Slice(actorsForTarget, func(i, j int) bool {
			if actorsForTarget[i].Damage == actorsForTarget[j].Damage {
				return actorsForTarget[i].Actor < actorsForTarget[j].Actor
			}
			return actorsForTarget[i].Damage > actorsForTarget[j].Damage
		})
		targets = append(targets, EncounterIncomingTarget{
			Target: target,
			Damage: bucket.damage,
			DPS:    float64(bucket.damage) / float64(duration),
			Actors: actorsForTarget,
		})
	}
	sort.Slice(targets, func(i, j int) bool {
		if targets[i].Damage == targets[j].Damage {
			return targets[i].Target < targets[j].Target
		}
		return targets[i].Damage > targets[j].Damage
	})
	return targets
}

func preferredHealingTargetNames(actors []EncounterActorTotal, playerName string) map[string]string {
	names := map[string]string{}
	for _, actor := range actors {
		for _, source := range actor.Sources {
			for _, instance := range source.Instances {
				target := normalizeHealingDisplayTarget(instance.Target, actor.Actor, playerName)
				if target == "" {
					continue
				}
				lower := healingTargetLookupKey(target)
				if current := names[lower]; current == "" || isBetterDisplayName(target, current) {
					names[lower] = target
				}
			}
		}
	}
	return names
}

func healingTargetLookupKey(target string) string {
	return strings.ToLower(strings.TrimSpace(target))
}

func isBetterDisplayName(candidate string, current string) bool {
	if candidate == current {
		return false
	}
	if candidate == strings.ToLower(candidate) && current != strings.ToLower(current) {
		return false
	}
	if current == strings.ToLower(current) && candidate != strings.ToLower(candidate) {
		return true
	}
	return false
}

func normalizeHealingDisplayTarget(target string, actor string, playerName string) string {
	target = strings.TrimSpace(target)
	lower := strings.ToLower(target)
	if strings.HasSuffix(lower, " over time") {
		target = strings.TrimSpace(target[:len(target)-len(" over time")])
		lower = strings.ToLower(target)
	}
	switch lower {
	case "you":
		if playerName = strings.TrimSpace(playerName); playerName != "" {
			return playerName
		}
		return "You"
	case "yourself":
		if playerName = strings.TrimSpace(playerName); playerName != "" {
			return playerName
		}
		return "You"
	case "himself", "herself", "itself", "themself", "themselves", "myself":
		if actor = strings.TrimSpace(actor); actor != "" {
			return actor
		}
	}
	return target
}

func splitSourceForTarget(source EncounterDamageSource, instances []EncounterSourceInstance, duration int) EncounterDamageSource {
	if duration < 1 {
		duration = 1
	}
	split := EncounterDamageSource{
		Name:      source.Name,
		IsMelee:   source.IsMelee,
		Instances: append([]EncounterSourceInstance(nil), instances...),
	}
	var attempted int
	var landed int
	var criticals int
	var critEligible int
	for _, instance := range instances {
		if isAttemptedSourceInstance(instance) {
			attempted++
		}
		if instance.Amount > 0 {
			split.Damage += instance.Amount
			landed++
			critEligible++
			if strings.Contains(strings.ToLower(instance.Detail), "critical") {
				criticals++
			}
		}
	}
	split.DPS = float64(split.Damage) / float64(duration)
	split.Landed = landed
	split.Attempted = attempted
	split.HasAccuracy = attempted > 0
	if attempted > 0 {
		split.Accuracy = (float64(landed) / float64(attempted)) * 100
	}
	split.Criticals = criticals
	split.HasCritRate = critEligible > 0
	if critEligible > 0 {
		split.CritRate = (float64(criticals) / float64(critEligible)) * 100
	}
	return split
}

func isAttemptedSourceInstance(instance EncounterSourceInstance) bool {
	if instance.Amount > 0 {
		return true
	}
	detail := strings.ToLower(instance.Detail)
	return strings.HasPrefix(detail, "melee /") || strings.Contains(detail, " / resist") || strings.Contains(detail, " / miss") || strings.Contains(detail, " / dodge") || strings.Contains(detail, " / parry") || strings.Contains(detail, " / block")
}

func deadLetterPath(logPath string) string {
	ext := filepath.Ext(logPath)
	if ext == "" {
		return logPath + ".deadletter.txt"
	}
	return strings.TrimSuffix(logPath, ext) + ".deadletter" + ext
}

func defaultLogDirectory() string {
	publicDir := os.Getenv("PUBLIC")
	if publicDir == "" {
		publicDir = filepath.Join(`C:\`, "Users", "Public")
	}
	return filepath.Join(publicDir, "Daybreak Game Company", "Installed Games", "EverQuest Legends", "Logs")
}

func readEntitySeedFiles() ([]eventdb.SeedClassification, error) {
	dir, err := entitySeedDirectory()
	if err != nil {
		return nil, err
	}

	files := map[string]string{
		"npcs.txt":          "npc",
		"npc_names.txt":     "npc",
		"petnames.txt":      "npc_pet",
		"pet_names.txt":     "npc_pet",
		"npc_pets.txt":      "npc_pet",
		"npc_pet_names.txt": "npc_pet",
	}
	seeds := make([]eventdb.SeedClassification, 0, 1024)
	for fileName, classification := range files {
		path := filepath.Join(dir, fileName)
		file, err := os.Open(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}

		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			name := strings.TrimSpace(scanner.Text())
			if name == "" || strings.HasPrefix(name, "#") {
				continue
			}
			seeds = append(seeds, eventdb.SeedClassification{
				Name:           name,
				Classification: classification,
				Confidence:     0.75,
				Source:         "seed_file",
			})
		}
		closeErr := file.Close()
		if err := scanner.Err(); err != nil {
			return nil, err
		}
		if closeErr != nil {
			return nil, closeErr
		}
	}
	if len(seeds) == 0 {
		return nil, fmt.Errorf("no entity seed names found in %s", dir)
	}
	return seeds, nil
}

func entitySeedDirectory() (string, error) {
	candidates := []string{}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "data", "entities"))
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "data", "entities"))
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return candidate, nil
		}
	}
	return "", errors.New("data/entities directory was not found")
}

func parentDirectory(path string) string {
	parent := filepath.Dir(path)
	if parent == path || parent == "." {
		return ""
	}
	return parent
}

func appendDeadLetter(path string, line string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(line + "\n")
	return err
}

func (a *App) maxRawLineID(logPath string) (int64, error) {
	if a.store == nil {
		return 0, nil
	}
	return a.store.MaxRawLineID(context.Background(), logPath)
}

func countCompleteLines(path string, limit int64) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	var count int
	var read int64
	buffer := make([]byte, 64*1024)
	for read < limit {
		want := int64(len(buffer))
		if remaining := limit - read; remaining < want {
			want = remaining
		}
		n, err := file.Read(buffer[:want])
		if n > 0 {
			read += int64(n)
			for _, b := range buffer[:n] {
				if b == '\n' {
					count++
				}
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
	}
	return count, nil
}

func (a *App) saveParsedLine(logPath string, lineNumber int, line string, event *eqparser.CombatEvent) error {
	if a.store == nil {
		return nil
	}
	return a.store.SaveLine(context.Background(), logPath, lineNumber, line, event)
}

func addActorTarget(actors map[string]struct{}, targets map[string]struct{}, event *eqparser.CombatEvent) {
	if event == nil {
		return
	}
	if event.EventFamily == "chat" && event.EventType == "channel" {
		return
	}
	if name := eqparser.EntityActorName(event); name != "" {
		actors[name] = struct{}{}
	}
	if name := eqparser.EntityTargetName(event); name != "" {
		targets[name] = struct{}{}
	}
}

func sortedNames(names map[string]struct{}) []string {
	result := make([]string, 0, len(names))
	for name := range names {
		if name = eqparser.ClassifiableEntityName(name); name != "" {
			result = append(result, name)
		}
	}
	sort.Strings(result)
	return result
}

func filterClassifiableNames(names []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(names))
	for _, name := range names {
		name = eqparser.ClassifiableEntityName(name)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}
