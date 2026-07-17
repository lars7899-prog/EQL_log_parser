package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	eventdb "EQParser/internal/db"
	eqparser "EQParser/internal/parser"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context

	liveLifecycleMu    sync.Mutex
	liveMu             sync.Mutex
	liveCancel         context.CancelFunc
	liveDone           chan struct{}
	liveStatus         LiveTailStatus
	liveActors         map[string]struct{}
	liveTargets        map[string]struct{}
	liveStartID        int64
	liveLineBase       int
	liveSessionStarted bool

	store      *eventdb.Store
	launchMode LaunchMode

	overlayMu          sync.Mutex
	overlayCmd         *exec.Cmd
	overlayControlFile string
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

type CharacterLogOption struct {
	Name         string `json:"name"`
	LastLogPath  string `json:"lastLogPath"`
	ModifiedAt   string `json:"modifiedAt"`
	modifiedUnix int64
}

type SetupSettings struct {
	GameDirectory    string                   `json:"gameDirectory"`
	CharacterName    string                   `json:"characterName"`
	SidebarCollapsed bool                     `json:"sidebarCollapsed"`
	CharacterData    map[string]CharacterData `json:"characterData,omitempty"`
}

type LaunchMode struct {
	Overlay        bool   `json:"overlay"`
	LogPath        string `json:"logPath"`
	AfterRawLineID int64  `json:"afterRawLineId"`
	ControlFile    string `json:"controlFile"`
	LiveSession    bool   `json:"liveSession"`
}

type CharacterData struct {
	ClassProgress map[string]ClassProgress `json:"classProgress,omitempty"`
	RaceUnlocks   map[string]bool          `json:"raceUnlocks,omitempty"`
	DeityUnlocks  map[string]bool          `json:"deityUnlocks,omitempty"`
	SpellState    map[string]SpellState    `json:"spellState,omitempty"`
}

type ClassProgress struct {
	Primary bool `json:"primary"`
	Level   int  `json:"level"`
}

type SpellState struct {
	Owned      bool `json:"owned"`
	BonusLevel int  `json:"bonusLevel"`
}

type CharacterSpellbook struct {
	Path   string   `json:"path"`
	Spells []string `json:"spells"`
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

type DPSOverlaySnapshot struct {
	FriendlyDPS       float64           `json:"friendlyDps"`
	ExperiencePerHour float64           `json:"experiencePerHour"`
	Actors            []DPSOverlayActor `json:"actors"`
}

type DPSOverlayActor struct {
	Actor   string             `json:"actor"`
	Damage  int                `json:"damage"`
	DPS     float64            `json:"dps"`
	Sources []DPSOverlaySource `json:"sources"`
}

type DPSOverlaySource struct {
	Name   string  `json:"name"`
	Damage int     `json:"damage"`
	DPS    float64 `json:"dps"`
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
	return NewAppWithLaunchMode(LaunchMode{})
}

func NewAppWithLaunchMode(mode LaunchMode) *App {
	app := &App{launchMode: mode}
	if mode.Overlay {
		app.liveStatus.LogPath = mode.LogPath
		app.liveStartID = mode.AfterRawLineID
		app.liveSessionStarted = true
	}
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	store, err := eventdb.OpenDefault()
	if err != nil {
		runtime.LogErrorf(ctx, "database open failed: %v", err)
		return
	}
	a.store = store
	if !a.launchMode.Overlay {
		go a.watchDPSOverlayCommands(ctx)
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.closeDPSOverlay()
	_, _ = a.StopLiveTail()
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) GetLaunchMode() LaunchMode {
	return a.launchMode
}

func (a *App) OpenDPSOverlay(logPath string) error {
	if a.launchMode.Overlay {
		return errors.New("the DPS overlay cannot open another overlay")
	}
	logPath = strings.TrimSpace(logPath)
	if logPath == "" {
		return errors.New("select an archive log or start live tail first")
	}

	a.liveMu.Lock()
	afterRawLineID := int64(0)
	liveSession := a.liveStatus.Running && logPath == a.liveStatus.LogPath
	if a.liveSessionStarted && logPath == a.liveStatus.LogPath {
		afterRawLineID = a.liveStartID
	}
	a.liveMu.Unlock()

	return a.launchDPSOverlay(logPath, afterRawLineID, liveSession)
}

func (a *App) launchDPSOverlay(logPath string, afterRawLineID int64, liveSession bool) error {
	a.closeDPSOverlay()
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find application executable: %w", err)
	}
	control, err := os.CreateTemp("", "eqparser-dps-overlay-*.reset")
	if err != nil {
		return fmt.Errorf("create DPS overlay control channel: %w", err)
	}
	controlFile := control.Name()
	_ = control.Close()
	_ = os.Remove(controlFile)
	arguments := []string{
		"--dps-overlay",
		"--log-path", logPath,
		"--after-raw-line-id", strconv.FormatInt(afterRawLineID, 10),
		"--overlay-control-file", controlFile,
	}
	if liveSession {
		arguments = append(arguments, "--live-session")
	}
	command := exec.Command(executable, arguments...)
	if err := command.Start(); err != nil {
		_ = os.Remove(controlFile)
		return fmt.Errorf("start DPS overlay: %w", err)
	}

	a.overlayMu.Lock()
	a.overlayCmd = command
	a.overlayControlFile = controlFile
	a.overlayMu.Unlock()
	go func() {
		_ = command.Wait()
		a.overlayMu.Lock()
		if a.overlayCmd == command {
			a.overlayCmd = nil
			a.overlayControlFile = ""
		}
		a.overlayMu.Unlock()
		_ = os.Remove(controlFile)
	}()
	return nil
}

func (a *App) RequestDPSOverlaySessionReset() error {
	if !a.launchMode.Overlay || strings.TrimSpace(a.launchMode.ControlFile) == "" {
		return errors.New("DPS overlay control channel is not available")
	}
	if !a.launchMode.LiveSession {
		return errors.New("session reset is available only while live tail is running")
	}
	return os.WriteFile(a.launchMode.ControlFile, []byte(time.Now().Format(time.RFC3339Nano)), 0600)
}

func (a *App) watchDPSOverlayCommands(ctx context.Context) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.overlayMu.Lock()
			controlFile := a.overlayControlFile
			a.overlayMu.Unlock()
			if controlFile == "" {
				continue
			}
			if err := os.Remove(controlFile); err != nil {
				continue
			}
			if _, err := a.RestartLiveSession(); err != nil {
				runtime.LogErrorf(a.ctx, "DPS overlay session reset failed: %v", err)
			}
		}
	}
}

func (a *App) closeDPSOverlay() bool {
	a.overlayMu.Lock()
	command := a.overlayCmd
	controlFile := a.overlayControlFile
	a.overlayCmd = nil
	a.overlayControlFile = ""
	a.overlayMu.Unlock()
	if controlFile != "" {
		_ = os.Remove(controlFile)
	}
	if command == nil || command.Process == nil {
		return false
	}
	_ = command.Process.Kill()
	return true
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

func (a *App) SelectGameDirectory(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		path = defaultGameDirectory()
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Select EverQuest Legends Game Directory",
		DefaultDirectory: path,
	})
}

func (a *App) LoadSetupSettings() (SetupSettings, error) {
	settings := SetupSettings{GameDirectory: defaultGameDirectory()}
	path, err := setupSettingsPath()
	if err != nil {
		return settings, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return settings, nil
		}
		return settings, err
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return SetupSettings{GameDirectory: defaultGameDirectory()}, err
	}
	if strings.TrimSpace(settings.GameDirectory) == "" {
		settings.GameDirectory = defaultGameDirectory()
	}
	return settings, nil
}

func (a *App) SaveSetupSettings(settings SetupSettings) error {
	settings.GameDirectory = strings.TrimSpace(settings.GameDirectory)
	settings.CharacterName = strings.TrimSpace(settings.CharacterName)
	if settings.GameDirectory == "" {
		settings.GameDirectory = defaultGameDirectory()
	}
	path, err := setupSettingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (a *App) GetLogCharacterOptions(path string) ([]CharacterLogOption, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		path = defaultLogDirectory()
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		path = filepath.Dir(path)
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	optionsByName := map[string]CharacterLogOption{}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || info.IsDir() {
			continue
		}
		name := characterNameFromLogFile(info.Name())
		if name == "" {
			continue
		}
		option := CharacterLogOption{
			Name:         name,
			LastLogPath:  filepath.Join(path, info.Name()),
			ModifiedAt:   info.ModTime().Format("Jan 02 15:04"),
			modifiedUnix: info.ModTime().UnixNano(),
		}
		current, ok := optionsByName[strings.ToLower(name)]
		if !ok || option.modifiedUnix > current.modifiedUnix {
			optionsByName[strings.ToLower(name)] = option
		}
	}

	options := make([]CharacterLogOption, 0, len(optionsByName))
	for _, option := range optionsByName {
		options = append(options, option)
	}
	sort.Slice(options, func(i, j int) bool {
		if options[i].modifiedUnix != options[j].modifiedUnix {
			return options[i].modifiedUnix > options[j].modifiedUnix
		}
		return strings.ToLower(options[i].Name) < strings.ToLower(options[j].Name)
	})

	return options, nil
}

func (a *App) GetCharacterSpellbook(gameDirectory string, characterName string) (CharacterSpellbook, error) {
	gameDirectory = strings.TrimSpace(gameDirectory)
	characterName = strings.TrimSpace(characterName)
	if gameDirectory == "" {
		gameDirectory = defaultGameDirectory()
	}
	if characterName == "" {
		return CharacterSpellbook{}, nil
	}

	entries, err := os.ReadDir(gameDirectory)
	if err != nil {
		return CharacterSpellbook{}, err
	}

	characterPrefix := strings.ToLower(characterName)
	var selectedPath string
	var selectedModTime int64
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || info.IsDir() {
			continue
		}
		name := strings.ToLower(info.Name())
		if !strings.EqualFold(filepath.Ext(info.Name()), ".txt") {
			continue
		}
		if !strings.HasPrefix(name, characterPrefix) || !strings.Contains(name, "spellbook") {
			continue
		}
		if selectedPath == "" || info.ModTime().UnixNano() > selectedModTime {
			selectedPath = filepath.Join(gameDirectory, info.Name())
			selectedModTime = info.ModTime().UnixNano()
		}
	}
	if selectedPath == "" {
		return CharacterSpellbook{}, nil
	}

	spells, err := readSpellbookSpells(selectedPath)
	if err != nil {
		return CharacterSpellbook{}, err
	}
	return CharacterSpellbook{Path: selectedPath, Spells: spells}, nil
}

func (a *App) ResetCharacterDataFiles(gameDirectory string, characterName string) ([]string, error) {
	gameDirectory = strings.TrimSpace(gameDirectory)
	characterName = strings.TrimSpace(characterName)
	if gameDirectory == "" {
		gameDirectory = defaultGameDirectory()
	}
	if characterName == "" {
		return nil, nil
	}

	entries, err := os.ReadDir(gameDirectory)
	if err != nil {
		return nil, err
	}

	characterPrefix := strings.ToLower(characterName)
	var resetPaths []string
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || info.IsDir() {
			continue
		}
		name := strings.ToLower(info.Name())
		if !strings.EqualFold(filepath.Ext(info.Name()), ".txt") {
			continue
		}
		if !strings.HasPrefix(name, characterPrefix) || !strings.Contains(name, "spellbook") {
			continue
		}
		path := filepath.Join(gameDirectory, info.Name())
		if err := os.WriteFile(path, nil, 0644); err != nil {
			return resetPaths, err
		}
		resetPaths = append(resetPaths, path)
	}

	return resetPaths, nil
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

	a.liveLifecycleMu.Lock()
	defer a.liveLifecycleMu.Unlock()
	a.stopLiveTail()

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

	a.liveLifecycleMu.Lock()
	defer a.liveLifecycleMu.Unlock()
	a.stopLiveTail()
	overlayWasOpen := a.closeDPSOverlay()
	if a.store != nil {
		if err := a.store.ResetSessionData(context.Background()); err != nil {
			return LiveTailStatus{}, fmt.Errorf("reset previous session: %w", err)
		}
	}

	liveStartID, err := a.maxRawLineID(path)
	if err != nil {
		return LiveTailStatus{}, err
	}
	lineBase, err := countCompleteLines(path, info.Size())
	if err != nil {
		return LiveTailStatus{}, err
	}

	parentCtx := a.ctx
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(parentCtx)
	done := make(chan struct{})
	status := LiveTailStatus{
		Running:        true,
		LogPath:        path,
		DeadLetterPath: deadLetterPath(path),
	}

	a.liveMu.Lock()
	a.liveCancel = cancel
	a.liveDone = done
	a.liveStatus = status
	a.liveActors = map[string]struct{}{}
	a.liveTargets = map[string]struct{}{}
	a.liveStartID = liveStartID
	a.liveLineBase = lineBase
	a.liveSessionStarted = true
	a.liveMu.Unlock()
	a.emitLiveTailStatus()

	go a.tailLog(ctx, done, path, status.DeadLetterPath, info.Size())
	if overlayWasOpen {
		_ = a.launchDPSOverlay(path, liveStartID, true)
	}

	return status, nil
}

func (a *App) StopLiveTail() (LiveTailStatus, error) {
	a.liveLifecycleMu.Lock()
	defer a.liveLifecycleMu.Unlock()
	return a.stopLiveTail(), nil
}

func (a *App) RestartLiveSession() (LiveTailStatus, error) {
	a.liveMu.Lock()
	running := a.liveStatus.Running
	path := a.liveStatus.LogPath
	a.liveMu.Unlock()
	if !running || strings.TrimSpace(path) == "" {
		return LiveTailStatus{}, errors.New("live tail is not running")
	}
	return a.StartLiveTail(path)
}

func (a *App) stopLiveTail() LiveTailStatus {
	a.liveMu.Lock()
	cancel := a.liveCancel
	done := a.liveDone
	a.liveCancel = nil
	a.liveDone = nil
	if cancel != nil {
		cancel()
	}
	a.liveStatus.Running = false
	a.liveMu.Unlock()

	if done != nil {
		<-done
	}
	a.liveMu.Lock()
	status := cloneLiveTailStatus(a.liveStatus)
	a.liveMu.Unlock()
	if cancel != nil {
		a.emitLiveTailStatus()
	}

	return status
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

func (a *App) GetHistoricalNamedLoot() ([]LootNPCSummary, error) {
	if a.store == nil {
		return nil, errors.New("database is not available")
	}
	rows, err := a.store.HistoricalNamedLoot(context.Background())
	if err != nil {
		return nil, err
	}
	result := make([]LootNPCSummary, 0, len(rows))
	for _, npc := range rows {
		result = append(result, LootNPCSummary{
			NPC:            npc.NPC,
			Classification: npc.Classification,
			TotalDrops:     npc.TotalDrops,
			ItemTypes:      npc.ItemTypes,
			Items:          convertLootCounts(npc.Items),
		})
	}
	return result, nil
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

func (a *App) GetDPSOverlaySnapshot(logPath string) (DPSOverlaySnapshot, error) {
	encounters, err := a.GetCombatEncounters(logPath)
	if err != nil {
		return DPSOverlaySnapshot{}, err
	}

	logPath = strings.TrimSpace(logPath)
	a.liveMu.Lock()
	liveLogPath := a.liveStatus.LogPath
	liveStartID := a.liveStartID
	liveSessionStarted := a.liveSessionStarted
	a.liveMu.Unlock()
	var progress eventdb.SessionProgressionSummary
	if logPath != "" && logPath == liveLogPath && liveSessionStarted {
		progress, err = a.store.SessionProgressionSummarySinceRawID(context.Background(), logPath, liveStartID)
	} else if logPath != "" && logPath != liveLogPath {
		progress, err = a.store.SessionProgressionSummary(context.Background(), logPath)
	}
	if err != nil {
		return DPSOverlaySnapshot{}, err
	}

	var fightSeconds int
	var friendlyDamage int
	var outgoingActors []EncounterActorTotal
	for _, encounter := range encounters {
		duration := encounter.DurationSeconds
		if duration < 1 {
			duration = 1
		}
		fightSeconds += duration
		friendlyDamage += encounter.OutgoingDamage
		outgoingActors = append(outgoingActors, encounter.OutgoingActors...)
	}
	rateDuration := fightSeconds
	if rateDuration < 1 {
		rateDuration = 1
	}
	aggregated := aggregateActorTotals(outgoingActors, rateDuration, inferPlayerName(logPath))
	snapshot := DPSOverlaySnapshot{
		FriendlyDPS: float64(friendlyDamage) / float64(rateDuration),
		Actors:      make([]DPSOverlayActor, 0, len(aggregated)),
	}
	durationSeconds := sessionDurationSeconds(progress.StartTime, progress.EndTime)
	if durationSeconds > 0 {
		snapshot.ExperiencePerHour = progress.ExperiencePercent / (float64(durationSeconds) / 3600)
	}
	for _, actor := range aggregated {
		sources := make([]DPSOverlaySource, 0, len(actor.Sources))
		for _, source := range actor.Sources {
			sources = append(sources, DPSOverlaySource{Name: source.Name, Damage: source.Damage, DPS: source.DPS})
		}
		snapshot.Actors = append(snapshot.Actors, DPSOverlayActor{
			Actor:   actor.Actor,
			Damage:  actor.Damage,
			DPS:     actor.DPS,
			Sources: sources,
		})
	}
	return snapshot, nil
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

func (a *App) WriteParserHelpEncounter(gameDirectory string, encounter EncounterSummary) (string, error) {
	targetPath, err := parserHelpPath(gameDirectory)
	if err != nil {
		return "", err
	}
	contents := renderParserHelpHTML(encounter)
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(targetPath, []byte(contents), 0644); err != nil {
		return "", err
	}
	return targetPath, nil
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
	overlayWasOpen := a.closeDPSOverlay()
	if _, err := a.StopLiveTail(); err != nil {
		return LogSummary{}, err
	}
	a.liveMu.Lock()
	selectedLiveLog := a.liveStatus.LogPath
	selectedDeadLetter := a.liveStatus.DeadLetterPath
	a.liveStatus = LiveTailStatus{
		LogPath:        selectedLiveLog,
		DeadLetterPath: selectedDeadLetter,
	}
	a.liveActors = map[string]struct{}{}
	a.liveTargets = map[string]struct{}{}
	a.liveStartID = 0
	a.liveLineBase = 0
	a.liveSessionStarted = false
	a.liveMu.Unlock()
	a.emitLiveTailStatus()
	if a.store != nil {
		if err := a.store.ResetSessionData(context.Background()); err != nil {
			a.emitArchiveLoadStatus(ArchiveLoadStatus{Path: path, Error: err.Error(), Done: true})
			return LogSummary{}, fmt.Errorf("reset previous session: %w", err)
		}
	}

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
	if overlayWasOpen {
		_ = a.launchDPSOverlay(path, 0, false)
	}

	return summary, nil
}

func (a *App) tailLog(ctx context.Context, done chan<- struct{}, logPath string, deadPath string, offset int64) {
	defer close(done)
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

	a.processLiveLines(deadPath, parts[:len(parts)-1])

	return remainder
}

func (a *App) processLiveLine(deadPath string, line string) {
	a.processLiveLines(deadPath, []string{line})
}

func (a *App) processLiveLines(deadPath string, lines []string) {
	type parsedLiveLine struct {
		line  string
		event *eqparser.CombatEvent
	}
	parsed := make([]parsedLiveLine, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		event := eqparser.ParseCombatLine(line)
		if event == nil {
			event = eqparser.ParseCombatLine(eqparser.StripTimestamp(line))
		}
		parsed = append(parsed, parsedLiveLine{line: line, event: event})
	}
	if len(parsed) == 0 {
		return
	}

	pendingLines := make([]eventdb.ParsedLine, 0, len(parsed))
	unknownLines := make([]string, 0)
	a.liveMu.Lock()
	logPath := a.liveStatus.LogPath
	for _, item := range parsed {
		a.liveStatus.TotalLines++
		lineNumber := a.liveLineBase + a.liveStatus.TotalLines
		pendingLines = append(pendingLines, eventdb.ParsedLine{LogFile: logPath, LineNumber: lineNumber, RawLine: item.line, Event: item.event})
		if item.event == nil {
			a.liveStatus.UnknownLines++
			a.liveStatus.RecentUnknowns = append(a.liveStatus.RecentUnknowns, item.line)
			unknownLines = append(unknownLines, item.line)
			if len(a.liveStatus.RecentUnknowns) > 200 {
				a.liveStatus.RecentUnknowns = a.liveStatus.RecentUnknowns[len(a.liveStatus.RecentUnknowns)-200:]
			}
			continue
		}
		a.liveStatus.ParsedLines++
		if a.liveActors == nil {
			a.liveActors = map[string]struct{}{}
		}
		if a.liveTargets == nil {
			a.liveTargets = map[string]struct{}{}
		}
		addActorTarget(a.liveActors, a.liveTargets, item.event)
		a.liveStatus.ActorsFound = len(a.liveActors)
		a.liveStatus.TargetsFound = len(a.liveTargets)
		a.liveStatus.ActorNames = sortedNames(a.liveActors)
		a.liveStatus.TargetNames = sortedNames(a.liveTargets)
	}
	a.liveStatus.LastError = ""
	a.liveMu.Unlock()

	if a.store != nil {
		if err := a.store.SaveLines(context.Background(), pendingLines); err != nil {
			a.setLiveTailError(err)
			return
		}
	}

	if err := appendDeadLetters(deadPath, unknownLines); err != nil {
		a.setLiveTailError(err)
		return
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
			NPC:            npc.NPC,
			Classification: npc.Classification,
			TotalDrops:     npc.TotalDrops,
			ItemTypes:      npc.ItemTypes,
			Items:          convertLootCounts(npc.Items),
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
		counts = append(counts, LootCount{Name: row.Name, Count: row.Count, Classification: row.Classification})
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

func parserHelpPath(gameDirectory string) (string, error) {
	gameDirectory = strings.TrimSpace(gameDirectory)
	if gameDirectory == "" {
		gameDirectory = defaultGameDirectory()
	}
	gameRoot, err := filepath.Abs(filepath.Clean(gameDirectory))
	if err != nil {
		return "", err
	}
	helpDir := filepath.Join(gameRoot, "Help")
	targetPath := filepath.Join(helpDir, "help.html")
	rel, err := filepath.Rel(helpDir, targetPath)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("refusing to write outside help directory: %s", targetPath)
	}
	return targetPath, nil
}

func renderParserHelpHTML(encounter EncounterSummary) string {
	duration := encounter.DurationSeconds
	if duration < 1 {
		duration = 1
	}
	actors := append([]EncounterActorTotal(nil), encounter.OutgoingActors...)
	sort.SliceStable(actors, func(i, j int) bool {
		if actors[i].Damage != actors[j].Damage {
			return actors[i].Damage > actors[j].Damage
		}
		return strings.ToLower(actors[i].Actor) < strings.ToLower(actors[j].Actor)
	})
	if len(actors) > 10 {
		actors = actors[:10]
	}

	var maxDamage int
	for _, actor := range actors {
		if actor.Damage > maxDamage {
			maxDamage = actor.Damage
		}
	}

	var builder strings.Builder
	builder.WriteString(`<body link="#B4B400" mlink="#ffffcc">` + "\n")
	builder.WriteString(`<c "#66CCFF"><b>Parser</b></c>`)
	builder.WriteString("\n&nbsp;&nbsp;\n")
	builder.WriteString(`<a href="file:///help/parser_dps.html">DPS</a>`)
	builder.WriteString("\n&nbsp;|&nbsp;\n")
	builder.WriteString(`<a href="file:///help/parser_heals.html">Heals</a>`)
	builder.WriteString("\n&nbsp;|&nbsp;\n")
	builder.WriteString(`<a href="file:///help/parser_tanks.html">Tanks</a>`)
	builder.WriteString("\n<br>\n")
	builder.WriteString(`<c "#555555">----------------------------------------</c><br>` + "\n")
	builder.WriteString(`<c "#FFD700">Encounter:</c> ` + escapeHelpHTML(firstNonEmpty(encounter.PrimaryTarget, "Unknown target")) + "<br>\n")
	builder.WriteString(`<c "#AAAAAA">Duration:</c> ` + formatHelpDuration(duration) + "<br>\n<br>\n")
	if len(actors) == 0 {
		builder.WriteString(`<c "#AAAAAA">No outgoing damage recorded.</c><br>` + "\n")
	} else {
		for index, actor := range actors {
			builder.WriteString(renderParserHelpActorLine(index+1, actor, maxDamage))
		}
	}
	builder.WriteString("</body>\n")
	return builder.String()
}

func renderParserHelpActorLine(rank int, actor EncounterActorTotal, maxDamage int) string {
	rankColor := "#66CCFF"
	if rank == 1 {
		rankColor = "#FF6666"
	} else if rank == 3 {
		rankColor = "#88DD88"
	}
	barLength := 1
	if maxDamage > 0 {
		barLength = int(float64(actor.Damage)/float64(maxDamage)*20 + 0.5)
		if barLength < 1 {
			barLength = 1
		}
	}
	if barLength > 20 {
		barLength = 20
	}
	return fmt.Sprintf(
		`<c "%s">%02d</c> %s&nbsp;&nbsp;&nbsp;&nbsp; %s &nbsp; %s<br>`+"\n",
		rankColor,
		rank,
		escapeHelpHTML(actor.Actor),
		formatCompactNumber(actor.Damage),
		strings.Repeat("#", barLength),
	)
}

func formatHelpDuration(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func formatCompactNumber(value int) string {
	abs := value
	if abs < 0 {
		abs = -abs
	}
	if abs >= 1000000 {
		return fmt.Sprintf("%.1fm", float64(value)/1000000)
	}
	if abs >= 1000 {
		return fmt.Sprintf("%.1fk", float64(value)/1000)
	}
	return fmt.Sprintf("%d", value)
}

func escapeHelpHTML(value string) string {
	return html.EscapeString(strings.TrimSpace(value))
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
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
	return filepath.Join(defaultGameDirectory(), "Logs")
}

func defaultGameDirectory() string {
	publicDir := os.Getenv("PUBLIC")
	if publicDir == "" {
		publicDir = filepath.Join(`C:\`, "Users", "Public")
	}
	return filepath.Join(publicDir, "Daybreak Game Company", "Installed Games", "EverQuest Legends")
}

func setupSettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "EQParser", "settings.json"), nil
}

func characterNameFromLogFile(name string) string {
	if !strings.EqualFold(filepath.Ext(name), ".txt") {
		return ""
	}
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if !strings.HasPrefix(strings.ToLower(base), "eqlog_") {
		return ""
	}
	rest := base[len("eqlog_"):]
	serverSep := strings.Index(rest, "_")
	if serverSep <= 0 {
		return ""
	}
	return strings.TrimSpace(rest[:serverSep])
}

func readSpellbookSpells(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	spells := []string{}
	seen := map[string]struct{}{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimSpace(strings.TrimPrefix(line, fields[0]))
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		spells = append(spells, name)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return spells, nil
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
	return appendDeadLetters(path, []string{line})
}

func appendDeadLetters(path string, lines []string) error {
	if len(lines) == 0 {
		return nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, line := range lines {
		if _, err := writer.WriteString(line + "\n"); err != nil {
			return err
		}
	}
	return writer.Flush()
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
