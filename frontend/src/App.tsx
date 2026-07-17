import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import './App.css';
import {
    AnalyzeLog,
    ArchiveActiveLogFiles,
    BrowseLogDirectory,
    GetCharacterSpellbook,
    GetLogCharacterOptions,
    GetChatSummary,
    GetCombatEncounters,
    GetDPSOverlaySnapshot,
    GetHistoricalNamedLoot,
    GetLaunchMode,
    GetLiveTailStatus,
    GetLootSummary,
    GetSessionSummary,
    ImportEntitySeeds,
    LoadSetupSettings,
    OpenDPSOverlay,
    ReadDeadLetterTail,
    RequestDPSOverlaySessionReset,
    ResetCharacterDataFiles,
    RestartLiveSession,
    SaveSetupSettings,
    SelectGameDirectory,
    SetEntityClassification,
    SetLiveLogFile,
    StartLiveTail,
    StopLiveTail,
    WriteParserHelpEncounter,
} from '../wailsjs/go/main/App';
import { EventsOn, Quit, WindowMinimise, WindowSetAlwaysOnTop } from '../wailsjs/runtime/runtime';
import { main } from '../wailsjs/go/models';
import eqlLogo from './assets/images/eql-log-parser-logo.png';

type Tab = 'summary' | 'combat' | 'loot' | 'chats' | 'navigation' | 'class-planning' | 'setup' | 'diagnostics';
type SortKey = 'name' | 'classification' | 'confidence' | 'source';
type SortState = { key: SortKey; direction: 'asc' | 'desc' };
type LootSortKey = 'name' | 'drops' | 'related';
type LootSortState = { key: LootSortKey; direction: 'asc' | 'desc' };
type LootDetailSortKey = 'name' | 'count';
type LootDetailSortState = { key: LootDetailSortKey; direction: 'asc' | 'desc' };
type PlannerClass = 'Bard' | 'Beastlord' | 'Berserker' | 'Cleric' | 'Druid' | 'Enchanger' | 'Magician' | 'Monk' | 'Necromancer' | 'Paladin' | 'Ranger' | 'Rogue' | 'Shadow Knight' | 'Shaman' | 'Warrior' | 'Wizard';
type PlannerRace = 'Barbarian' | 'Dark Elf' | 'Dwarf' | 'Erudite' | 'Gnome' | 'Half Elf' | 'Halfling' | 'High Elf' | 'Human' | 'Iksar' | 'Ogre' | 'Troll' | 'Wood Elf' | 'Froglock';
type PlannerDeity = 'Cazic Thule';
type PlannerRowKind = 'Ability' | 'Skill' | 'Spell';
type PlannerSortKey = 'name' | 'level' | 'category' | 'subcategory';
type PlannerSortState = { key: PlannerSortKey; direction: 'asc' | 'desc' };
type PlannerRow = {
    id: string;
    kind: PlannerRowKind;
    name: string;
    level: number;
    category: string;
    subcategory: string;
    sourceClass: PlannerClass;
    icon?: string;
};
type PlannerMergedRow = PlannerRow & {
    sourceClasses: PlannerClass[];
    classLevels: Partial<Record<PlannerClass, number>>;
};
type PlannerSpellRow = PlannerMergedRow;
type PlannerSkillRow = PlannerMergedRow;
type PlannerClassProgress = { primary: boolean; level: number };
type PlannerSpellState = { owned: boolean; bonusLevel: number };
type PlannerCharacterData = {
    classProgress: Record<PlannerClass, PlannerClassProgress>;
    raceUnlocks: Record<PlannerRace, boolean>;
    deityUnlocks: Record<PlannerDeity, boolean>;
    spellState: Record<string, PlannerSpellState>;
};
type PlannerPowerScores = {
    selected: number;
    total: number;
};
type ZoneNode = {
    id: string;
    name: string;
    x: number;
    y: number;
    width?: number;
    height?: number;
    druidPortal?: boolean;
    wizardPortal?: boolean;
    translocator?: boolean;
    connections: string[];
};

const ZONES: ZoneNode[] = [
    { id: 'halas', name: 'Halas', x: 27.0, y: 12.0, connections: ['everfrost'] },
    { id: 'everfrost', name: 'Everfrost Peaks', x: 27.0, y: 20.0, width: 5.4, height: 5.0, druidPortal: true, connections: ['halas', 'blackburrow', 'permafrost'] },
    { id: 'permafrost', name: 'Permafrost', x: 33.0, y: 14.5, width: 4.3, height: 3.4, connections: ['everfrost'] },
    { id: 'blackburrow', name: 'Blackburrow', x: 27.0, y: 30.0, width: 4.4, height: 3.3, connections: ['everfrost', 'qeynos_hills'] },
    { id: 'qeynos_hills', name: 'Qeynos Hills', x: 22.0, y: 37.0, width: 4.0, height: 5.0, connections: ['blackburrow', 'qeynos', 'surefall_glade', 'west_karana'] },
    { id: 'surefall_glade', name: 'Surefall Glade', x: 17.0, y: 34.0, width: 4.4, height: 3.3, connections: ['qeynos_hills'] },
    { id: 'qeynos', name: 'Qeynos', x: 20.0, y: 45.0, translocator: true, connections: ['qeynos_hills', 'qeynos_aqueducts', 'erud_crossing'] },
    { id: 'qeynos_aqueducts', name: 'Qeynos Aqueducts', x: 27.0, y: 46.0, width: 5.0, height: 3.5, connections: ['qeynos'] },
    { id: 'erud_crossing', name: "Erud's Crossing", x: 8.0, y: 47.0, width: 4.4, height: 3.5, connections: ['qeynos', 'erudin', 'tox_forest'] },
    { id: 'erudin', name: 'Erudin', x: 4.6, y: 41.0, connections: ['erud_crossing', 'tox_forest'] },
    { id: 'tox_forest', name: 'Toxxulia Forest', x: 6.4, y: 54.0, width: 4.8, height: 3.5, druidPortal: true, wizardPortal: true, connections: ['erud_crossing', 'erudin', 'paineel'] },
    { id: 'paineel', name: 'Paineel', x: 6.4, y: 63.0, connections: ['tox_forest', 'warrens', 'the_hole'] },
    { id: 'warrens', name: 'The Warrens', x: 11.0, y: 63.0, width: 4.5, height: 3.4, connections: ['paineel', 'stonebrunt'] },
    { id: 'stonebrunt', name: 'Stonebrunt Mtns.', x: 11.0, y: 70.0, width: 4.7, height: 3.4, connections: ['warrens'] },
    { id: 'the_hole', name: 'The Hole', x: 6.4, y: 72.0, width: 4.4, height: 3.4, connections: ['paineel'] },
    { id: 'west_karana', name: 'West Karana', x: 31.0, y: 41.0, width: 6.2, height: 4.0, wizardPortal: true, connections: ['qeynos_hills', 'north_karana'] },
    { id: 'north_karana', name: 'North Karana', x: 37.0, y: 41.0, width: 5.0, height: 4.2, druidPortal: true, wizardPortal: true, connections: ['west_karana', 'east_karana', 'south_karana'] },
    { id: 'south_karana', name: 'South Karana', x: 37.0, y: 58.0, width: 4.8, height: 8.5, connections: ['north_karana', 'splitpaw', 'lake_rathe'] },
    { id: 'splitpaw', name: 'Splitpaw', x: 30.5, y: 57.0, connections: ['south_karana'] },
    { id: 'east_karana', name: 'East Karana', x: 43.0, y: 41.0, druidPortal: true, connections: ['north_karana', 'highpass_hold', 'gorge_king_xorbb'] },
    { id: 'highpass_hold', name: 'Highpass Hold', x: 51.0, y: 43.0, width: 4.2, height: 3.4, connections: ['east_karana', 'highkeep', 'kithicor_forest'] },
    { id: 'highkeep', name: 'Highkeep', x: 51.0, y: 34.0, connections: ['highpass_hold', 'misty_thicket'] },
    { id: 'kithicor_forest', name: 'Kithicor Forest', x: 56.0, y: 43.0, width: 4.2, height: 3.4, connections: ['highpass_hold', 'rivervale', 'commons_west'] },
    { id: 'rivervale', name: 'Rivervale', x: 56.0, y: 34.0, connections: ['kithicor_forest', 'misty_thicket'] },
    { id: 'misty_thicket', name: 'Misty Thicket', x: 51.0, y: 26.0, width: 4.2, height: 3.3, druidPortal: true, connections: ['rivervale', 'runnyeye', 'highkeep'] },
    { id: 'runnyeye', name: 'Runnyeye', x: 46.0, y: 26.0, connections: ['misty_thicket', 'gorge_king_xorbb'] },
    { id: 'gorge_king_xorbb', name: 'Gorge of King Xorbb', x: 41.0, y: 31.0, width: 4.6, height: 3.8, connections: ['runnyeye', 'east_karana'] },
    { id: 'commons_west', name: 'West Commonlands', x: 61.0, y: 43.0, width: 4.5, height: 3.5, druidPortal: true, wizardPortal: true, connections: ['kithicor_forest', 'commons_east', 'befallen'] },
    { id: 'befallen', name: 'Befallen', x: 61.0, y: 51.0, connections: ['commons_west'] },
    { id: 'commons_east', name: 'East Commonlands', x: 65.2, y: 43.0, width: 4.3, height: 3.5, connections: ['commons_west', 'west_freeport', 'northern_ro', 'nektulos'] },
    { id: 'north_freeport', name: 'North Freeport', x: 69.0, y: 34.0, width: 4.1, height: 3.3, connections: ['west_freeport', 'east_freeport'] },
    { id: 'west_freeport', name: 'West Freeport', x: 69.0, y: 43.0, width: 4.1, height: 3.3, connections: ['commons_east', 'east_freeport', 'north_freeport'] },
    { id: 'east_freeport', name: 'East Freeport', x: 72.8, y: 43.0, width: 4.1, height: 3.3, translocator: true, connections: ['west_freeport', 'north_freeport', 'northern_ro', 'ocean_of_tears', 'plane_of_sky'] },
    { id: 'northern_ro', name: 'Northern Ro', x: 72.8, y: 51.0, width: 4.1, height: 3.3, wizardPortal: true, connections: ['commons_east', 'east_freeport', 'oasis_marr', 'new_sebilis_expedition'] },
    { id: 'oasis_marr', name: 'Oasis of Marr', x: 72.8, y: 59.0, width: 4.1, height: 3.3, connections: ['northern_ro', 'southern_ro', 'plane_of_hate'] },
    { id: 'southern_ro', name: 'Southern Ro', x: 72.8, y: 69.0, width: 4.1, height: 3.8, druidPortal: true, wizardPortal: true, connections: ['oasis_marr', 'innothule_swamp', 'feerrott'] },
    { id: 'upper_guk', name: 'Upper Guk', x: 79.5, y: 75.0, width: 4.0, height: 3.4, connections: ['lower_guk', 'innothule_swamp'] },
    { id: 'lower_guk', name: 'Lower Guk', x: 79.5, y: 81.0, width: 4.0, height: 3.4, connections: ['upper_guk'] },
    { id: 'innothule_swamp', name: 'Innothule Swamp', x: 72.8, y: 78.0, width: 4.4, height: 3.6, connections: ['southern_ro', 'upper_guk', 'grobb', 'feerrott'] },
    { id: 'grobb', name: 'Grobb', x: 72.8, y: 88.0, connections: ['innothule_swamp'] },
    { id: 'feerrott', name: 'Feerrott', x: 60.0, y: 78.0, width: 8.0, height: 4.5, druidPortal: true, connections: ['southern_ro', 'innothule_swamp', 'oggok', 'cazic_thule', 'plane_of_fear', 'rathe_mountains'] },
    { id: 'oggok', name: 'Oggok', x: 55.0, y: 69.0, connections: ['feerrott'] },
    { id: 'cazic_thule', name: 'Cazic Thule', x: 63.0, y: 88.0, width: 4.3, height: 3.4, wizardPortal: true, connections: ['feerrott'] },
    { id: 'plane_of_fear', name: 'Plane of Fear', x: 57.0, y: 87.0, width: 4.5, height: 3.4, connections: ['feerrott'] },
    { id: 'rathe_mountains', name: 'Rathe Mountains', x: 46.0, y: 78.0, width: 4.1, height: 4.5, connections: ['feerrott', 'lake_rathe'] },
    { id: 'lake_rathe', name: 'Lake Rathetear', x: 39.0, y: 78.0, width: 4.6, height: 4.5, connections: ['south_karana', 'rathe_mountains', 'arena'] },
    { id: 'arena', name: 'Arena', x: 32.0, y: 78.0, connections: ['lake_rathe'] },
    { id: 'lavastorm', name: 'Lavastorm Mountains', x: 67.0, y: 16.0, width: 4.6, height: 3.8, druidPortal: true, connections: ['najena', 'solusek_eye', 'nagafens_lair', 'temple_sol_ro', 'nektulos'] },
    { id: 'solusek_eye', name: "Solusek's Eye", x: 62.0, y: 12.0, width: 4.2, height: 3.4, connections: ['lavastorm', 'nagafens_lair'] },
    { id: 'nagafens_lair', name: "Nagafen's Lair", x: 62.0, y: 7.0, width: 4.4, height: 3.5, connections: ['solusek_eye', 'lavastorm'] },
    { id: 'temple_sol_ro', name: 'Temple of Solusek Ro', x: 72.0, y: 8.0, width: 4.7, height: 3.6, connections: ['lavastorm'] },
    { id: 'najena', name: 'Najena', x: 72.0, y: 20.0, connections: ['lavastorm'] },
    { id: 'nektulos', name: 'Nektulos Forest', x: 67.0, y: 28.0, width: 4.6, height: 3.5, wizardPortal: true, connections: ['lavastorm', 'neriak', 'commons_east'] },
    { id: 'neriak', name: 'Neriak', x: 73.5, y: 25.0, connections: ['nektulos'] },
    { id: 'plane_of_sky', name: 'Plane of Sky', x: 77.8, y: 36.0, width: 4.4, height: 3.5, wizardPortal: true, connections: ['east_freeport'] },
    { id: 'plane_of_hate', name: 'Plane of Hate', x: 77.8, y: 59.0, width: 4.4, height: 3.4, connections: ['oasis_marr'] },
    { id: 'ocean_of_tears', name: 'Ocean of Tears', x: 82.0, y: 13.0, width: 10.8, height: 5.4, connections: ['east_freeport', 'butcherblock'] },
    { id: 'new_sebilis_expedition', name: 'New Sebilis Expedition', x: 77.8, y: 51.0, width: 5.4, height: 3.6, connections: ['northern_ro'] },
    { id: 'butcherblock', name: 'Butcherblock Mountains', x: 86.0, y: 36.8, width: 4.8, height: 3.8, druidPortal: true, connections: ['ocean_of_tears', 'kaladim', 'gfaydark', 'dagnors_cauldrun'] },
    { id: 'kaladim', name: 'Kaladim', x: 86.0, y: 28.0, connections: ['butcherblock'] },
    { id: 'dagnors_cauldrun', name: "Dagnor's Cauldron", x: 86.0, y: 47.0, width: 4.7, height: 3.5, connections: ['butcherblock', 'kedge_keep', 'unrest'] },
    { id: 'kedge_keep', name: 'Kedge Keep', x: 89.0, y: 52.0, connections: ['dagnors_cauldrun'] },
    { id: 'unrest', name: 'Unrest', x: 86.0, y: 56.0, connections: ['dagnors_cauldrun'] },
    { id: 'gfaydark', name: 'Greater Faydark', x: 91.7, y: 37.0, width: 4.8, height: 4.6, wizardPortal: true, connections: ['butcherblock', 'crushbone', 'lesser_faydark', 'felwithe'] },
    { id: 'crushbone', name: 'Crushbone', x: 91.7, y: 28.0, width: 4.0, height: 3.4, connections: ['gfaydark'] },
    { id: 'felwithe', name: 'Felwithe', x: 96.4, y: 37.0, connections: ['gfaydark'] },
    { id: 'lesser_faydark', name: 'Lesser Faydark', x: 91.7, y: 46.0, width: 4.5, height: 3.5, connections: ['gfaydark', 'steamfont', 'mistmoore'] },
    { id: 'steamfont', name: 'Steamfont Mountains', x: 96.4, y: 49.0, width: 4.7, height: 3.8, druidPortal: true, connections: ['lesser_faydark', 'akanon'] },
    { id: 'mistmoore', name: 'Castle Mistmoore', x: 91.7, y: 58.0, width: 4.5, height: 3.5, connections: ['lesser_faydark'] },
    { id: 'akanon', name: "Ak'Anon", x: 95.0, y: 67.0, connections: ['steamfont'] },
];

const ZONE_BY_ID = new Map(ZONES.map((zone) => [zone.id, zone]));
const DEFAULT_GAME_DIRECTORY = 'C:\\Users\\Public\\Daybreak Game Company\\Installed Games\\EverQuest Legends';
const PLANNER_RACES: PlannerRace[] = ['Barbarian', 'Dark Elf', 'Dwarf', 'Erudite', 'Gnome', 'Half Elf', 'Halfling', 'High Elf', 'Human', 'Iksar', 'Ogre', 'Troll', 'Wood Elf', 'Froglock'];
const PLANNER_CLASSES: PlannerClass[] = ['Bard', 'Beastlord', 'Berserker', 'Cleric', 'Druid', 'Enchanger', 'Magician', 'Monk', 'Necromancer', 'Paladin', 'Ranger', 'Rogue', 'Shadow Knight', 'Shaman', 'Warrior', 'Wizard'];
const PLANNER_DEITIES: PlannerDeity[] = ['Cazic Thule'];
const PLANNER_LEVELS = Array.from({ length: 50 }, (_, index) => index + 1);
const SPELL_BONUS_LEVELS = Array.from({ length: 11 }, (_, index) => index);
const PLANNER_ROWS: PlannerRow[] = [
    { id: 'warrior-skill-1h-blunt', kind: 'Skill', name: '1H Blunt', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: '1B' },
    { id: 'warrior-skill-1h-slashing', kind: 'Skill', name: '1H Slashing', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: '1S' },
    { id: 'warrior-skill-2h-blunt', kind: 'Skill', name: '2H Blunt', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: '2B' },
    { id: 'warrior-skill-2h-slashing', kind: 'Skill', name: '2H Slashing', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: '2S' },
    { id: 'warrior-skill-archery', kind: 'Skill', name: 'Archery', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'AR' },
    { id: 'warrior-skill-bash', kind: 'Skill', name: 'Bash', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'BA' },
    { id: 'warrior-skill-dodge', kind: 'Skill', name: 'Dodge', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'DO' },
    { id: 'warrior-skill-double-attack', kind: 'Skill', name: 'Double Attack', level: 15, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'DA' },
    { id: 'warrior-skill-tail-rake', kind: 'Skill', name: 'Tail Rake', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'TR' },
    { id: 'warrior-skill-dual-wield', kind: 'Skill', name: 'Dual Wield', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'DW' },
    { id: 'warrior-skill-hand-to-hand', kind: 'Skill', name: 'Hand to Hand', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'HH' },
    { id: 'warrior-skill-kick', kind: 'Skill', name: 'Kick', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'KI' },
    { id: 'warrior-skill-parry', kind: 'Skill', name: 'Parry', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'PA' },
    { id: 'warrior-skill-1h-piercing', kind: 'Skill', name: '1H Piercing', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: '1P' },
    { id: 'warrior-skill-riposte', kind: 'Skill', name: 'Riposte', level: 15, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'RI' },
    { id: 'warrior-skill-swimming', kind: 'Skill', name: 'Swimming', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'SW' },
    { id: 'warrior-skill-throwing', kind: 'Skill', name: 'Throwing', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'TH' },
    { id: 'warrior-skill-alchemy', kind: 'Skill', name: 'Alchemy', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'AL' },
    { id: 'warrior-skill-2h-piercing', kind: 'Skill', name: '2H Piercing', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: '2P' },
    { id: 'warrior-skill-cleave', kind: 'Skill', name: 'Cleave', level: 1, category: '', subcategory: '', sourceClass: 'Warrior', icon: 'CL' },
    { id: 'monk-skill-1h-blunt', kind: 'Skill', name: '1H Blunt', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: '1B' },
    { id: 'monk-skill-1h-slashing', kind: 'Skill', name: '1H Slashing', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: '1S' },
    { id: 'monk-skill-2h-blunt', kind: 'Skill', name: '2H Blunt', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: '2B' },
    { id: 'monk-skill-2h-slashing', kind: 'Skill', name: '2H Slashing', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: '2S' },
    { id: 'monk-skill-archery', kind: 'Skill', name: 'Archery', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'AR' },
    { id: 'monk-skill-block', kind: 'Skill', name: 'Block', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'BL' },
    { id: 'monk-skill-dodge', kind: 'Skill', name: 'Dodge', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'DO' },
    { id: 'monk-skill-double-attack', kind: 'Skill', name: 'Double Attack', level: 15, category: '', subcategory: '', sourceClass: 'Monk', icon: 'DA' },
    { id: 'monk-skill-tail-rake', kind: 'Skill', name: 'Tail Rake', level: 25, category: '', subcategory: '', sourceClass: 'Monk', icon: 'TR' },
    { id: 'monk-skill-dual-wield', kind: 'Skill', name: 'Dual Wield', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'DW' },
    { id: 'monk-skill-eagle-strike', kind: 'Skill', name: 'Eagle Strike', level: 20, category: '', subcategory: '', sourceClass: 'Monk', icon: 'ES' },
    { id: 'monk-skill-flying-kick', kind: 'Skill', name: 'Flying Kick', level: 30, category: '', subcategory: '', sourceClass: 'Monk', icon: 'FK' },
    { id: 'monk-skill-hand-to-hand', kind: 'Skill', name: 'Hand to Hand', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'HH' },
    { id: 'monk-skill-kick', kind: 'Skill', name: 'Kick', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'KI' },
    { id: 'monk-skill-parry', kind: 'Skill', name: 'Parry', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'PA' },
    { id: 'monk-skill-1h-piercing', kind: 'Skill', name: '1H Piercing', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: '1P' },
    { id: 'monk-skill-riposte', kind: 'Skill', name: 'Riposte', level: 15, category: '', subcategory: '', sourceClass: 'Monk', icon: 'RI' },
    { id: 'monk-skill-round-kick', kind: 'Skill', name: 'Round Kick', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'RK' },
    { id: 'monk-skill-swimming', kind: 'Skill', name: 'Swimming', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'SW' },
    { id: 'monk-skill-throwing', kind: 'Skill', name: 'Throwing', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'TH' },
    { id: 'monk-skill-tiger-claw', kind: 'Skill', name: 'Tiger Claw', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'TC' },
    { id: 'monk-skill-alchemy', kind: 'Skill', name: 'Alchemy', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'AL' },
    { id: 'monk-skill-2h-piercing', kind: 'Skill', name: '2H Piercing', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: '2P' },
    { id: 'monk-skill-cleave', kind: 'Skill', name: 'Cleave', level: 1, category: '', subcategory: '', sourceClass: 'Monk', icon: 'CL' },
    { id: 'cleric-spell-strike', kind: 'Spell', name: 'Strike', level: 1, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'ST' },
    { id: 'cleric-spell-courage', kind: 'Spell', name: 'Courage', level: 1, category: 'HP Buffs', subcategory: 'HP type one', sourceClass: 'Cleric', icon: 'CO' },
    { id: 'cleric-spell-cure-poison', kind: 'Spell', name: 'Cure Poison', level: 1, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'CP' },
    { id: 'cleric-spell-minor-healing', kind: 'Spell', name: 'Minor Healing', level: 1, category: 'Heals', subcategory: 'Heals', sourceClass: 'Cleric', icon: 'MH' },
    { id: 'cleric-spell-yaulp', kind: 'Spell', name: 'Yaulp', level: 1, category: 'Statistic Buffs', subcategory: 'Attack', sourceClass: 'Cleric', icon: 'YA' },
    { id: 'cleric-spell-divine-aura', kind: 'Spell', name: 'Divine Aura', level: 1, category: 'Utility Beneficial', subcategory: 'Invulnerability', sourceClass: 'Cleric', icon: 'DA' },
    { id: 'cleric-spell-lull', kind: 'Spell', name: 'Lull', level: 1, category: 'Utility Detrimental', subcategory: 'Calm', sourceClass: 'Cleric', icon: 'LU' },
    { id: 'cleric-spell-cure-disease', kind: 'Spell', name: 'Cure Disease', level: 4, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'CD' },
    { id: 'cleric-spell-light-healing', kind: 'Spell', name: 'Light Healing', level: 4, category: 'Heals', subcategory: 'Heals', sourceClass: 'Cleric', icon: 'LH' },
    { id: 'cleric-spell-furor', kind: 'Spell', name: 'Furor', level: 5, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'FU' },
    { id: 'cleric-spell-gate', kind: 'Spell', name: 'Gate', level: 5, category: 'Transport', subcategory: 'Misc', sourceClass: 'Cleric', icon: 'GA' },
    { id: 'cleric-spell-center', kind: 'Spell', name: 'Center', level: 7, category: 'HP Buffs', subcategory: 'HP type one', sourceClass: 'Cleric', icon: 'CE' },
    { id: 'cleric-spell-root', kind: 'Spell', name: 'Root', level: 7, category: 'Utility Detrimental', subcategory: 'Root', sourceClass: 'Cleric', icon: 'RO' },
    { id: 'cleric-spell-bind-affinity', kind: 'Spell', name: 'Bind Affinity', level: 10, category: 'Utility Beneficial', subcategory: 'Misc', sourceClass: 'Cleric', icon: 'BA' },
    { id: 'cleric-spell-symbol-of-transal', kind: 'Spell', name: 'Symbol of Transal', level: 11, category: 'HP Buffs', subcategory: 'Symbol', sourceClass: 'Cleric', icon: 'SY' },
    { id: 'cleric-spell-holy-armor', kind: 'Spell', name: 'Holy Armor', level: 1, category: 'Statistic Buffs', subcategory: 'Armor Class', sourceClass: 'Cleric', icon: 'HA' },
    { id: 'cleric-spell-true-north', kind: 'Spell', name: 'True North', level: 1, category: 'Utility Beneficial', subcategory: 'Misc', sourceClass: 'Cleric', icon: 'TN' },
    { id: 'cleric-spell-flash-of-light', kind: 'Spell', name: 'Flash of Light', level: 1, category: 'Utility Detrimental', subcategory: 'Blind', sourceClass: 'Cleric', icon: 'FL' },
    { id: 'cleric-spell-spook-the-dead', kind: 'Spell', name: 'Spook the Dead', level: 1, category: 'Utility Detrimental', subcategory: 'Fear', sourceClass: 'Cleric', icon: 'SD' },
    { id: 'cleric-spell-stun', kind: 'Spell', name: 'Stun', level: 2, category: 'Direct Damage', subcategory: 'Stun', sourceClass: 'Cleric', icon: 'ST' },
    { id: 'cleric-spell-reckless-strength', kind: 'Spell', name: 'Reckless Strength', level: 2, category: 'Statistic Buffs', subcategory: 'Strength', sourceClass: 'Cleric', icon: 'RS' },
    { id: 'cleric-spell-summon-drink', kind: 'Spell', name: 'Summon Drink', level: 3, category: 'Create Item', subcategory: 'Summon Food/Water', sourceClass: 'Cleric', icon: 'SD' },
    { id: 'cleric-spell-cure-blindness', kind: 'Spell', name: 'Cure Blindness', level: 3, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'CB' },
    { id: 'cleric-spell-ward-undead', kind: 'Spell', name: 'Ward Undead', level: 4, category: 'Direct Damage', subcategory: 'Undead', sourceClass: 'Cleric', icon: 'WU' },
    { id: 'cleric-spell-soothe', kind: 'Spell', name: 'Soothe', level: 5, category: 'Utility Detrimental', subcategory: 'Calm', sourceClass: 'Cleric', icon: 'SO' },
    { id: 'cleric-spell-endure-poison', kind: 'Spell', name: 'Endure Poison', level: 6, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'EP' },
    { id: 'cleric-spell-sanctuary', kind: 'Spell', name: 'Sanctuary', level: 6, category: 'Utility Beneficial', subcategory: 'Misc', sourceClass: 'Cleric', icon: 'SA' },
    { id: 'cleric-spell-fear', kind: 'Spell', name: 'Fear', level: 6, category: 'Utility Detrimental', subcategory: 'Fear', sourceClass: 'Cleric', icon: 'FE' },
    { id: 'cleric-spell-hammer-of-wrath', kind: 'Spell', name: 'Hammer of Wrath', level: 7, category: 'Create Item', subcategory: 'Summon Weapon', sourceClass: 'Cleric', icon: 'HW' },
    { id: 'cleric-spell-summon-food', kind: 'Spell', name: 'Summon Food', level: 8, category: 'Create Item', subcategory: 'Summon Food/Water', sourceClass: 'Cleric', icon: 'SF' },
    { id: 'cleric-spell-remove-minor-curse', kind: 'Spell', name: 'Remove Minor Curse', level: 8, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'RM' },
    { id: 'cleric-spell-echo-of-health', kind: 'Spell', name: 'Echo of Health', level: 8, category: 'Heals', subcategory: 'Echoes', sourceClass: 'Cleric', icon: 'EH' },
    { id: 'cleric-spell-blessing-of-the-page', kind: 'Spell', name: 'Blessing of the Page', level: 8, category: 'Heals', subcategory: 'Indirect', sourceClass: 'Cleric', icon: 'BP' },
    { id: 'cleric-spell-endure-fire', kind: 'Spell', name: 'Endure Fire', level: 8, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'EF' },
    { id: 'cleric-spell-word-of-pain', kind: 'Spell', name: 'Word of Pain', level: 9, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'WP' },
    { id: 'cleric-spell-sense-the-dead', kind: 'Spell', name: 'Sense the Dead', level: 9, category: 'Utility Beneficial', subcategory: 'Misc', sourceClass: 'Cleric', icon: 'ST' },
    { id: 'cleric-spell-healing', kind: 'Spell', name: 'Healing', level: 10, category: 'Heals', subcategory: 'Heals', sourceClass: 'Cleric', icon: 'HE' },
    { id: 'cleric-spell-endure-disease', kind: 'Spell', name: 'Endure Disease', level: 11, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'ED' },
    { id: 'cleric-spell-invisibility-versus-undead', kind: 'Spell', name: 'Invisibility Versus Undead', level: 11, category: 'Utility Beneficial', subcategory: 'Invisibility', sourceClass: 'Cleric', icon: 'IV' },
    { id: 'cleric-spell-halo-of-light', kind: 'Spell', name: 'Halo of Light', level: 12, category: 'Create Item', subcategory: 'Summon Utility', sourceClass: 'Cleric', icon: 'HL' },
    { id: 'cleric-spell-reanimation', kind: 'Spell', name: 'Reanimation', level: 12, category: 'Heals', subcategory: 'Resurrection', sourceClass: 'Cleric', icon: 'RE' },
    { id: 'cleric-spell-sense-summoned', kind: 'Spell', name: 'Sense Summoned', level: 12, category: 'Utility Beneficial', subcategory: 'Summoned', sourceClass: 'Cleric', icon: 'SS' },
    { id: 'cleric-spell-expulse-undead', kind: 'Spell', name: 'Expulse Undead', level: 13, category: 'Direct Damage', subcategory: 'Undead', sourceClass: 'Cleric', icon: 'EU' },
    { id: 'cleric-spell-endure-cold', kind: 'Spell', name: 'Endure Cold', level: 13, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'EC' },
    { id: 'cleric-spell-cancel-magic', kind: 'Spell', name: 'Cancel Magic', level: 13, category: 'Utility Detrimental', subcategory: 'Dispel', sourceClass: 'Cleric', icon: 'CM' },
    { id: 'cleric-spell-smite', kind: 'Spell', name: 'Smite', level: 14, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'SM' },
    { id: 'cleric-spell-echoing-light', kind: 'Spell', name: 'Echoing Light', level: 14, category: 'Heals', subcategory: 'Echoes', sourceClass: 'Cleric', icon: 'EL' },
    { id: 'cleric-spell-spirit-armor', kind: 'Spell', name: 'Spirit Armor', level: 15, category: 'Statistic Buffs', subcategory: 'Armor Class', sourceClass: 'Cleric', icon: 'SA' },
    { id: 'cleric-spell-blessing-of-piety', kind: 'Spell', name: 'Blessing of Piety', level: 15, category: 'Utility Beneficial', subcategory: 'Spell Focus', sourceClass: 'Cleric', icon: 'BP' },
    { id: 'cleric-spell-calm', kind: 'Spell', name: 'Calm', level: 15, category: 'Utility Detrimental', subcategory: 'Calm', sourceClass: 'Cleric', icon: 'CA' },
    { id: 'cleric-spell-holy-might', kind: 'Spell', name: 'Holy Might', level: 16, category: 'Direct Damage', subcategory: 'Stun', sourceClass: 'Cleric', icon: 'HM' },
    { id: 'cleric-spell-blessing-of-the-squire', kind: 'Spell', name: 'Blessing of the Squire', level: 16, category: 'Heals', subcategory: 'Indirect', sourceClass: 'Cleric', icon: 'BS' },
    { id: 'cleric-spell-yaulp-ii', kind: 'Spell', name: 'Yaulp II', level: 16, category: 'Statistic Buffs', subcategory: 'Attack', sourceClass: 'Cleric', icon: 'Y2' },
    { id: 'cleric-spell-endure-magic', kind: 'Spell', name: 'Endure Magic', level: 16, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'EM' },
    { id: 'cleric-spell-ward-summoned', kind: 'Spell', name: 'Ward Summoned', level: 17, category: 'Direct Damage', subcategory: 'Summoned', sourceClass: 'Cleric', icon: 'WS' },
    { id: 'cleric-spell-daring', kind: 'Spell', name: 'Daring', level: 17, category: 'HP Buffs', subcategory: 'HP type one', sourceClass: 'Cleric', icon: 'DA' },
    { id: 'cleric-spell-reconstitution', kind: 'Spell', name: 'Reconstitution', level: 18, category: 'Heals', subcategory: 'Resurrection', sourceClass: 'Cleric', icon: 'RC' },
    { id: 'cleric-spell-word-of-shadow', kind: 'Spell', name: 'Word of Shadow', level: 19, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'WS' },
    { id: 'cleric-spell-celestial-remedy', kind: 'Spell', name: 'Celestial Remedy', level: 19, category: 'Heals', subcategory: 'Duration Heals', sourceClass: 'Cleric', icon: 'CR' },
    { id: 'cleric-spell-hammer-of-striking', kind: 'Spell', name: 'Hammer of Striking', level: 20, category: 'Create Item', subcategory: 'Summon Weapon', sourceClass: 'Cleric', icon: 'HS' },
    { id: 'cleric-spell-greater-healing', kind: 'Spell', name: 'Greater Healing', level: 20, category: 'Heals', subcategory: 'Heals', sourceClass: 'Cleric', icon: 'GH' },
    { id: 'cleric-spell-ward-of-vie', kind: 'Spell', name: 'Ward of Vie', level: 20, category: 'Utility Beneficial', subcategory: 'Melee Guard', sourceClass: 'Cleric', icon: 'WV' },
    { id: 'cleric-spell-symbol-of-ryltan', kind: 'Spell', name: 'Symbol of Ryltan', level: 21, category: 'HP Buffs', subcategory: 'Symbol', sourceClass: 'Cleric', icon: 'SR' },
    { id: 'cleric-spell-inspire-fear', kind: 'Spell', name: 'Inspire Fear', level: 21, category: 'Utility Detrimental', subcategory: 'Fear', sourceClass: 'Cleric', icon: 'IF' },
    { id: 'cleric-spell-wave-of-fear', kind: 'Spell', name: 'Wave of Fear', level: 21, category: 'Utility Detrimental', subcategory: 'Fear', sourceClass: 'Cleric', icon: 'WF' },
    { id: 'cleric-spell-bravery', kind: 'Spell', name: 'Bravery', level: 22, category: 'HP Buffs', subcategory: 'HP type one', sourceClass: 'Cleric', icon: 'BR' },
    { id: 'cleric-spell-counteract-poison', kind: 'Spell', name: 'Counteract Poison', level: 22, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'CP' },
    { id: 'cleric-spell-reparation', kind: 'Spell', name: 'Reparation', level: 22, category: 'Heals', subcategory: 'Resurrection', sourceClass: 'Cleric', icon: 'RP' },
    { id: 'cleric-spell-dismiss-undead', kind: 'Spell', name: 'Dismiss Undead', level: 23, category: 'Direct Damage', subcategory: 'Undead', sourceClass: 'Cleric', icon: 'DU' },
    { id: 'cleric-spell-remove-lesser-curse', kind: 'Spell', name: 'Remove Lesser Curse', level: 23, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'RL' },
    { id: 'cleric-spell-renewing-echo', kind: 'Spell', name: 'Renewing Echo', level: 24, category: 'Heals', subcategory: 'Echoes', sourceClass: 'Cleric', icon: 'RE' },
    { id: 'cleric-spell-sermon-of-the-righteous', kind: 'Spell', name: 'Sermon of the Righteous', level: 25, category: 'Damage Over Time', subcategory: 'Undead', sourceClass: 'Cleric', icon: 'SR' },
    { id: 'cleric-spell-guard', kind: 'Spell', name: 'Guard', level: 25, category: 'Statistic Buffs', subcategory: 'Armor Class', sourceClass: 'Cleric', icon: 'GU' },
    { id: 'cleric-spell-word-of-spirit', kind: 'Spell', name: 'Word of Spirit', level: 26, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'WO' },
    { id: 'cleric-spell-panic-the-dead', kind: 'Spell', name: 'Panic the Dead', level: 26, category: 'Utility Detrimental', subcategory: 'Fear', sourceClass: 'Cleric', icon: 'PD' },
    { id: 'cleric-spell-expulse-summoned', kind: 'Spell', name: 'Expulse Summoned', level: 27, category: 'Direct Damage', subcategory: 'Summoned', sourceClass: 'Cleric', icon: 'ES' },
    { id: 'cleric-spell-revive', kind: 'Spell', name: 'Revive', level: 27, category: 'Heals', subcategory: 'Resurrection', sourceClass: 'Cleric', icon: 'RV' },
    { id: 'cleric-spell-instill', kind: 'Spell', name: 'Instill', level: 27, category: 'Utility Detrimental', subcategory: 'Root', sourceClass: 'Cleric', icon: 'IN' },
    { id: 'cleric-spell-abundant-drink', kind: 'Spell', name: 'Abundant Drink', level: 28, category: 'Create Item', subcategory: 'Summon Food/Water', sourceClass: 'Cleric', icon: 'AD' },
    { id: 'cleric-spell-counteract-disease', kind: 'Spell', name: 'Counteract Disease', level: 28, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'CD' },
    { id: 'cleric-spell-mass-imbue-diamond', kind: 'Spell', name: 'Mass Imbue Diamond', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-mass-imbue-emerald', kind: 'Spell', name: 'Mass Imbue Emerald', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-imbue-sapphire', kind: 'Spell', name: 'Imbue Sapphire', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IS' },
    { id: 'cleric-spell-mass-imbue-peridot', kind: 'Spell', name: 'Mass Imbue Peridot', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-mass-imbue-plains-pebble', kind: 'Spell', name: 'Mass Imbue Plains Pebble', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-imbue-black-pearl', kind: 'Spell', name: 'Imbue Black Pearl', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IB' },
    { id: 'cleric-spell-mass-imbue-rose-quartz', kind: 'Spell', name: 'Mass Imbue Rose Quartz', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-imbue-emerald', kind: 'Spell', name: 'Imbue Emerald', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IE' },
    { id: 'cleric-spell-imbue-ruby', kind: 'Spell', name: 'Imbue Ruby', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IR' },
    { id: 'cleric-spell-imbue-amber', kind: 'Spell', name: 'Imbue Amber', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IA' },
    { id: 'cleric-spell-imbue-plains-pebble', kind: 'Spell', name: 'Imbue Plains Pebble', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IP' },
    { id: 'cleric-spell-imbue-topaz', kind: 'Spell', name: 'Imbue Topaz', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IT' },
    { id: 'cleric-spell-mass-imbue-ruby', kind: 'Spell', name: 'Mass Imbue Ruby', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-imbue-opal', kind: 'Spell', name: 'Imbue Opal', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IO' },
    { id: 'cleric-spell-mass-imbue-sapphire', kind: 'Spell', name: 'Mass Imbue Sapphire', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-mass-imbue-topaz', kind: 'Spell', name: 'Mass Imbue Topaz', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-imbue-rose-quartz', kind: 'Spell', name: 'Imbue Rose Quartz', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IR' },
    { id: 'cleric-spell-imbue-black-sapphire', kind: 'Spell', name: 'Imbue Black Sapphire', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IB' },
    { id: 'cleric-spell-mass-imbue-opal', kind: 'Spell', name: 'Mass Imbue Opal', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-imbue-diamond', kind: 'Spell', name: 'Imbue Diamond', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'ID' },
    { id: 'cleric-spell-imbue-peridot', kind: 'Spell', name: 'Imbue Peridot', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'IP' },
    { id: 'cleric-spell-mass-imbue-amber', kind: 'Spell', name: 'Mass Imbue Amber', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-mass-imbue-black-pearl', kind: 'Spell', name: 'Mass Imbue Black Pearl', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-mass-imbue-black-sapphire', kind: 'Spell', name: 'Mass Imbue Black Sapphire', level: 29, category: 'Create Item', subcategory: 'Imbue Gem', sourceClass: 'Cleric', icon: 'MI' },
    { id: 'cleric-spell-wrath', kind: 'Spell', name: 'Wrath', level: 29, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'WR' },
    { id: 'cleric-spell-celestial-health', kind: 'Spell', name: 'Celestial Health', level: 29, category: 'Heals', subcategory: 'Duration Heals', sourceClass: 'Cleric', icon: 'CH' },
    { id: 'cleric-spell-divine-barrier', kind: 'Spell', name: 'Divine Barrier', level: 29, category: 'Utility Beneficial', subcategory: 'Invulnerability', sourceClass: 'Cleric', icon: 'DB' },
    { id: 'cleric-spell-superior-healing', kind: 'Spell', name: 'Superior Healing', level: 30, category: 'Heals', subcategory: 'Heals', sourceClass: 'Cleric', icon: 'SH' },
    { id: 'cleric-spell-word-of-health', kind: 'Spell', name: 'Word of Health', level: 30, category: 'Heals', subcategory: 'Heals', sourceClass: 'Cleric', icon: 'WH' },
    { id: 'cleric-spell-resist-poison', kind: 'Spell', name: 'Resist Poison', level: 30, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'RP' },
    { id: 'cleric-spell-force', kind: 'Spell', name: 'Force', level: 31, category: 'Direct Damage', subcategory: 'Stun', sourceClass: 'Cleric', icon: 'FO' },
    { id: 'cleric-spell-symbol-of-pinzarn', kind: 'Spell', name: 'Symbol of Pinzarn', level: 31, category: 'HP Buffs', subcategory: 'Symbol', sourceClass: 'Cleric', icon: 'SP' },
    { id: 'cleric-spell-frenzied-strength', kind: 'Spell', name: 'Frenzied Strength', level: 31, category: 'Statistic Buffs', subcategory: 'Strength', sourceClass: 'Cleric', icon: 'FS' },
    { id: 'cleric-spell-valor', kind: 'Spell', name: 'Valor', level: 32, category: 'HP Buffs', subcategory: 'HP type one', sourceClass: 'Cleric', icon: 'VA' },
    { id: 'cleric-spell-renewal', kind: 'Spell', name: 'Renewal', level: 32, category: 'Heals', subcategory: 'Resurrection', sourceClass: 'Cleric', icon: 'RN' },
    { id: 'cleric-spell-atone', kind: 'Spell', name: 'Atone', level: 32, category: 'Utility Detrimental', subcategory: 'Memory Blur', sourceClass: 'Cleric', icon: 'AT' },
    { id: 'cleric-spell-abundant-food', kind: 'Spell', name: 'Abundant Food', level: 33, category: 'Create Item', subcategory: 'Summon Food/Water', sourceClass: 'Cleric', icon: 'AF' },
    { id: 'cleric-spell-expel-undead', kind: 'Spell', name: 'Expel Undead', level: 33, category: 'Direct Damage', subcategory: 'Undead', sourceClass: 'Cleric', icon: 'EU' },
    { id: 'cleric-spell-resist-fire', kind: 'Spell', name: 'Resist Fire', level: 33, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'RF' },
    { id: 'cleric-spell-tremor', kind: 'Spell', name: 'Tremor', level: 34, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'TR' },
    { id: 'cleric-spell-armor-of-protection', kind: 'Spell', name: 'Armor of Protection', level: 34, category: 'HP Buffs', subcategory: 'Shielding', sourceClass: 'Cleric', icon: 'AP' },
    { id: 'cleric-spell-celestial-echo', kind: 'Spell', name: 'Celestial Echo', level: 34, category: 'Heals', subcategory: 'Echoes', sourceClass: 'Cleric', icon: 'CE' },
    { id: 'cleric-spell-blessing-of-the-knight', kind: 'Spell', name: 'Blessing of the Knight', level: 34, category: 'Heals', subcategory: 'Indirect', sourceClass: 'Cleric', icon: 'BK' },
    { id: 'cleric-spell-blinding-luminance', kind: 'Spell', name: 'Blinding Luminance', level: 34, category: 'Utility Detrimental', subcategory: 'Blind', sourceClass: 'Cleric', icon: 'BL' },
    { id: 'cleric-spell-armor-of-faith', kind: 'Spell', name: 'Armor of Faith', level: 35, category: 'Statistic Buffs', subcategory: 'Armor Class', sourceClass: 'Cleric', icon: 'AF' },
    { id: 'cleric-spell-blessing-of-faith', kind: 'Spell', name: 'Blessing of Faith', level: 35, category: 'Utility Beneficial', subcategory: 'Spell Focus', sourceClass: 'Cleric', icon: 'BF' },
    { id: 'cleric-spell-resist-disease', kind: 'Spell', name: 'Resist Disease', level: 36, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'RD' },
    { id: 'cleric-spell-pacify', kind: 'Spell', name: 'Pacify', level: 36, category: 'Utility Detrimental', subcategory: 'Calm', sourceClass: 'Cleric', icon: 'PA' },
    { id: 'cleric-spell-invoke-fear', kind: 'Spell', name: 'Invoke Fear', level: 36, category: 'Utility Detrimental', subcategory: 'Fear', sourceClass: 'Cleric', icon: 'IF' },
    { id: 'cleric-spell-turning-of-the-unnatural', kind: 'Spell', name: 'Turning of the Unnatural', level: 37, category: 'Damage Over Time', subcategory: 'Undead', sourceClass: 'Cleric', icon: 'TU' },
    { id: 'cleric-spell-dismiss-summoned', kind: 'Spell', name: 'Dismiss Summoned', level: 37, category: 'Direct Damage', subcategory: 'Summoned', sourceClass: 'Cleric', icon: 'DS' },
    { id: 'cleric-spell-resuscitate', kind: 'Spell', name: 'Resuscitate', level: 37, category: 'Heals', subcategory: 'Resurrection', sourceClass: 'Cleric', icon: 'RS' },
    { id: 'cleric-spell-remove-curse', kind: 'Spell', name: 'Remove Curse', level: 38, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'RC' },
    { id: 'cleric-spell-resist-cold', kind: 'Spell', name: 'Resist Cold', level: 38, category: 'Statistic Buffs', subcategory: 'Resist Buff', sourceClass: 'Cleric', icon: 'RC' },
    { id: 'cleric-spell-nullify-magic', kind: 'Spell', name: 'Nullify Magic', level: 38, category: 'Utility Detrimental', subcategory: 'Dispel', sourceClass: 'Cleric', icon: 'NM' },
    { id: 'cleric-spell-word-of-souls', kind: 'Spell', name: 'Word of Souls', level: 39, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'WS' },
    { id: 'cleric-spell-sacred-word', kind: 'Spell', name: 'Sacred Word', level: 39, category: 'Direct Damage', subcategory: 'Stun', sourceClass: 'Cleric', icon: 'SW' },
    { id: 'cleric-spell-promised-renewal', kind: 'Spell', name: 'Promised Renewal', level: 39, category: 'Heals', subcategory: 'Delayed', sourceClass: 'Cleric', icon: 'PR' },
    { id: 'cleric-spell-hammer-of-requital', kind: 'Spell', name: 'Hammer of Requital', level: 40, category: 'Create Item', subcategory: 'Summon Weapon', sourceClass: 'Cleric', icon: 'HR' },
    { id: 'cleric-spell-guard-of-vie', kind: 'Spell', name: 'Guard of Vie', level: 40, category: 'Utility Beneficial', subcategory: 'Melee Guard', sourceClass: 'Cleric', icon: 'GV' },
    { id: 'cleric-spell-symbol-of-naltron', kind: 'Spell', name: 'Symbol of Naltron', level: 41, category: 'HP Buffs', subcategory: 'Symbol', sourceClass: 'Cleric', icon: 'SN' },
    { id: 'cleric-spell-yaulp-iii', kind: 'Spell', name: 'Yaulp III', level: 41, category: 'Statistic Buffs', subcategory: 'Attack', sourceClass: 'Cleric', icon: 'Y3' },
    { id: 'cleric-spell-resolution', kind: 'Spell', name: 'Resolution', level: 42, category: 'HP Buffs', subcategory: 'HP type one', sourceClass: 'Cleric', icon: 'RS' },
    { id: 'cleric-spell-restoration', kind: 'Spell', name: 'Restoration', level: 42, category: 'Heals', subcategory: 'Resurrection', sourceClass: 'Cleric', icon: 'RT' },
    { id: 'cleric-spell-earthquake', kind: 'Spell', name: 'Earthquake', level: 44, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'EQ' },
    { id: 'cleric-spell-retribution', kind: 'Spell', name: 'Retribution', level: 44, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'RB' },
    { id: 'cleric-spell-celestial-healing', kind: 'Spell', name: 'Celestial Healing', level: 44, category: 'Heals', subcategory: 'Duration Heals', sourceClass: 'Cleric', icon: 'CH' },
    { id: 'cleric-spell-healing-light', kind: 'Spell', name: 'Healing Light', level: 45, category: 'Heals', subcategory: 'Heals', sourceClass: 'Cleric', icon: 'HL' },
    { id: 'cleric-spell-word-of-healing', kind: 'Spell', name: 'Word of Healing', level: 45, category: 'Heals', subcategory: 'Heals', sourceClass: 'Cleric', icon: 'WH' },
    { id: 'cleric-spell-shield-of-words', kind: 'Spell', name: 'Shield of Words', level: 45, category: 'Statistic Buffs', subcategory: 'Armor Class', sourceClass: 'Cleric', icon: 'SW' },
    { id: 'cleric-spell-sound-of-force', kind: 'Spell', name: 'Sound of Force', level: 46, category: 'Direct Damage', subcategory: 'Stun', sourceClass: 'Cleric', icon: 'SF' },
    { id: 'cleric-spell-immobilize', kind: 'Spell', name: 'Immobilize', level: 46, category: 'Utility Detrimental', subcategory: 'Root', sourceClass: 'Cleric', icon: 'IM' },
    { id: 'cleric-spell-expel-summoned', kind: 'Spell', name: 'Expel Summoned', level: 47, category: 'Direct Damage', subcategory: 'Summoned', sourceClass: 'Cleric', icon: 'ES' },
    { id: 'cleric-spell-resurrection', kind: 'Spell', name: 'Resurrection', level: 47, category: 'Heals', subcategory: 'Resurrection', sourceClass: 'Cleric', icon: 'RS' },
    { id: 'cleric-spell-abolish-poison', kind: 'Spell', name: 'Abolish Poison', level: 48, category: 'Heals', subcategory: 'Cure', sourceClass: 'Cleric', icon: 'AP' },
    { id: 'cleric-spell-blessing-of-the-lord-command', kind: 'Spell', name: 'Blessing of the Lord Command', level: 48, category: 'Heals', subcategory: 'Indirect', sourceClass: 'Cleric', icon: 'BL' },
    { id: 'cleric-spell-improved-invisibility-to-undead', kind: 'Spell', name: 'Improved Invisibility to Undead', level: 48, category: 'Utility Beneficial', subcategory: 'Invisibility', sourceClass: 'Cleric', icon: 'II' },
    { id: 'cleric-spell-word-divine', kind: 'Spell', name: 'Word Divine', level: 49, category: 'Direct Damage', subcategory: 'Magic', sourceClass: 'Cleric', icon: 'WD' },
    { id: 'cleric-spell-armor-of-the-faithful', kind: 'Spell', name: 'Armor of the Faithful', level: 49, category: 'HP Buffs', subcategory: 'Shielding', sourceClass: 'Cleric', icon: 'AF' },
    { id: 'cleric-spell-ward-of-the-divine', kind: 'Spell', name: 'Ward of the Divine', level: 50, category: 'Utility Beneficial', subcategory: 'Combat Innates', sourceClass: 'Cleric', icon: 'WD' },
];

function getZoneConnections(zone: ZoneNode, useTranslocator: boolean): string[] {
    if (!useTranslocator) {
        return zone.connections;
    }
    if (zone.id === 'qeynos') {
        return [...zone.connections, 'east_freeport'];
    }
    if (zone.id === 'east_freeport') {
        return [...zone.connections, 'qeynos'];
    }
    return zone.connections;
}

type TimelineBucket = {
    second: number;
    outgoing: number;
    incoming: number;
    healing: number;
    rollingDps: number;
    casts: number;
    resists: number;
    interrupts: number;
};

function findZoneRoute(startId: string, destinationId: string, useTranslocator = false): string[] {
    if (!startId || !destinationId || !ZONE_BY_ID.has(startId) || !ZONE_BY_ID.has(destinationId)) {
        return [];
    }
    if (startId === destinationId) {
        return [startId];
    }

    const queue: string[][] = [[startId]];
    const visited = new Set<string>([startId]);

    while (queue.length > 0) {
        const route = queue.shift() ?? [];
        const current = route[route.length - 1];
        const zone = ZONE_BY_ID.get(current);
        if (!zone) {
            continue;
        }

        for (const next of getZoneConnections(zone, useTranslocator)) {
            if (visited.has(next)) {
                continue;
            }
            const nextRoute = [...route, next];
            if (next === destinationId) {
                return nextRoute;
            }
            visited.add(next);
            queue.push(nextRoute);
        }
    }

    return [];
}

function App() {
    const [launchMode, setLaunchMode] = useState<main.LaunchMode | null>(null);
    const [launchError, setLaunchError] = useState('');

    useEffect(() => {
        GetLaunchMode()
            .then(setLaunchMode)
            .catch((err) => setLaunchError(`Application startup error: ${err}`));
    }, []);

    if (launchError) return <div className="app-launch-message error">{launchError}</div>;
    if (!launchMode) return <div className="app-launch-message">Starting EQL Log Parser...</div>;
    if (launchMode.overlay) return <DPSOverlay mode={launchMode} />;
    return <MainApp />;
}

function DPSOverlay({ mode }: { mode: main.LaunchMode }) {
    const [snapshot, setSnapshot] = useState<main.DPSOverlaySnapshot | null>(null);
    const [error, setError] = useState('');
    const [expandedActors, setExpandedActors] = useState<Record<string, boolean>>({});
    const [sessionResetting, setSessionResetting] = useState(false);

    useEffect(() => {
        WindowSetAlwaysOnTop(true);
        let cancelled = false;
        let loading = false;
        const refresh = async () => {
            if (loading || !mode.logPath) return;
            loading = true;
            try {
                const next = await GetDPSOverlaySnapshot(mode.logPath);
                if (!cancelled) {
                    setSnapshot(next);
                    setError('');
                }
            } catch (err: any) {
                if (!cancelled) setError(String(err));
            } finally {
                loading = false;
            }
        };
        void refresh();
        const timer = window.setInterval(refresh, 1500);
        return () => {
            cancelled = true;
            window.clearInterval(timer);
        };
    }, [mode.logPath]);

    const actors = [...(snapshot?.actors ?? [])]
        .filter((actor) => (actor.dps ?? 0) > 0)
        .sort((left, right) => (right.dps ?? 0) - (left.dps ?? 0));
    const maxDPS = Math.max(1, ...actors.map((actor) => actor.dps ?? 0));

    async function resetSessionFromOverlay() {
        if (!mode.liveSession || sessionResetting) return;
        try {
            setSessionResetting(true);
            setError('');
            await RequestDPSOverlaySessionReset();
            setSnapshot(null);
            setExpandedActors({});
        } catch (err: any) {
            setError(`Session reset error: ${err}`);
            setSessionResetting(false);
        }
    }

    return (
        <div className="dps-overlay-root">
            <header className="dps-overlay-header">
                <div className="dps-overlay-title">
                    <span className="dps-live-dot" />
                    <span>Session Overlay</span>
                </div>
                <div className="dps-overlay-controls">
                    <button
                        aria-label="Reset live session"
                        disabled={!mode.liveSession || sessionResetting}
                        onClick={resetSessionFromOverlay}
                        title={mode.liveSession ? 'Restart session from now' : 'Session reset requires a running live tail'}
                        type="button"
                    >{sessionResetting ? '…' : '↻'}</button>
                    <button aria-label="Minimize DPS overlay" onClick={() => WindowMinimise()} title="Minimize" type="button">_</button>
                    <button aria-label="Close DPS overlay" onClick={() => Quit()} title="Close" type="button">×</button>
                </div>
            </header>
            <div className="dps-overlay-metrics">
                <div><span>Session DPS</span><strong>{(snapshot?.friendlyDps ?? 0).toFixed(1)}</strong></div>
                <div><span>EXP / HR</span><strong>{(snapshot?.experiencePerHour ?? 0).toFixed(2)}%</strong></div>
            </div>
            <div className="dps-overlay-columns"><span>Actor</span><span>DPS</span></div>
            <main className="dps-overlay-list">
                {actors.length > 0 ? actors.map((actor, index) => {
                    const expanded = !!expandedActors[actor.actor];
                    const sources = [...(actor.sources ?? [])].sort((left, right) => (right.dps ?? 0) - (left.dps ?? 0));
                    return (
                        <section className="dps-overlay-actor-group" key={actor.actor}>
                            <button
                                aria-expanded={expanded}
                                className="dps-overlay-row dps-overlay-row-button"
                                onClick={() => setExpandedActors((current) => ({ ...current, [actor.actor]: !current[actor.actor] }))}
                                title={`${expanded ? 'Hide' : 'Show'} ${actor.actor} damage sources`}
                                type="button"
                            >
                                <span className="dps-overlay-bar" style={{ width: `${Math.max(3, ((actor.dps ?? 0) / maxDPS) * 100)}%` }} />
                                <span className="dps-overlay-actor"><b>{index + 1}</b><i>{expanded ? 'v' : '>'}</i>{actor.actor}</span>
                                <strong>{(actor.dps ?? 0).toFixed(1)}</strong>
                            </button>
                            {expanded && (
                                <div className="dps-overlay-details">
                                    <div className="dps-overlay-detail-row dps-overlay-detail-head"><span>Source</span><span>Damage</span><span>DPS</span></div>
                                    {sources.length > 0 ? sources.map((source) => (
                                        <div className="dps-overlay-detail-row" key={`${actor.actor}:${source.name}`}>
                                            <span title={source.name}>{source.name}</span>
                                            <span>{(source.damage ?? 0).toLocaleString()}</span>
                                            <strong>{(source.dps ?? 0).toFixed(1)}</strong>
                                        </div>
                                    )) : <p className="dps-overlay-detail-empty">No source details available.</p>}
                                </div>
                            )}
                        </section>
                    );
                }) : <p className="dps-overlay-empty">{error || 'Waiting for outgoing damage...'}</p>}
            </main>
            {error && actors.length > 0 && <p className="dps-overlay-error">Update error: {error}</p>}
        </div>
    );
}

function MainApp() {
    const [activeTab, setActiveTab] = useState<Tab>('summary');
    const [status, setStatus] = useState('No log loaded.');
    const [logFile, setLogFile] = useState('');
    const [summary, setSummary] = useState<any | null>(null);
    const [sessionSummary, setSessionSummary] = useState<any | null>(null);
    const [sessionMessage, setSessionMessage] = useState('No session loaded.');
    const [sessionRestarting, setSessionRestarting] = useState(false);
    const [overlayLaunching, setOverlayLaunching] = useState(false);
    const [encounters, setEncounters] = useState<main.EncounterSummary[]>([]);
    const [combatMessage, setCombatMessage] = useState('No encounters loaded.');
    const [lootSummary, setLootSummary] = useState<main.LootSummary | null>(null);
    const [lootMessage, setLootMessage] = useState('No loot loaded.');
    const [lootMode, setLootMode] = useState<'npc' | 'item'>('npc');
    const [lootView, setLootView] = useState<'session' | 'historical_named'>('session');
    const [lootSearch, setLootSearch] = useState('');
    const [lootSort, setLootSort] = useState<LootSortState>({ key: 'drops', direction: 'desc' });
    const [lootDetailSort, setLootDetailSort] = useState<LootDetailSortState>({ key: 'count', direction: 'desc' });
    const [historicalNamedLoot, setHistoricalNamedLoot] = useState<main.LootNPCSummary[]>([]);
    const [chatSummary, setChatSummary] = useState<main.ChatSummary | null>(null);
    const [chatMessage, setChatMessage] = useState('No chats loaded.');
    const [liveStatus, setLiveStatus] = useState<main.LiveTailStatus | null>(null);
    const [liveMessage, setLiveMessage] = useState('No live log selected.');
    const [deadLetterLines, setDeadLetterLines] = useState<string[]>([]);
    const [archiveListing, setArchiveListing] = useState<main.LogDirectoryListing | null>(null);
    const [liveListing, setLiveListing] = useState<main.LogDirectoryListing | null>(null);
    const [pendingArchivePath, setPendingArchivePath] = useState('');
    const [archivePickerMessage, setArchivePickerMessage] = useState('');
    const [livePickerMessage, setLivePickerMessage] = useState('');
    const [seedMessage, setSeedMessage] = useState('Seed files are loaded manually from data/entities.');
    const [gameDirectory, setGameDirectory] = useState(DEFAULT_GAME_DIRECTORY);
    const [gameDirectoryMessage, setGameDirectoryMessage] = useState('Game directory controls the setup log browser.');
    const [characterOptions, setCharacterOptions] = useState<main.CharacterLogOption[]>([]);
    const [selectedCharacterName, setSelectedCharacterName] = useState('');
    const [characterData, setCharacterData] = useState<Record<string, PlannerCharacterData>>({});
    const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
    const [setupSettingsLoaded, setSetupSettingsLoaded] = useState(false);
    const [spellbookMessage, setSpellbookMessage] = useState('');
    const [selectedActor, setSelectedActor] = useState('');
    const [selectedTarget, setSelectedTarget] = useState('');
    const [actorSort, setActorSort] = useState<SortState>({ key: 'name', direction: 'asc' });
    const [targetSort, setTargetSort] = useState<SortState>({ key: 'name', direction: 'asc' });
    const [expandedEncounters, setExpandedEncounters] = useState<Record<string, boolean>>({});
    const [expandedRows, setExpandedRows] = useState<Record<string, boolean>>({});
    const [expandedLoot, setExpandedLoot] = useState<Record<string, boolean>>({});
    const [expandedChats, setExpandedChats] = useState<Record<string, boolean>>({});
    const [currentZoneId, setCurrentZoneId] = useState('qeynos');
    const [destinationZoneId, setDestinationZoneId] = useState('east_freeport');
    const [wizardPortalAvailable, setWizardPortalAvailable] = useState(false);
    const [druidPortalAvailable, setDruidPortalAvailable] = useState(false);
    const [translocatorAvailable, setTranslocatorAvailable] = useState(false);
    const [plannerRace, setPlannerRace] = useState<PlannerRace>('Iksar');
    const [plannerDeity, setPlannerDeity] = useState<PlannerDeity>('Cazic Thule');
    const [primaryClass, setPrimaryClass] = useState<PlannerClass>('Warrior');
    const [secondaryClass, setSecondaryClass] = useState<PlannerClass>('Cleric');
    const [tertiaryClass, setTertiaryClass] = useState<PlannerClass>('Monk');
    const [abilitySort, setAbilitySort] = useState<PlannerSortState>({ key: 'level', direction: 'asc' });
    const [spellSort, setSpellSort] = useState<PlannerSortState>({ key: 'level', direction: 'asc' });
    const [hideOwnedSpells, setHideOwnedSpells] = useState(false);
    const [hideUnusableSpells, setHideUnusableSpells] = useState(false);
    const [hideUnusableSkillAbilities, setHideUnusableSkillAbilities] = useState(false);
    const lastParserHelpEncounterKey = useRef('');

    const liveTotal = liveStatus?.totalLines ?? 0;
    const activeLogPath = (liveStatus?.running || liveTotal > 0) ? liveStatus?.logPath ?? '' : logFile;
    const parsedLines = summary ? summary.lineCount - summary.unknownLines : 0;
    const coverage = summary && summary.lineCount > 0 ? ((parsedLines / summary.lineCount) * 100).toFixed(4) : '0.0000';
    const routeInfo = useMemo(() => {
        const directRoute = findZoneRoute(currentZoneId, destinationZoneId, translocatorAvailable);
        if (!wizardPortalAvailable && !druidPortalAvailable) {
            return { zoneIds: directRoute, sourceZoneId: currentZoneId, usingPortal: false };
        }

        const portalRoutes = ZONES
            .filter((zone) => (wizardPortalAvailable && zone.wizardPortal) || (druidPortalAvailable && zone.druidPortal))
            .map((zone) => ({ sourceZoneId: zone.id, zoneIds: findZoneRoute(zone.id, destinationZoneId, translocatorAvailable) }))
            .filter((route) => route.zoneIds.length > 0)
            .sort((left, right) => left.zoneIds.length - right.zoneIds.length);

        return portalRoutes[0]
            ? { ...portalRoutes[0], usingPortal: true }
            : { zoneIds: directRoute, sourceZoneId: currentZoneId, usingPortal: false };
    }, [currentZoneId, destinationZoneId, wizardPortalAvailable, druidPortalAvailable, translocatorAvailable]);
    const routeZoneIds = routeInfo.zoneIds;
    const routeZoneNames = useMemo(() => routeZoneIds.map((id) => ZONE_BY_ID.get(id)?.name ?? id), [routeZoneIds]);
    const gameLogDirectory = useMemo(() => joinWindowsPath(gameDirectory, 'Logs'), [gameDirectory]);
    const selectedCharacterData = useMemo(
        () => normalizePlannerCharacterData(characterData[selectedCharacterName]),
        [characterData, selectedCharacterName],
    );
    const unlockedRaces = useMemo(() => PLANNER_RACES.filter((race) => selectedCharacterData.raceUnlocks[race]), [selectedCharacterData]);
    const unlockedDeities = useMemo(() => PLANNER_DEITIES.filter((deity) => selectedCharacterData.deityUnlocks[deity]), [selectedCharacterData]);
    const unlockedPrimaryClasses = useMemo(() => PLANNER_CLASSES.filter((className) => selectedCharacterData.classProgress[className]?.primary), [selectedCharacterData]);
    const selectedPrimaryClass = unlockedPrimaryClasses.includes(primaryClass) ? primaryClass : null;
    const plannerClasses = useMemo(
        () => [selectedPrimaryClass, secondaryClass, tertiaryClass].filter((className): className is PlannerClass => !!className),
        [selectedPrimaryClass, secondaryClass, tertiaryClass],
    );
    const plannerPowerScores = useMemo(
        () => calculatePlannerPowerScores(selectedCharacterData, plannerClasses),
        [selectedCharacterData, plannerClasses],
    );

    useEffect(() => {
        LoadSetupSettings()
            .then((settings) => {
                if (settings?.gameDirectory) {
                    setGameDirectory(settings.gameDirectory);
                }
                if (settings?.characterName) {
                    setSelectedCharacterName(settings.characterName);
                }
                setSidebarCollapsed(!!settings?.sidebarCollapsed);
                setCharacterData(normalizeCharacterDataMap(settings?.characterData));
                setSetupSettingsLoaded(true);
            })
            .catch((err) => {
                setGameDirectoryMessage(`Settings load error: ${err}`);
                setSetupSettingsLoaded(true);
            });
    }, []);

    useEffect(() => {
        if (!setupSettingsLoaded) {
            return;
        }
        SaveSetupSettings(main.SetupSettings.createFrom({ gameDirectory, characterName: selectedCharacterName, sidebarCollapsed, characterData }))
            .catch((err) => setGameDirectoryMessage(`Settings save error: ${err}`));
    }, [setupSettingsLoaded, gameDirectory, selectedCharacterName, sidebarCollapsed, characterData]);

    useEffect(() => {
        if (!setupSettingsLoaded) {
            return;
        }
        loadCharacterSpellbook(gameDirectory, selectedCharacterName);
    }, [setupSettingsLoaded, gameDirectory, selectedCharacterName]);

    useEffect(() => {
        if (unlockedRaces.length > 0 && !unlockedRaces.includes(plannerRace)) {
            setPlannerRace(unlockedRaces[0]);
        }
    }, [plannerRace, unlockedRaces]);

    useEffect(() => {
        if (unlockedDeities.length > 0 && !unlockedDeities.includes(plannerDeity)) {
            setPlannerDeity(unlockedDeities[0]);
        }
    }, [plannerDeity, unlockedDeities]);

    useEffect(() => {
        if (!unlockedPrimaryClasses.includes(primaryClass) && unlockedPrimaryClasses[0]) {
            setPrimaryClass(unlockedPrimaryClasses[0]);
        }
    }, [primaryClass, unlockedPrimaryClasses]);

    useEffect(() => {
        if (selectedPrimaryClass && secondaryClass === selectedPrimaryClass) {
            const nextSecondary = PLANNER_CLASSES.find((className) => className !== selectedPrimaryClass && className !== tertiaryClass);
            if (nextSecondary) setSecondaryClass(nextSecondary);
        }
        if ((selectedPrimaryClass && tertiaryClass === selectedPrimaryClass) || tertiaryClass === secondaryClass) {
            const nextTertiary = PLANNER_CLASSES.find((className) => className !== selectedPrimaryClass && className !== secondaryClass);
            if (nextTertiary) setTertiaryClass(nextTertiary);
        }
    }, [selectedPrimaryClass, secondaryClass, tertiaryClass]);

    useEffect(() => {
        GetLiveTailStatus()
            .then((current) => {
                setLiveStatus(current);
                setDeadLetterLines(current.recentUnknowns ?? []);
                if (current.running) {
                    setLiveMessage('Live tail is running.');
                }
            })
            .catch((err) => setLiveMessage(`Live status error: ${err}`));

        const unsubscribeLive = EventsOn('live-tail-update', (next: main.LiveTailStatus) => {
            setLiveStatus(next);
            setDeadLetterLines(next.recentUnknowns ?? []);
            setLiveMessage(next.running ? 'Live tail is running.' : 'Live tail stopped.');
        });
        const unsubscribeArchive = EventsOn('archive-load-update', (next: any) => {
            const lines = (next?.lines ?? 0).toLocaleString();
            const persisted = (next?.persisted ?? 0).toLocaleString();
            if (next?.error) {
                const message = `Archive load error after ${lines} lines: ${next.error}`;
                setStatus(`Archive load error: ${next.error}`);
                setArchivePickerMessage(message);
                return;
            }
            if (next?.done) {
                setStatus('Log loaded.');
                setArchivePickerMessage(`Archive loaded: ${lines} lines, ${persisted} parsed events saved.`);
                return;
            }
            if ((next?.lines ?? 0) > 0 || (next?.persisted ?? 0) > 0) {
                const message = `Reading log file... ${lines} lines scanned, ${persisted} parsed events saved.`;
                setStatus(message);
                setArchivePickerMessage(message);
            }
        });
        return () => {
            unsubscribeLive();
            unsubscribeArchive();
        };
    }, []);

    useEffect(() => {
        loadLogDirectory('archive', gameLogDirectory);
        loadLogDirectory('live', gameLogDirectory);
        loadLogCharacters(gameLogDirectory, true);
    }, [gameLogDirectory]);

    useEffect(() => {
        if (activeTab !== 'setup') {
            return;
        }
        const timer = window.setInterval(() => {
            loadLogDirectory('live', liveListing?.path || liveStatus?.logPath || '');
            loadLogDirectory('archive', archiveListing?.path || logFile || '');
            loadLogCharacters(gameLogDirectory, true);
        }, 3000);
        return () => window.clearInterval(timer);
    }, [activeTab, archiveListing?.path, liveListing?.path, liveStatus?.logPath, logFile, gameLogDirectory, selectedCharacterName]);

    async function loadLogDirectory(kind: 'archive' | 'live', path: string) {
        try {
            const listing = await BrowseLogDirectory(path);
            if (kind === 'archive') {
                setArchiveListing(listing);
                setArchivePickerMessage('');
            } else {
                setLiveListing(listing);
                setLivePickerMessage('');
            }
        } catch (err: any) {
            const message = `Browse error: ${err}`;
            if (kind === 'archive') {
                setArchivePickerMessage(message);
            } else {
                setLivePickerMessage(message);
            }
        }
    }

    async function loadLogCharacters(path: string, preserveSelection = true) {
        try {
            const options = await GetLogCharacterOptions(path);
            const nextOptions = options ?? [];
            setCharacterOptions(nextOptions);
            setSelectedCharacterName((current) => {
                if (preserveSelection && current && nextOptions.some((option) => option.name === current)) {
                    return current;
                }
                return nextOptions[0]?.name ?? '';
            });
            setGameDirectoryMessage(nextOptions.length > 0 ? 'Characters loaded from the Logs folder.' : 'No eqlog character files found in the Logs folder.');
        } catch (err: any) {
            setCharacterOptions([]);
            setSelectedCharacterName('');
            setGameDirectoryMessage(`Character load error: ${err}`);
        }
    }

    async function chooseGameDirectory() {
        try {
            const selected = await SelectGameDirectory(gameDirectory);
            if (!selected) {
                return;
            }
            setGameDirectory(selected);
            setPendingArchivePath('');
            setArchivePickerMessage('Game directory changed. Select an archive log.');
            setLivePickerMessage('Game directory changed. Select a live log.');
            setGameDirectoryMessage('Game directory selected.');
        } catch (err: any) {
            setGameDirectoryMessage(`Game directory selection error: ${err}`);
        }
    }

    function updateClassProgress(className: PlannerClass, patch: Partial<PlannerClassProgress>) {
        if (!selectedCharacterName) {
            return;
        }
        setCharacterData((current) => {
            const currentCharacter = normalizePlannerCharacterData(current[selectedCharacterName]);
            const nextCharacter = normalizePlannerCharacterData({
                ...currentCharacter,
                classProgress: {
                    ...currentCharacter.classProgress,
                    [className]: {
                        ...currentCharacter.classProgress[className],
                        ...patch,
                    },
                },
            });
            return {
                ...current,
                [selectedCharacterName]: nextCharacter,
            };
        });
    }

    function updateRaceUnlock(race: PlannerRace, unlocked: boolean) {
        if (!selectedCharacterName) {
            return;
        }
        setCharacterData((current) => {
            const currentCharacter = normalizePlannerCharacterData(current[selectedCharacterName]);
            return {
                ...current,
                [selectedCharacterName]: {
                    ...currentCharacter,
                    raceUnlocks: {
                        ...currentCharacter.raceUnlocks,
                        [race]: unlocked,
                    },
                },
            };
        });
    }

    function updateDeityUnlock(deity: PlannerDeity, unlocked: boolean) {
        if (!selectedCharacterName) {
            return;
        }
        setCharacterData((current) => {
            const currentCharacter = normalizePlannerCharacterData(current[selectedCharacterName]);
            return {
                ...current,
                [selectedCharacterName]: {
                    ...currentCharacter,
                    deityUnlocks: {
                        ...currentCharacter.deityUnlocks,
                        [deity]: unlocked,
                    },
                },
            };
        });
    }

    function updateSpellState(spellKey: string, patch: Partial<PlannerSpellState>) {
        if (!selectedCharacterName) {
            return;
        }
        setCharacterData((current) => {
            const currentCharacter = normalizePlannerCharacterData(current[selectedCharacterName]);
            const currentSpell = currentCharacter.spellState[spellKey] ?? { owned: false, bonusLevel: 0 };
            return {
                ...current,
                [selectedCharacterName]: {
                    ...currentCharacter,
                    spellState: {
                        ...currentCharacter.spellState,
                        [spellKey]: {
                            ...currentSpell,
                            ...patch,
                            bonusLevel: normalizeSpellBonusLevel(patch.bonusLevel ?? currentSpell.bonusLevel),
                        },
                    },
                },
            };
        });
    }

    async function resetSelectedCharacterData() {
        if (!selectedCharacterName) {
            setGameDirectoryMessage('Select a character before resetting app data.');
            return;
        }
        try {
            const resetPaths = await ResetCharacterDataFiles(gameDirectory, selectedCharacterName);
            setCharacterData((current) => {
                const next = { ...current };
                delete next[selectedCharacterName];
                return next;
            });
            const resetCount = resetPaths?.length ?? 0;
            setSpellbookMessage(resetCount > 0 ? `Spellbook exports reset: ${resetCount}` : `No ${selectedCharacterName} spellbook exports found to reset.`);
            setGameDirectoryMessage(`${selectedCharacterName} app data reset.`);
        } catch (err: any) {
            setGameDirectoryMessage(`Character reset error: ${err}`);
        }
    }

    async function loadCharacterSpellbook(path: string, characterName: string) {
        if (!characterName) {
            setSpellbookMessage('');
            return;
        }
        try {
            const spellbook = await GetCharacterSpellbook(path, characterName);
            const spellNames = spellbook?.spells ?? [];
            setCharacterData((current) => {
                const currentCharacter = normalizePlannerCharacterData(current[characterName]);
                const spellState = { ...currentCharacter.spellState };
                for (const spellName of spellNames) {
                    const key = plannerSpellNameKey(spellName);
                    spellState[key] = {
                        owned: true,
                        bonusLevel: spellState[key]?.bonusLevel ?? 0,
                    };
                }
                return {
                    ...current,
                    [characterName]: {
                        ...currentCharacter,
                        spellState,
                    },
                };
            });
            setSpellbookMessage(spellbook?.path ? `Spellbook loaded: ${spellbook.path}` : `No ${characterName} spellbook export found.`);
        } catch (err: any) {
            setSpellbookMessage(`Spellbook load error: ${err}`);
        }
    }

    async function loadSelectedArchive() {
        if (!pendingArchivePath) {
            setArchivePickerMessage('Select an archive log first.');
            return;
        }
        try {
            setStatus('Reading log file...');
            setArchivePickerMessage('Reading log file...');
            const result = await AnalyzeLog(pendingArchivePath);
            setSummary(result);
            setLogFile(pendingArchivePath);
            setStatus('Log loaded.');
            setArchivePickerMessage(`Archive loaded: ${result.lineCount.toLocaleString()} lines, ${(result.lineCount - result.unknownLines).toLocaleString()} parsed.`);
        } catch (err: any) {
            setStatus(`Error: ${err}`);
            setArchivePickerMessage(`Archive load error: ${err}`);
        }
    }

    async function selectLivePath(path: string) {
        try {
            await SetLiveLogFile(path);
            const next = await GetLiveTailStatus();
            setLiveStatus(next);
            setDeadLetterLines(next.recentUnknowns ?? []);
            setSelectedActor('');
            setSelectedTarget('');
            setLiveMessage('Live log selected.');
            setLivePickerMessage('');
        } catch (err: any) {
            setLiveMessage(`Live selection error: ${err}`);
            setLivePickerMessage(`Live selection error: ${err}`);
        }
    }

    async function startLiveTail() {
        if (!liveStatus?.logPath) {
            setLiveMessage('Select a live log first.');
            return;
        }
        try {
            const next = await StartLiveTail(liveStatus.logPath);
            setLiveStatus(next);
            setDeadLetterLines(next.recentUnknowns ?? []);
            setLiveMessage('Live tail is running.');
        } catch (err: any) {
            setLiveMessage(`Live start error: ${err}`);
        }
    }

    async function stopLiveTail() {
        try {
            const next = await StopLiveTail();
            setLiveStatus(next);
            setLiveMessage('Live tail stopped.');
        } catch (err: any) {
            setLiveMessage(`Live stop error: ${err}`);
        }
    }

    async function createNewLog() {
        const dir = liveStatus?.logPath || liveListing?.path || '';
        try {
            setLiveMessage('Archiving active EQ logs...');
            const result = await ArchiveActiveLogFiles(dir);
            const next = await GetLiveTailStatus();
            setLiveStatus(next);
            setDeadLetterLines([]);
            setSelectedActor('');
            setSelectedTarget('');
            await loadLogDirectory('live', liveListing?.path || next.logPath || '');
            setLiveMessage(result.renamed > 0 ? `Archived ${result.renamed.toLocaleString()} active log file(s).` : 'No active eqlog*.txt files found to archive.');
        } catch (err: any) {
            setLiveMessage(`New log error: ${err}`);
        }
    }

    async function refreshDeadLetter() {
        try {
            const next = await ReadDeadLetterTail(liveStatus?.deadLetterPath ?? '');
            setDeadLetterLines(next ?? []);
            setLiveMessage('Dead-letter tail refreshed.');
        } catch (err: any) {
            setLiveMessage(`Dead-letter read error: ${err}`);
        }
    }

    async function classifyEntity(name: string, classification: string) {
        if (!name) {
            setLiveMessage('Select an entity first.');
            return;
        }
        try {
            const next = await SetEntityClassification(name, classification);
            setLiveStatus(next);
            if (activeTab === 'loot') {
                if (lootView === 'historical_named') await refreshHistoricalNamedLoot(true);
                else await refreshLootSummary(true);
            }
            setLiveMessage(`${name} classified as ${classification}.`);
        } catch (err: any) {
            setLiveMessage(`Classification error: ${err}`);
        }
    }

    async function importEntitySeeds() {
        try {
            setSeedMessage('Updating seed classifications...');
            const result = await ImportEntitySeeds();
            const next = await GetLiveTailStatus();
            setLiveStatus(next);
            setSeedMessage(`Seed update complete: ${result.loaded.toLocaleString()} loaded, ${result.updated.toLocaleString()} updated, ${result.skipped.toLocaleString()} skipped.`);
        } catch (err: any) {
            setSeedMessage(`Seed update error: ${err}`);
        }
    }

    const refreshSessionSummary = useCallback(async (silent = false) => {
        if (!activeLogPath) {
            setSessionMessage('Select an archive log or start live tail first.');
            return;
        }
        try {
            if (!silent) setSessionMessage('Building session summary...');
            const result = await GetSessionSummary(activeLogPath);
            setSessionSummary(result);
            setSessionMessage(result ? 'Session summary loaded.' : 'No session data found.');
        } catch (err: any) {
            setSessionMessage(`Session summary error: ${err}`);
        }
    }, [activeLogPath]);

    async function restartLiveSession() {
        if (!liveStatus?.running) {
            setSessionMessage('Restart Session is available while live tail is running.');
            return;
        }
        try {
            setSessionRestarting(true);
            setSessionMessage('Restarting live session...');
            const next = await RestartLiveSession();
            setLiveStatus(next);
            setSessionSummary(null);
            setEncounters([]);
            setLootSummary(null);
            setChatSummary(null);
            setSessionMessage('Session restarted. Tracking from now.');
        } catch (err: any) {
            setSessionMessage(`Session restart error: ${err}`);
        } finally {
            setSessionRestarting(false);
        }
    }

    async function openSessionDPSOverlay() {
        if (!activeLogPath) {
            setSessionMessage('Select an archive log or start live tail before opening the DPS overlay.');
            return;
        }
        try {
            setOverlayLaunching(true);
            await OpenDPSOverlay(activeLogPath);
            setSessionMessage('DPS overlay opened. Drag its header to position it over the game.');
        } catch (err: any) {
            setSessionMessage(`DPS overlay error: ${err}`);
        } finally {
            setOverlayLaunching(false);
        }
    }

    const refreshCombatEncounters = useCallback(async (silent = false) => {
        if (!activeLogPath) {
            setCombatMessage('Select an archive log or start live tail first.');
            return;
        }
        try {
            if (!silent) setCombatMessage('Building encounters...');
            const result = await GetCombatEncounters(activeLogPath);
            setEncounters(result ?? []);
            const latestEncounter = result?.[0];
            if (latestEncounter) {
                const helpKey = `${activeLogPath}:${latestEncounter.id}:${latestEncounter.endTime}:${latestEncounter.totalDamage}`;
                if (helpKey !== lastParserHelpEncounterKey.current) {
                    lastParserHelpEncounterKey.current = helpKey;
                    await WriteParserHelpEncounter(gameDirectory, latestEncounter);
                }
            }
            setCombatMessage((result?.length ?? 0) > 0 ? 'Encounters loaded.' : 'No damage encounters found.');
        } catch (err: any) {
            setCombatMessage(`Combat refresh error: ${err}`);
        }
    }, [activeLogPath, gameDirectory]);

    const refreshLootSummary = useCallback(async (silent = false) => {
        if (!activeLogPath) {
            setLootMessage('Select an archive log or start live tail first.');
            return;
        }
        try {
            if (!silent) setLootMessage('Building loot summary...');
            const result = await GetLootSummary(activeLogPath);
            setLootSummary(result);
            setLootMessage((result?.totalDrops ?? 0) > 0 || (result?.currencyCopper ?? 0) > 0 ? 'Loot loaded.' : 'No loot found.');
        } catch (err: any) {
            setLootMessage(`Loot refresh error: ${err}`);
        }
    }, [activeLogPath]);

    const refreshHistoricalNamedLoot = useCallback(async (silent = false) => {
        try {
            if (!silent) setLootMessage('Loading historical named loot...');
            const result = await GetHistoricalNamedLoot();
            setHistoricalNamedLoot(result ?? []);
            setLootMessage((result?.length ?? 0) > 0 ? 'Historical named loot loaded.' : 'No historical named loot recorded.');
        } catch (err: any) {
            setLootMessage(`Historical named loot error: ${err}`);
        }
    }, []);

    const refreshChatSummary = useCallback(async (silent = false) => {
        if (!activeLogPath) {
            setChatMessage('Select an archive log or start live tail first.');
            return;
        }
        try {
            if (!silent) setChatMessage('Loading chats...');
            const result = await GetChatSummary(activeLogPath);
            setChatSummary(result);
            setChatMessage((result?.totalMessages ?? 0) > 0 ? 'Chats loaded.' : 'No chats found.');
        } catch (err: any) {
            setChatMessage(`Chat refresh error: ${err}`);
        }
    }, [activeLogPath]);

    useEffect(() => {
        if (!activeLogPath) return;
        if (activeTab === 'summary') refreshSessionSummary(true);
        if (activeTab === 'combat') refreshCombatEncounters(true);
        if (activeTab === 'loot') {
            if (lootView === 'historical_named') refreshHistoricalNamedLoot(true);
            else refreshLootSummary(true);
        }
        if (activeTab === 'chats') refreshChatSummary(true);
        if (!liveStatus?.running || !['summary', 'combat', 'loot', 'chats'].includes(activeTab)) return;
        const timer = window.setInterval(() => {
            if (activeTab === 'summary') refreshSessionSummary(true);
            if (activeTab === 'combat') refreshCombatEncounters(true);
            if (activeTab === 'loot') {
                if (lootView === 'historical_named') refreshHistoricalNamedLoot(true);
                else refreshLootSummary(true);
            }
            if (activeTab === 'chats') refreshChatSummary(true);
        }, 2000);
        return () => window.clearInterval(timer);
    }, [activeTab, activeLogPath, liveStatus?.running, lootView, refreshChatSummary, refreshCombatEncounters, refreshHistoricalNamedLoot, refreshLootSummary, refreshSessionSummary]);

    function toggle(key: string) {
        setExpandedRows((current) => ({ ...current, [key]: !current[key] }));
    }

    const visibleActorEntities = useMemo(() => {
        const entities = liveStatus?.actorEntities?.length
            ? liveStatus.actorEntities
            : (liveStatus?.actorNames ?? []).map((name) => main.EntityClassification.createFrom({ name, classification: 'unknown', confidence: 0, source: '' }));
        return sortEntities(entities.filter((entity) => isVisibleEntityName(entity.name)), actorSort);
    }, [actorSort, liveStatus?.actorEntities, liveStatus?.actorNames]);
    const visibleTargetEntities = useMemo(() => {
        const entities = liveStatus?.targetEntities?.length
            ? liveStatus.targetEntities
            : (liveStatus?.targetNames ?? []).map((name) => main.EntityClassification.createFrom({ name, classification: 'unknown', confidence: 0, source: '' }));
        return sortEntities(entities.filter((entity) => isVisibleEntityName(entity.name)), targetSort);
    }, [targetSort, liveStatus?.targetEntities, liveStatus?.targetNames]);

    const viewTitle = activeTab === 'summary' ? 'Session Summary'
        : activeTab === 'combat' ? 'Combat'
            : activeTab === 'loot' ? 'Loot'
                : activeTab === 'chats' ? 'Chats'
                    : activeTab === 'navigation' ? 'Navigation'
                        : activeTab === 'class-planning' ? 'Character Planning'
                            : activeTab === 'setup' ? 'Setup'
                                : 'Diagnostics';
    const viewMessage = activeTab === 'summary' ? sessionMessage
        : activeTab === 'combat' ? combatMessage
            : activeTab === 'loot' ? lootMessage
                : activeTab === 'chats' ? chatMessage
                    : activeTab === 'navigation' ? 'Zone-to-zone travel routes.'
                        : activeTab === 'class-planning' ? `${plannerRace} / ${plannerDeity} plan across ${plannerClasses.join(', ')}.`
                            : activeTab === 'setup' ? 'Configure archive and live log sources.'
                                : liveMessage;

    return (
        <div id="App" className={sidebarCollapsed ? 'sidebar-collapsed' : ''}>
            <aside className="sidebar">
                <button
                    className="sidebar-toggle"
                    onClick={() => setSidebarCollapsed((current) => !current)}
                    type="button"
                    aria-label={sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                    title={sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                >
                    {sidebarCollapsed ? '>' : '<'}
                </button>
                <div className="sidebar-brand">
                    <img className="brand-logo" src={eqlLogo} alt="" />
                    <h1 className="sidebar-title">EQL - Log Parser</h1>
                    <p className="status sidebar-status">{status}</p>
                </div>
                <nav className="tabs" aria-label="Primary views">
                    {([
                        ['summary', 'Session Summary', 'Sum'],
                        ['combat', 'Combat', 'Dmg'],
                        ['loot', 'Loot', 'Loot'],
                        ['chats', 'Chats', 'Chat'],
                        ['navigation', 'Navigation', 'Nav'],
                        ['class-planning', 'Character Planning', 'Plan'],
                        ['setup', 'Setup', 'Set'],
                        ['diagnostics', 'Diagnostics', 'Diag'],
                    ] as Array<[Tab, string, string]>).map(([tab, label, shortLabel]) => (
                        <button className={`tab ${activeTab === tab ? 'active' : ''}`} onClick={() => setActiveTab(tab)} type="button" title={label} key={tab}>
                            <span className="tab-full-label">{label}</span>
                            <span className="tab-short-label">{shortLabel}</span>
                        </button>
                    ))}
                </nav>
            </aside>

            <div className="app-content">
                <header className="topbar">
                    <div>
                        <h2>{viewTitle}</h2>
                        <p className="status">{viewMessage}</p>
                    </div>
                    {activeTab === 'class-planning' && (
                        <div className="power-score-strip" aria-label="Class planning power scores">
                            <div className="power-score">
                                <span>Selected Loadout Power Score</span>
                                <strong>{plannerPowerScores.selected.toLocaleString()} / 1000</strong>
                            </div>
                            <div className="power-score">
                                <span>Total Character Power Score</span>
                                <strong>{plannerPowerScores.total.toLocaleString()} / 1000</strong>
                            </div>
                        </div>
                    )}
                </header>
                {!['setup', 'navigation', 'class-planning'].includes(activeTab) && activeLogPath && <p className="loaded-path">{activeLogPath}</p>}
                <main>
                    {activeTab === 'summary' && renderSessionSummary()}
                    {activeTab === 'combat' && renderCombat()}
                    {activeTab === 'loot' && renderLoot()}
                    {activeTab === 'chats' && renderChats()}
                    {activeTab === 'navigation' && renderNavigation()}
                    {activeTab === 'class-planning' && renderClassPlanning()}
                    {activeTab === 'setup' && renderSetup()}
                    {activeTab === 'diagnostics' && renderDiagnostics()}
                </main>
            </div>
        </div>
    );

    function plannerClassOptions(currentClass: PlannerClass) {
        const selectedElsewhere = new Set(plannerClasses.filter((className) => className !== currentClass));
        return PLANNER_CLASSES.filter((className) => className === currentClass || !selectedElsewhere.has(className));
    }

    function plannerPrimaryClassOptions(currentClass: PlannerClass) {
        const selectedElsewhere = new Set([secondaryClass, tertiaryClass]);
        return unlockedPrimaryClasses.filter((className) => className === currentClass || !selectedElsewhere.has(className));
    }

    function renderClassPlanning() {
        const selectedClassSet = new Set(plannerClasses);
        const plannerRows = PLANNER_ROWS.filter((row) => selectedClassSet.has(row.sourceClass));
        const abilityRows = plannerRows.filter((row) => row.kind === 'Ability');
        const skillRows = dedupePlannerSkills(plannerRows.filter((row) => row.kind === 'Skill'));
        const spellRows = dedupePlannerSpells(plannerRows.filter((row) => row.kind === 'Spell'));
        const skillAbilityRows = [...abilityRows, ...skillRows];
        const usableSkillAbilityRows = hideUnusableSkillAbilities ? skillAbilityRows.filter((row) => isPlannerRowUsable(row, selectedCharacterData)) : skillAbilityRows;
        const usableSpellRows = hideUnusableSpells ? spellRows.filter((row) => isPlannerRowUsable(row, selectedCharacterData)) : spellRows;
        const visibleSpellRows = hideOwnedSpells ? usableSpellRows.filter((row) => !selectedCharacterData.spellState[plannerSpellKey(row)]?.owned) : usableSpellRows;
        return (
            <section className="class-planning-panel">
                {renderClassProgressPanel()}
                <div className="planner-controls">
                    <label>
                        <span>Race</span>
                        <select value={plannerRace} onChange={(event) => setPlannerRace(event.target.value as PlannerRace)} disabled={unlockedRaces.length === 0}>
                            {unlockedRaces.length > 0
                                ? unlockedRaces.map((race) => <option value={race} key={race}>{race}</option>)
                                : <option value={plannerRace}>No races unlocked</option>}
                        </select>
                    </label>
                    <label>
                        <span>Deity</span>
                        <select value={plannerDeity} onChange={(event) => setPlannerDeity(event.target.value as PlannerDeity)} disabled={unlockedDeities.length === 0}>
                            {unlockedDeities.length > 0
                                ? unlockedDeities.map((deity) => <option value={deity} key={deity}>{deity}</option>)
                                : <option value={plannerDeity}>No deities unlocked</option>}
                        </select>
                    </label>
                    <label>
                        <span>Primary Class</span>
                        <select value={primaryClass} onChange={(event) => setPrimaryClass(event.target.value as PlannerClass)} disabled={plannerPrimaryClassOptions(primaryClass).length === 0}>
                            {plannerPrimaryClassOptions(primaryClass).length > 0
                                ? plannerPrimaryClassOptions(primaryClass).map((className) => <option value={className} key={className}>{className}</option>)
                                : <option value={primaryClass}>No primary classes unlocked</option>}
                        </select>
                    </label>
                    <label>
                        <span>Secondary Class</span>
                        <select value={secondaryClass} onChange={(event) => setSecondaryClass(event.target.value as PlannerClass)}>
                            {plannerClassOptions(secondaryClass).map((className) => <option value={className} key={className}>{className}</option>)}
                        </select>
                    </label>
                    <label>
                        <span>Tertiary Class</span>
                        <select value={tertiaryClass} onChange={(event) => setTertiaryClass(event.target.value as PlannerClass)}>
                            {plannerClassOptions(tertiaryClass).map((className) => <option value={className} key={className}>{className}</option>)}
                        </select>
                    </label>
                </div>
                <div className="planner-frame-grid">
                    {renderSpellFrame(visibleSpellRows)}
                    {renderSkillAbilityFrame(usableSkillAbilityRows)}
                </div>
            </section>
        );
    }

    function renderClassProgressPanel() {
        return (
            <div className="planner-unlocks-grid">
                <section className="class-progress-panel">
                    <div className="planner-frame-header">
                        <h2>Class Levels</h2>
                        <span>{selectedCharacterName || 'No character selected'}</span>
                    </div>
                    <div className="class-progress-grid" role="table" aria-label="Class Levels">
                        <div className="class-progress-row class-progress-head" role="row">
                            <span>Class</span>
                            <span>Primary</span>
                            <span>Level</span>
                        </div>
                        {PLANNER_CLASSES.map((className) => {
                            const progress = selectedCharacterData.classProgress[className];
                            return (
                                <div className="class-progress-row" role="row" key={className}>
                                    <span>{className}</span>
                                    <label className="owned-check" title={`Mark ${className} unlocked as primary`}>
                                        <input
                                            checked={progress.primary}
                                            disabled={!selectedCharacterName}
                                            onChange={(event) => updateClassProgress(className, { primary: event.target.checked })}
                                            type="checkbox"
                                        />
                                    </label>
                                    <select
                                        aria-label={`${className} level`}
                                        disabled={!selectedCharacterName}
                                        onChange={(event) => updateClassProgress(className, { level: Number(event.target.value) })}
                                        value={progress.level}
                                    >
                                        {PLANNER_LEVELS.map((level) => <option value={level} key={level}>{level}</option>)}
                                    </select>
                                </div>
                            );
                        })}
                    </div>
                </section>
                <section className="class-progress-panel">
                    <div className="planner-frame-header">
                        <h2>Races</h2>
                        <span>{unlockedRaces.length.toLocaleString()}</span>
                    </div>
                    <div className="unlock-list" role="table" aria-label="Race Unlocks">
                        <div className="unlock-row unlock-head" role="row">
                            <span>Race</span>
                            <span>Playable</span>
                        </div>
                        {PLANNER_RACES.map((race) => (
                            <div className="unlock-row" role="row" key={race}>
                                <span>{race}</span>
                                <label className="owned-check" title={`Mark ${race} playable`}>
                                    <input
                                        checked={selectedCharacterData.raceUnlocks[race]}
                                        disabled={!selectedCharacterName}
                                        onChange={(event) => updateRaceUnlock(race, event.target.checked)}
                                        type="checkbox"
                                    />
                                </label>
                            </div>
                        ))}
                    </div>
                </section>
                <section className="class-progress-panel">
                    <div className="planner-frame-header">
                        <h2>Deities</h2>
                        <span>{unlockedDeities.length.toLocaleString()}</span>
                    </div>
                    <div className="unlock-list" role="table" aria-label="Deity Unlocks">
                        <div className="unlock-row unlock-head" role="row">
                            <span>Deity</span>
                            <span>Unlocked</span>
                        </div>
                        {PLANNER_DEITIES.map((deity) => (
                            <div className="unlock-row" role="row" key={deity}>
                                <span>{deity}</span>
                                <label className="owned-check" title={`Mark ${deity} unlocked`}>
                                    <input
                                        checked={selectedCharacterData.deityUnlocks[deity]}
                                        disabled={!selectedCharacterName}
                                        onChange={(event) => updateDeityUnlock(deity, event.target.checked)}
                                        type="checkbox"
                                    />
                                </label>
                            </div>
                        ))}
                    </div>
                </section>
            </div>
        );
    }

    function renderSpellFrame(rows: PlannerSpellRow[]) {
        const sortedRows = sortPlannerRows(rows, spellSort);
        return (
            <section className="planner-frame spell-frame">
                <div className="planner-frame-header">
                    <h2>Spells</h2>
                    <label className="planner-filter">
                        <input checked={hideUnusableSpells} onChange={(event) => setHideUnusableSpells(event.target.checked)} type="checkbox" />
                        <span>Hide Unusable</span>
                    </label>
                    <label className="planner-filter">
                        <input checked={hideOwnedSpells} onChange={(event) => setHideOwnedSpells(event.target.checked)} type="checkbox" />
                        <span>Hide Owned</span>
                    </label>
                    <span>{sortedRows.length.toLocaleString()}</span>
                </div>
                <div className="planner-table" role="table" aria-label="Spells">
                    <div className="planner-row planner-head spell-row" role="row">
                        <span>Owned</span>
                        <span>+ Lvl</span>
                        {(['name', 'level', 'category', 'subcategory'] as PlannerSortKey[]).map((key) => (
                            <button className="sort-head" onClick={() => setSpellSort(nextPlannerSort(spellSort, key))} type="button" key={key}>
                                {plannerKeyLabel(key)} {plannerSortArrow(spellSort, key)}
                            </button>
                        ))}
                        <span>Class</span>
                    </div>
                    {sortedRows.length > 0 ? sortedRows.map((row) => {
                        const spellKey = plannerSpellKey(row);
                        const spellState = selectedCharacterData.spellState[spellKey] ?? { owned: false, bonusLevel: 0 };
                        return (
                            <div className="planner-row spell-row" role="row" key={row.id}>
                                <label className="owned-check" title={`Mark ${row.name} owned`}>
                                    <input
                                        checked={spellState.owned}
                                        onChange={(event) => updateSpellState(spellKey, { owned: event.target.checked })}
                                        type="checkbox"
                                    />
                                </label>
                                <select
                                    aria-label={`${row.name} bonus level`}
                                    className="spell-bonus-select"
                                    disabled={!spellState.owned}
                                    onChange={(event) => updateSpellState(spellKey, { bonusLevel: Number(event.target.value) })}
                                    value={spellState.bonusLevel}
                                >
                                    {SPELL_BONUS_LEVELS.map((level) => <option value={level} key={level}>{level}</option>)}
                                </select>
                                <span>{row.name}</span>
                                <span>{row.level}</span>
                                <span>{row.category || '-'}</span>
                                <span>{row.subcategory || '-'}</span>
                                <span>{row.sourceClasses.join(', ')}</span>
                            </div>
                        );
                    }) : <p className="empty compact-empty">No spells loaded for this class plan yet.</p>}
                </div>
            </section>
        );
    }

    function renderSkillAbilityFrame(rows: Array<PlannerRow | PlannerSkillRow>) {
        const sortedRows = sortPlannerRows(rows, abilitySort);
        return (
            <section className="planner-frame skill-ability-frame">
                <div className="planner-frame-header">
                    <h2>Skills &amp; Abilities</h2>
                    <label className="planner-filter">
                        <input checked={hideUnusableSkillAbilities} onChange={(event) => setHideUnusableSkillAbilities(event.target.checked)} type="checkbox" />
                        <span>Hide Unusable</span>
                    </label>
                    <span>{sortedRows.length.toLocaleString()}</span>
                </div>
                <div className="planner-table" role="table" aria-label="Skills and Abilities">
                    <div className="planner-row planner-head skill-ability-row" role="row">
                        <span>Type</span>
                        {(['name', 'level', 'category', 'subcategory'] as PlannerSortKey[]).map((key) => (
                            <button className="sort-head" onClick={() => setAbilitySort(nextPlannerSort(abilitySort, key))} type="button" key={key}>
                                {plannerKeyLabel(key)} {plannerSortArrow(abilitySort, key)}
                            </button>
                        ))}
                        <span>Class</span>
                    </div>
                    {sortedRows.length > 0 ? sortedRows.map((row) => (
                        <div className="planner-row skill-ability-row" role="row" key={row.id}>
                            <span>{row.kind}</span>
                            <span>{row.name}</span>
                            <span>{row.level > 0 ? row.level : '-'}</span>
                            <span>{row.category || '-'}</span>
                            <span>{row.subcategory || '-'}</span>
                            <span>{plannerRowClassNames(row)}</span>
                        </div>
                    )) : <p className="empty compact-empty">No skills or abilities loaded for this class plan yet.</p>}
                </div>
            </section>
        );
    }

    function renderNavigation() {
        const sortedZones = [...ZONES].sort((left, right) => left.name.localeCompare(right.name));
        const routeSet = new Set(routeZoneIds);
        const intermediateRoute = new Set(routeZoneIds.slice(1, -1));
        const routeSourceName = ZONE_BY_ID.get(routeInfo.sourceZoneId)?.name ?? routeInfo.sourceZoneId;
        const routeText = routeZoneNames.length > 0
            ? `${routeInfo.usingPortal ? `Portal route from ${routeSourceName}: ` : ''}${routeZoneNames.join(' -> ')}`
            : 'No route found with current map data.';
        const seenConnections = new Set<string>();
        const connectionEdges = ZONES.flatMap((zone) => getZoneConnections(zone, translocatorAvailable).map((nextId) => {
            const next = ZONE_BY_ID.get(nextId);
            if (!next) {
                return null;
            }
            const key = [zone.id, next.id].sort().join(':');
            if (seenConnections.has(key)) {
                return null;
            }
            seenConnections.add(key);
            return { from: zone, to: next, key };
        }).filter((edge): edge is { from: ZoneNode; to: ZoneNode; key: string } => !!edge));

        return (
            <section className="navigation-panel">
                <div className="navigation-controls">
                    <label>
                        <span>Current Zone</span>
                        <select value={currentZoneId} onChange={(event) => setCurrentZoneId(event.target.value)}>
                            {sortedZones.map((zone) => <option value={zone.id} key={zone.id}>{zone.name}</option>)}
                        </select>
                    </label>
                    <label>
                        <span>Destination Zone</span>
                        <select value={destinationZoneId} onChange={(event) => setDestinationZoneId(event.target.value)}>
                            {sortedZones.map((zone) => <option value={zone.id} key={zone.id}>{zone.name}</option>)}
                        </select>
                    </label>
                    <label className="navigation-check">
                        <input
                            checked={wizardPortalAvailable}
                            onChange={(event) => setWizardPortalAvailable(event.target.checked)}
                            type="checkbox"
                        />
                        <span>Wizard Portal Available</span>
                    </label>
                    <label className="navigation-check">
                        <input
                            checked={druidPortalAvailable}
                            onChange={(event) => setDruidPortalAvailable(event.target.checked)}
                            type="checkbox"
                        />
                        <span>Druid Portal Available</span>
                    </label>
                    <label className="navigation-check">
                        <input
                            checked={translocatorAvailable}
                            onChange={(event) => setTranslocatorAvailable(event.target.checked)}
                            type="checkbox"
                        />
                        <span>Use Freeport/Qeynos Translocator</span>
                    </label>
                </div>
                <div className="zone-map-shell" aria-label="Zone connection map">
                    <div className="portal-legend" aria-label="Portal marker legend">
                        <span><b className="portal-badge druid">D</b> Druid Portal</span>
                        <span><b className="portal-badge wizard">W</b> Wizard Portal</span>
                        <span><b className="portal-badge translocator">T</b> Translocator</span>
                    </div>
                    <div className="zone-region odus-region"><span>Odus</span></div>
                    <div className="zone-region antonica-region"><span>Antonica</span></div>
                    <div className="zone-region faydwer-region"><span>Faydwer</span></div>
                    <svg className="zone-connection-layer" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
                        {connectionEdges.map(({ from, to, key }) => {
                            const inRoute = routeZoneIds.some((id, index) => id === from.id && routeZoneIds[index + 1] === to.id)
                                || routeZoneIds.some((id, index) => id === to.id && routeZoneIds[index + 1] === from.id);
                            return (
                                <line
                                    className={`zone-connection ${inRoute ? 'active' : ''}`}
                                    key={key}
                                    x1={from.x}
                                    y1={from.y}
                                    x2={to.x}
                                    y2={to.y}
                                />
                            );
                        })}
                    </svg>
                    {ZONES.map((zone) => {
                        const classes = ['zone-marker'];
                        const hasPortal = Boolean(zone.druidPortal || zone.wizardPortal || zone.translocator);
                        const markerHeight = zone.height ?? 3.5;
                        if (zone.id === currentZoneId) classes.push('current');
                        if (zone.id === destinationZoneId) classes.push('destination');
                        if (intermediateRoute.has(zone.id)) classes.push('route');
                        if (routeSet.has(zone.id)) classes.push('in-route');
                        if (hasPortal) classes.push('has-portal');
                        return (
                            <button
                                aria-label={zone.name}
                                className={classes.join(' ')}
                                key={zone.id}
                                onClick={() => setDestinationZoneId(zone.id)}
                                style={{
                                    left: `${zone.x}%`,
                                    top: `${zone.y}%`,
                                    width: `${zone.width ?? 4.2}%`,
                                    height: `${hasPortal ? Math.max(markerHeight, 4.8) : markerHeight}%`,
                                }}
                                title={zone.name}
                                type="button"
                            >
                                <span className="zone-label">{zone.name}</span>
                                {hasPortal && (
                                    <span className="portal-badges" aria-label="Portal markers">
                                        {zone.druidPortal && <b className="portal-badge druid" title="Druid portal">D</b>}
                                        {zone.wizardPortal && <b className="portal-badge wizard" title="Wizard portal">W</b>}
                                        {zone.translocator && <b className="portal-badge translocator" title="Translocator">T</b>}
                                    </span>
                                )}
                            </button>
                        );
                    })}
                </div>
                <div className="route-readout">
                    <span>Route</span>
                    <strong>{routeText}</strong>
                </div>
            </section>
        );
    }

    function renderSessionSummary() {
        const synthetic = {
            id: -1,
            durationSeconds: Math.max(1, sessionSummary?.fightSeconds ?? 1),
            outgoingActors: sessionSummary?.outgoingActors ?? [],
            incomingDamage: sessionSummary?.incomingDamage ?? 0,
            incomingDps: sessionSummary?.incomingDps ?? 0,
            incomingActors: sessionSummary?.incomingActors ?? [],
            incomingTargets: sessionSummary?.incomingTargets ?? [],
            healingActors: sessionSummary?.healingActors ?? [],
            healingTargets: sessionSummary?.healingTargets ?? [],
        } as main.EncounterSummary;
        return (
            <section className="session-panel">
                <div className="section-header panel-toolbar">
                    <span />
                    <div className="actions">
                        <button className="btn" disabled={!activeLogPath || overlayLaunching} onClick={openSessionDPSOverlay} type="button">
                            {overlayLaunching ? 'Opening Overlay...' : 'Pop Out DPS'}
                        </button>
                        <button className="btn" disabled={!liveStatus?.running || sessionRestarting} onClick={restartLiveSession} type="button">
                            {sessionRestarting ? 'Restarting...' : 'Restart Session'}
                        </button>
                        <button className="btn" onClick={() => refreshSessionSummary()} type="button">Refresh Summary</button>
                    </div>
                </div>
                {renderSessionMilestones()}
                <div className="actor-damage-list session-aggregate-list">
                    {renderAggregateSection(synthetic, 'session-outgoing', 'Outgoing Damage', sessionSummary?.friendlyDamage ?? 0, sessionSummary?.friendlyDps ?? 0, 'Actor', 'Dmg', 'DPS', synthetic.outgoingActors ?? [], 'No friendly damage found for this session.')}
                    {renderIncomingDamage(synthetic)}
                    {renderAggregateSection(synthetic, 'session-outgoing-healing', 'Outgoing Healing', sessionSummary?.friendlyHealing ?? 0, sessionSummary?.friendlyHps ?? 0, 'Actor', 'Healing', 'HPS', synthetic.healingActors ?? [], 'No outgoing healing found for this session.', false, 'Casts', 'L/C')}
                    {renderHealingTargetsSection(synthetic, 'session-incoming-healing', sessionSummary?.friendlyHealing ?? 0, sessionSummary?.friendlyHps ?? 0)}
                </div>
            </section>
        );
    }

    function renderSessionMilestones() {
        const milestones = sessionSummary?.milestones;
        const biggestCrit = milestones?.biggestCrit;
        const bestFight = milestones?.bestFightDps;
        return (
            <section className="milestone-panel">
                <div className="milestone-header">
                    <h2>Session Milestones</h2>
                    <span>Session Journal</span>
                </div>
                <div className="milestone-stats">
                    <Stat label="Experience Gained" value={`${(sessionSummary?.experiencePercent ?? 0).toFixed(2)}%`} />
                    <Stat label="AA Points" value={(sessionSummary?.aaPoints ?? 0).toLocaleString()} />
                    <Stat label="Exp % / Hr" value={`${(sessionSummary?.experiencePerHour ?? 0).toFixed(2)}%`} />
                    <Stat label="Currency" value={sessionSummary?.currency || '0 cp'} />
                    <Stat label="Average DPS" value={(sessionSummary?.friendlyDps ?? 0).toFixed(1)} />
                    <Stat label="Fight Time" value={formatDuration(sessionSummary?.fightSeconds ?? 0)} />
                    <Stat label="Session Span" value={formatDuration(sessionSummary?.durationSeconds ?? 0)} />
                    <Stat label="Levels Gained" value={formatLevelMilestone(milestones?.levelGains ?? 0, milestones?.highestLevel ?? '')} />
                    <Stat label="Deaths" value={(milestones?.deaths ?? 0).toLocaleString()} />
                    <Stat label="Zones Visited" value={(milestones?.zonesVisited?.length ?? 0).toLocaleString()} />
                    <Stat label="Named Kills" value={totalMilestoneCount(milestones?.namedMobsKilled ?? []).toLocaleString()} />
                    <Stat label="Total Item Drops" value={(milestones?.totalItemDrops ?? 0).toLocaleString()} />
                </div>
                <div className="milestone-grid">
                    {renderMilestoneList('Most Recent Zones Visited', milestones?.zonesVisited ?? [], 'No zone changes found.', 6)}
                    {renderMilestoneList('Most Recent Named Kills', milestones?.namedMobsKilled ?? [], 'No named kills detected.', 6)}
                    {renderMilestoneList('Top 6 Kills by NPC', milestones?.killsByNpc ?? [], 'No kill messages found.', 6)}
                    <div className="milestone-card">
                        <h3>Biggest Crit</h3>
                        {biggestCrit ? (
                            <div className="milestone-detail">
                                <strong>{biggestCrit.amount.toLocaleString()} by {biggestCrit.actor || 'Unknown'}</strong>
                                <span>{biggestCrit.source}{biggestCrit.target ? ` -> ${biggestCrit.target}` : ''}</span>
                                <span>{biggestCrit.time}</span>
                            </div>
                        ) : <p className="empty compact-empty">No critical hits found.</p>}
                    </div>
                    <div className="milestone-card">
                        <h3>Best Fight DPS</h3>
                        {bestFight ? (
                            <div className="milestone-detail">
                                <strong>{bestFight.dps.toFixed(1)} dps vs {bestFight.primaryTarget || 'Unknown target'}</strong>
                                <span>{bestFight.damage.toLocaleString()} damage over {formatDuration(bestFight.durationSeconds ?? 0)}</span>
                                <span>{bestFight.startTime}</span>
                            </div>
                        ) : <p className="empty compact-empty">No damage fights found.</p>}
                    </div>
                </div>
            </section>
        );
    }

    function renderMilestoneList(title: string, rows: main.MilestoneCount[], empty: string, limit = 10) {
        const visibleRows = rows.slice(0, limit);
        return (
            <div className="milestone-card">
                <h3>{title}</h3>
                {visibleRows.length > 0 ? (
                    <div className="milestone-list">
                        {visibleRows.map((row) => (
                            <div className="milestone-row" key={`${title}:${row.name}`}>
                                <span>{row.name}</span>
                                <strong>{row.count.toLocaleString()}</strong>
                            </div>
                        ))}
                    </div>
                ) : <p className="empty compact-empty">{empty}</p>}
            </div>
        );
    }

    function renderCombat() {
        return (
            <section className="combat-panel">
                <div className="section-header panel-toolbar">
                    <span />
                    <button className="btn" onClick={() => refreshCombatEncounters()} type="button">Refresh Encounters</button>
                </div>
                <div className="timeline-legend" aria-label="Encounter timeline legend">
                    <span><i className="legend-swatch outgoing" />Outgoing damage</span>
                    <span><i className="legend-swatch incoming" />Incoming damage</span>
                    <span><i className="legend-swatch healing" />Healing</span>
                    <span><i className="legend-line rolling" />5s DPS</span>
                    <span><i className="legend-marker cast" />Cast</span>
                    <span><i className="legend-marker resist" />Resist</span>
                    <span><i className="legend-marker interrupt" />Interrupt</span>
                </div>
                {encounters.length > 0 ? (
                    <div className="encounter-list">
                        {encounters.map((encounter) => {
                            const expanded = !!expandedEncounters[encounter.id];
                            return (
                                <section className="encounter" key={encounter.id}>
                                    <button className="encounter-summary" onClick={() => setExpandedEncounters((current) => ({ ...current, [encounter.id]: !current[encounter.id] }))} type="button">
                                        <span>{expanded ? 'v' : '>'}</span>
                                        <strong>{encounter.startTime || `Fight ${encounter.id}`}</strong>
                                        <span>{encounter.primaryTarget || 'Unknown target'}</span>
                                        <span>{(encounter.totalDamage ?? 0).toLocaleString()} dmg</span>
                                        <span>{(encounter.outgoingDps ?? 0).toFixed(1)} dps</span>
                                        <span>{encounter.durationSeconds}s</span>
                                    </button>
                                    {expanded && (
                                        <div className="actor-damage-list">
                                            {renderAggregateSection(encounter, `${encounter.id}:outgoing`, 'Outgoing Damage', encounter.outgoingDamage ?? 0, encounter.outgoingDps ?? 0, 'Actor', 'Dmg', 'DPS', encounter.outgoingActors ?? [], 'No player or pet damage found for this fight.')}
                                            {renderIncomingDamage(encounter)}
                                            {renderAggregateSection(encounter, `${encounter.id}:outgoing-healing`, 'Outgoing Healing', encounter.outgoingHealing ?? 0, encounter.outgoingHps ?? 0, 'Actor', 'Healing', 'HPS', encounter.healingActors ?? [], 'No outgoing healing found for this fight.', false, 'Casts', 'L/C')}
                                            {renderHealingTargetsSection(encounter, `${encounter.id}:incoming-healing`, encounter.incomingHealing ?? 0, encounter.incomingHps ?? 0)}
                                            {renderEncounterTimeline(encounter)}
                                        </div>
                                    )}
                                </section>
                            );
                        })}
                    </div>
                ) : <p className="empty">No encounters to display.</p>}
            </section>
        );
    }

    function renderLoot() {
        const historical = lootView === 'historical_named';
        const byNPC = historical || lootMode === 'npc';
        const sourceRows = historical ? historicalNamedLoot : byNPC ? lootSummary?.byNpc ?? [] : lootSummary?.byItem ?? [];
        const query = lootSearch.trim().toLocaleLowerCase();
        const rows = sortLootRows(filterLootRows(sourceRows, byNPC, query), byNPC, lootSort);
        const visibleDrops = rows.reduce((total, row: any) => total + (row.totalDrops ?? 0), 0);
        return (
            <section className="loot-panel">
                <div className="section-header panel-toolbar">
                    <label className="loot-search-control">
                        <span>Search item or NPC</span>
                        <input
                            aria-label="Search loot by item or NPC"
                            onChange={(event) => setLootSearch(event.target.value)}
                            placeholder="Try mote or blue diamond"
                            type="search"
                            value={lootSearch}
                        />
                        <small>{rows.length.toLocaleString()} group{rows.length === 1 ? '' : 's'} · {visibleDrops.toLocaleString()} drop{visibleDrops === 1 ? '' : 's'} shown</small>
                    </label>
                    <div className="actions">
                        {lootSearch && <button className="btn" onClick={() => setLootSearch('')} type="button">Clear Search</button>}
                        <button className="btn" onClick={() => historical ? refreshHistoricalNamedLoot() : refreshLootSummary()} type="button">Refresh Loot</button>
                    </div>
                </div>
                <div className="segmented" role="tablist" aria-label="Loot history scope">
                    <button className={lootView === 'session' ? 'active' : ''} onClick={() => setLootView('session')} type="button">This Session</button>
                    <button className={lootView === 'historical_named' ? 'active' : ''} onClick={() => setLootView('historical_named')} type="button">Historical Named</button>
                </div>
                {!historical && <section className="stats compact loot-stats">
                    <Stat label="Currency This Session" value={lootSummary?.currency ?? '0 cp'} />
                    <Stat label="Currency Events" value={(lootSummary?.currencyEvents ?? 0).toLocaleString()} />
                    <Stat label="Total Drops" value={(lootSummary?.totalDrops ?? 0).toLocaleString()} />
                    <Stat label="Unique Items" value={(lootSummary?.uniqueItems ?? 0).toLocaleString()} />
                </section>}
                {!historical && <div className="segmented" role="tablist" aria-label="Loot view mode">
                    <button className={lootMode === 'npc' ? 'active' : ''} onClick={() => setLootMode('npc')} type="button">By NPC</button>
                    <button className={lootMode === 'item' ? 'active' : ''} onClick={() => setLootMode('item')} type="button">By Item</button>
                </div>}
                <div className="loot-list">
                    <div className="loot-summary-row loot-head">
                        <button className="sort-head" onClick={() => setLootSort(nextLootSort(lootSort, 'name'))} type="button">{byNPC ? 'NPC' : 'Item'} {lootSortArrow(lootSort, 'name')}</button>
                        <button className="sort-head" onClick={() => setLootSort(nextLootSort(lootSort, 'drops'))} type="button">Drops {lootSortArrow(lootSort, 'drops')}</button>
                        <button className="sort-head" onClick={() => setLootSort(nextLootSort(lootSort, 'related'))} type="button">{byNPC ? 'Items' : 'NPCs'} {lootSortArrow(lootSort, 'related')}</button>
                    </div>
                    {rows.length === 0
                        ? <p className="empty compact-empty">{query ? `No loot matches "${lootSearch.trim()}".` : historical ? 'No historical named loot recorded.' : 'No corpse loot found.'}</p>
                        : rows.map((row: any) => renderLootRow(row, historical, !!query))}
                </div>
            </section>
        );
    }

    function renderChats() {
        return (
            <section className="chat-panel">
                <div className="section-header panel-toolbar">
                    <span />
                    <button className="btn" onClick={() => refreshChatSummary()} type="button">Refresh Chats</button>
                </div>
                <section className="stats compact chat-stats">
                    <Stat label="Total Messages" value={(chatSummary?.totalMessages ?? 0).toLocaleString()} />
                    <Stat label="Sources" value={(chatSummary?.sources?.length ?? 0).toLocaleString()} />
                </section>
                <div className="chat-list">
                    <div className="chat-summary-row chat-head">
                        <span>Source</span>
                        <span>Kind</span>
                        <span>Messages</span>
                    </div>
                    {(chatSummary?.sources ?? []).length === 0 ? <p className="empty compact-empty">No chat messages found.</p> : chatSummary?.sources?.map((group) => {
                        const key = `chat:${group.name}`;
                        const expanded = !!expandedChats[key];
                        return (
                            <section className="chat-group" key={group.name}>
                                <button className="chat-summary-row" onClick={() => setExpandedChats((current) => ({ ...current, [key]: !current[key] }))} type="button">
                                    <span><span className="chevron">{expanded ? 'v' : '>'}</span>{group.name}</span>
                                    <span>{group.kind}</span>
                                    <span>{group.count.toLocaleString()}</span>
                                </button>
                                {expanded && (
                                    <div className="chat-scrollbox">
                                        {(group.messages ?? []).map((message, idx) => (
                                            <div className="chat-line" key={`${group.name}:${idx}:${message.time}`}>
                                                <span className="chat-time">{message.time}</span>
                                                <span className="chat-speaker">{message.actor || 'Unknown'}</span>
                                                <span className="chat-text">{message.message || message.rawLine}</span>
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </section>
                        );
                    })}
                </div>
            </section>
        );
    }

    function renderSetup() {
        return (
            <section className="setup-grid">
                <section className="setup-card">
                    <div className="section-header">
                        <div>
                            <h2>Game Directory</h2>
                            <p className="status">{gameDirectoryMessage}</p>
                        </div>
                        <button className="btn" onClick={chooseGameDirectory} type="button">Select Directory</button>
                    </div>
                    <div className="setup-fields">
                        <label>
                            <span>Base Directory</span>
                            <input value={gameDirectory} readOnly />
                        </label>
                        <label>
                            <span>Logs Directory</span>
                            <input value={gameLogDirectory} readOnly />
                        </label>
                        <label>
                            <span>Select Character Name</span>
                            <select value={selectedCharacterName} onChange={(event) => setSelectedCharacterName(event.target.value)} disabled={characterOptions.length === 0}>
                                {characterOptions.length > 0
                                    ? characterOptions.map((option) => <option value={option.name} key={option.name}>{option.name}</option>)
                                    : <option value="">No characters found</option>}
                            </select>
                        </label>
                        <button className="btn setup-reset-btn" disabled={!selectedCharacterName} onClick={resetSelectedCharacterData} type="button">
                            Reset Character Data in App
                        </button>
                    </div>
                    {selectedCharacterName && (
                        <p className="loaded-path">
                            Most recent {selectedCharacterName} log: {characterOptions.find((option) => option.name === selectedCharacterName)?.lastLogPath ?? ''}
                        </p>
                    )}
                    {spellbookMessage && <p className="loaded-path">{spellbookMessage}</p>}
                </section>
                <section className="setup-card">
                    <div className="section-header">
                        <div>
                            <h2>Live Log</h2>
                            <p className="status">{liveMessage}</p>
                        </div>
                        <div className="actions">
                            <button className="btn" onClick={createNewLog} type="button">New Log</button>
                            <button className="btn" onClick={startLiveTail} disabled={liveStatus?.running} type="button">Start Tail</button>
                            <button className="btn" onClick={stopLiveTail} disabled={!liveStatus?.running} type="button">Stop</button>
                        </div>
                    </div>
                    <LogPicker listing={liveListing} message={livePickerMessage} selectedPath={liveStatus?.logPath ?? ''} onOpenDirectory={(path) => loadLogDirectory('live', path)} onSelectFile={selectLivePath} />
                    {liveStatus?.deadLetterPath && <p className="loaded-path">{liveStatus.deadLetterPath}</p>}
                </section>
                <section className="setup-card">
                    <div className="section-header">
                        <div>
                            <h2>Archive Log</h2>
                            <p className="status">{status}</p>
                        </div>
                        <button className="btn" onClick={loadSelectedArchive} disabled={!pendingArchivePath} type="button">Load Archive</button>
                    </div>
                    <LogPicker listing={archiveListing} message={archivePickerMessage} selectedPath={pendingArchivePath || logFile} onOpenDirectory={(path) => { setPendingArchivePath(''); loadLogDirectory('archive', path); }} onSelectFile={(path) => { setPendingArchivePath(path); setArchivePickerMessage('Archive selected. Press Load Archive to analyze it.'); }} />
                    {logFile && pendingArchivePath && pendingArchivePath !== logFile && <p className="loaded-path">Loaded archive: {logFile}</p>}
                </section>
                <section className="setup-card">
                    <div className="section-header">
                        <div>
                            <h2>Entity Seeds</h2>
                            <p className="status">{seedMessage}</p>
                        </div>
                        <button className="btn" onClick={importEntitySeeds} type="button">Update Seeds</button>
                    </div>
                    <p className="loaded-path">data/entities/npcs.txt and data/entities/petnames.txt</p>
                </section>
            </section>
        );
    }

    function renderDiagnostics() {
        const liveParsed = liveStatus?.parsedLines ?? 0;
        const liveUnknown = liveStatus?.unknownLines ?? 0;
        const liveCoverage = liveTotal > 0 ? ((liveParsed / liveTotal) * 100).toFixed(4) : '0.0000';
        return (
            <>
                <section className="live-panel">
                    <section className="stats compact">
                        <Stat label="Live Lines" value={liveTotal.toLocaleString()} />
                        <Stat label="Parsed" value={liveParsed.toLocaleString()} />
                        <Stat label="Unknown" value={liveUnknown.toLocaleString()} />
                        <Stat label="Coverage" value={`${liveCoverage}%`} />
                        <Stat label="Actors Found" value={visibleActorEntities.length.toLocaleString()} />
                        <Stat label="Targets Found" value={visibleTargetEntities.length.toLocaleString()} />
                    </section>
                    {liveStatus?.lastError && <p className="error">{liveStatus.lastError}</p>}
                    <section className="entity-lists">
                        {renderEntityPanel('Actors Found', visibleActorEntities, selectedActor, setSelectedActor, actorSort, setActorSort)}
                        {renderEntityPanel('Targets Found', visibleTargetEntities, selectedTarget, setSelectedTarget, targetSort, setTargetSort)}
                    </section>
                    <section className="unknowns">
                        <div className="section-header tight">
                            <div>
                                <h2>Dead Letter Tail</h2>
                                {liveStatus?.deadLetterPath && <p className="loaded-path">{liveStatus.deadLetterPath}</p>}
                            </div>
                            <button className="btn" onClick={refreshDeadLetter}>Refresh</button>
                        </div>
                        {deadLetterLines.length > 0 ? (
                            <div className="unknown-list live-list">
                                {deadLetterLines.map((line, idx) => <div className="unknown-line" key={`${idx}-${line}`}><code>{line}</code></div>)}
                            </div>
                        ) : <p className="empty">No live unknowns yet.</p>}
                    </section>
                </section>
                {summary && (
                    <>
                        <section className="meta">
                            <span>{summary.parserVersion ?? 'unknown'}</span>
                            <span>Check: {summary.parserSelfCheck ?? 'unknown'}</span>
                        </section>
                        <section className="stats">
                            <Stat label="Total Lines" value={summary.lineCount.toLocaleString()} />
                            <Stat label="Parsed" value={parsedLines.toLocaleString()} />
                            <Stat label="Unknown" value={summary.unknownLines.toLocaleString()} />
                            <Stat label="Coverage" value={`${coverage}%`} />
                            <Stat label="Actors Found" value={(summary.actorsFound ?? 0).toLocaleString()} />
                            <Stat label="Targets Found" value={(summary.targetsFound ?? 0).toLocaleString()} />
                        </section>
                    </>
                )}
            </>
        );
    }

    function renderEncounterTimeline(encounter: main.EncounterSummary) {
        const key = `${encounter.id}:timeline`;
        const expanded = !!expandedRows[key];
        const buckets = expanded ? buildTimelineBuckets(encounter) : [];
        const maxDamage = buckets.reduce((max, bucket) => Math.max(max, bucket.outgoing, bucket.incoming, bucket.healing, bucket.rollingDps), 1);
        const widthStep = buckets.length > 0 ? 100 / buckets.length : 100;
        const pointDenominator = Math.max(1, buckets.length - 1);
        const rollingPoints = buckets
            .map((bucket, idx) => `${(idx / pointDenominator) * 100},${34 - (bucket.rollingDps / maxDamage) * 26}`)
            .join(' ');
        const peakRolling = buckets.reduce((max, bucket) => Math.max(max, bucket.rollingDps), 0);
        return (
            <>
                <button className="actor-damage-row actor-damage-button timeline-summary" onClick={() => toggle(key)} type="button">
                    <span><span className="chevron">{expanded ? 'v' : '>'}</span>Encounter Timeline</span>
                    <span>{peakRolling.toFixed(1)} peak</span>
                    <span>5s DPS</span>
                </button>
                {expanded && (
                    <div className="timeline-panel">
                        {buckets.length > 0 ? (
                            <>
                                <svg className="timeline-chart" viewBox="0 0 100 42" preserveAspectRatio="none" role="img" aria-label="Encounter timeline graph">
                                    <line className="timeline-baseline" x1="0" x2="100" y1="34" y2="34" />
                                    {buckets.map((bucket, idx) => {
                                        const x = idx * widthStep;
                                        const barWidth = Math.max(0.15, widthStep * 0.72);
                                        const outgoingHeight = (bucket.outgoing / maxDamage) * 24;
                                        const incomingHeight = (bucket.incoming / maxDamage) * 24;
                                        const healingHeight = (bucket.healing / maxDamage) * 24;
                                        return (
                                            <g key={`${encounter.id}:bucket:${bucket.second}`}>
                                                {bucket.outgoing > 0 && <rect className="timeline-bar outgoing" x={x} y={34 - outgoingHeight} width={barWidth} height={outgoingHeight} />}
                                                {bucket.incoming > 0 && <rect className="timeline-bar incoming" x={x + barWidth * 0.22} y={34 - incomingHeight} width={barWidth} height={incomingHeight} />}
                                                {bucket.healing > 0 && <rect className="timeline-bar healing" x={x + barWidth * 0.44} y={34 - healingHeight} width={barWidth} height={healingHeight} />}
                                                {bucket.casts > 0 && <line className="timeline-tick cast" x1={x + barWidth / 2} x2={x + barWidth / 2} y1="4" y2="9" />}
                                                {bucket.resists > 0 && <line className="timeline-tick resist" x1={x + barWidth / 2} x2={x + barWidth / 2} y1="10" y2="15" />}
                                                {bucket.interrupts > 0 && <line className="timeline-tick interrupt" x1={x + barWidth / 2} x2={x + barWidth / 2} y1="16" y2="21" />}
                                            </g>
                                        );
                                    })}
                                    {rollingPoints && <polyline className="timeline-rolling-line" points={rollingPoints} />}
                                </svg>
                                <div className="timeline-axis">
                                    <span>{encounter.startTime || 'Start'}</span>
                                    <span>{formatDuration(encounter.durationSeconds ?? 0)}</span>
                                    <span>{encounter.endTime || 'End'}</span>
                                </div>
                            </>
                        ) : <p className="empty compact-empty">No timestamped combat events for this timeline.</p>}
                    </div>
                )}
            </>
        );
    }

    function renderAggregateSection(encounter: main.EncounterSummary, key: string, label: string, amount: number, rate: number, head: string, amountLabel: string, rateLabel: string, actors: main.EncounterActorTotal[], empty: string, includeTargetPivot = true, attemptedLabel = 'Attempted', accuracyLabel = 'Accuracy') {
        const expanded = !!expandedRows[key];
        const summaryClasses = ['actor-damage-row', 'actor-damage-button', 'outgoing-summary'];
        if (amountLabel === 'Healing') {
            summaryClasses.push('healing-summary');
        }
        return (
            <>
                <button className={summaryClasses.join(' ')} onClick={() => toggle(key)} type="button">
                    <span><span className="chevron">{expanded ? 'v' : '>'}</span>{label}</span>
                    <span>{amount.toLocaleString()}</span>
                    <span>{rate.toFixed(1)}</span>
                </button>
                {expanded && (
                    <div className="outgoing-list">
                        <div className="actor-damage-row actor-damage-head">
                            <span>{head}</span>
                            <span>{amountLabel}</span>
                            <span>{rateLabel}</span>
                        </div>
                        {actors.length > 0 ? actors.map((actor) => renderActor(encounter, key, actor, amountLabel, rateLabel, includeTargetPivot, attemptedLabel, accuracyLabel)) : <p className="empty compact-empty">{empty}</p>}
                    </div>
                )}
            </>
        );
    }

    function renderActor(encounter: main.EncounterSummary, prefix: string, actor: main.EncounterActorTotal, amountLabel: string, rateLabel: string, includeTargetPivot: boolean, attemptedLabel: string, accuracyLabel: string) {
        const key = `${prefix}:${actor.actor}`;
        const expanded = !!expandedRows[key];
        const targetKey = `${key}:targets`;
        return (
            <div className="actor-breakdown" key={key}>
                <button className="actor-damage-row actor-damage-button" onClick={() => toggle(key)} type="button">
                    <span><span className="chevron">{expanded ? 'v' : '>'}</span>{actor.actor}</span>
                    <span>{actor.damage.toLocaleString()}</span>
                    <span>{actor.dps.toFixed(1)}</span>
                </button>
                {expanded && (
                    <>
                        {renderSources(`${prefix}:${actor.actor}`, actor.sources ?? [], amountLabel, rateLabel, attemptedLabel, accuracyLabel)}
                        {includeTargetPivot && (
                            <div className="outgoing-target-pivot">
                                <button className="actor-damage-row actor-damage-button outgoing-target-summary" onClick={() => toggle(targetKey)} type="button">
                                    <span><span className="chevron">{expandedRows[targetKey] ? 'v' : '>'}</span>By Target</span>
                                    <span>{actor.damage.toLocaleString()}</span>
                                    <span>{actor.dps.toFixed(1)}</span>
                                </button>
                                {expandedRows[targetKey] && renderOutgoingTargets(encounter, actor, `${prefix}:${actor.actor}`)}
                            </div>
                        )}
                    </>
                )}
            </div>
        );
    }

    function renderSources(prefix: string, sources: main.EncounterDamageSource[], amountLabel = 'Dmg', rateLabel = 'DPS', attemptedLabel = 'Attempted', accuracyLabel = 'Accuracy') {
        return (
            <div className="source-list">
                <div className="source-row source-head">
                    <span>Source</span><span>Landed</span><span>{attemptedLabel}</span><span>{accuracyLabel}</span><span>Crit</span><span>{amountLabel}</span><span>{rateLabel}</span>
                </div>
                {sources.length > 0 ? sources.map((source) => {
                    const key = `${prefix}:${source.name}`;
                    return (
                        <div className="source-breakdown" key={key}>
                            <button className="source-row source-button" onClick={() => toggle(key)} type="button">
                                <span><span className="chevron">{expandedRows[key] ? 'v' : '>'}</span>{source.name}</span>
                                <span>{source.hasAccuracy ? source.landed.toLocaleString() : '-'}</span>
                                <span>{source.hasAccuracy ? source.attempted.toLocaleString() : '-'}</span>
                                <span>{source.hasAccuracy && source.attempted > 0 ? `${source.accuracy.toFixed(0)}%` : '-'}</span>
                                <span>{source.hasCritRate ? `${source.critRate.toFixed(0)}%` : '-'}</span>
                                <span>{source.damage.toLocaleString()}</span>
                                <span>{source.dps.toFixed(1)}</span>
                            </button>
                            {expandedRows[key] && renderInstances(source.instances ?? [], key)}
                        </div>
                    );
                }) : <p className="empty compact-empty">No source breakdown.</p>}
            </div>
        );
    }

    function renderIncomingDamage(encounter: main.EncounterSummary) {
        const key = `${encounter.id}:incoming`;
        const expanded = !!expandedRows[key];
        return (
            <>
                <button className="actor-damage-row actor-damage-button incoming-summary" onClick={() => toggle(key)} type="button">
                    <span><span className="chevron">{expanded ? 'v' : '>'}</span>Incoming Damage</span>
                    <span>{(encounter.incomingDamage ?? 0).toLocaleString()}</span>
                    <span>{(encounter.incomingDps ?? 0).toFixed(1)}</span>
                </button>
                {expanded && (
                    <div className="incoming-list">
                        <div className="actor-damage-row actor-damage-head"><span>Target</span><span>Dmg</span><span>DPS</span></div>
                        {(encounter.incomingTargets ?? []).length > 0 ? encounter.incomingTargets.map((target) => {
                            const targetKey = `${key}:${target.target}`;
                            return (
                                <div className="incoming-target" key={targetKey}>
                                    <button className="actor-damage-row actor-damage-button incoming-target-row" onClick={() => toggle(targetKey)} type="button">
                                        <span><span className="chevron">{expandedRows[targetKey] ? 'v' : '>'}</span>{target.target || 'Unknown target'}</span>
                                        <span>{target.damage.toLocaleString()}</span>
                                        <span>{target.dps.toFixed(1)}</span>
                                    </button>
                                    {expandedRows[targetKey] && <div className="incoming-target-actors">{(target.actors ?? []).map((actor) => renderActor(encounter, targetKey, actor, 'Dmg', 'DPS', false, 'Attempted', 'Accuracy'))}</div>}
                                </div>
                            );
                        }) : <p className="empty compact-empty">No incoming damage found for this fight.</p>}
                    </div>
                )}
            </>
        );
    }

    function renderHealingTargetsSection(encounter: main.EncounterSummary, key: string, amount: number, rate: number) {
        const expanded = !!expandedRows[key];
        return (
            <>
                <button className="actor-damage-row actor-damage-button incoming-summary healing-summary" onClick={() => toggle(key)} type="button">
                    <span><span className="chevron">{expanded ? 'v' : '>'}</span>Incoming Healing</span>
                    <span>{amount.toLocaleString()}</span>
                    <span>{rate.toFixed(1)}</span>
                </button>
                {expanded && (
                    <div className="incoming-list">
                        <div className="actor-damage-row actor-damage-head"><span>Target</span><span>Healing</span><span>HPS</span></div>
                        {(encounter.healingTargets ?? []).length > 0 ? encounter.healingTargets.map((target) => {
                            const targetKey = `${key}:${target.target}`;
                            const sources = mergeTargetSources(target.actors ?? [], encounter.durationSeconds ?? 1);
                            return (
                                <div className="incoming-target" key={targetKey}>
                                    <button className="actor-damage-row actor-damage-button incoming-target-row" onClick={() => toggle(targetKey)} type="button">
                                        <span><span className="chevron">{expandedRows[targetKey] ? 'v' : '>'}</span>{target.target || 'Unknown target'}</span>
                                        <span>{target.damage.toLocaleString()}</span>
                                        <span>{target.dps.toFixed(1)}</span>
                                    </button>
                                    {expandedRows[targetKey] && renderSources(targetKey, sources as any, 'Healing', 'HPS', 'Casts', 'L/C')}
                                </div>
                            );
                        }) : <p className="empty compact-empty">No incoming healing found.</p>}
                    </div>
                )}
            </>
        );
    }

    function renderOutgoingTargets(encounter: main.EncounterSummary, actor: main.EncounterActorTotal, prefix: string) {
        const targets = buildTargetBreakdown(actor, encounter.durationSeconds ?? 1);
        if (targets.length === 0) return <p className="empty compact-empty">No target breakdown for this actor.</p>;
        return (
            <div className="target-source-list">
                <div className="actor-damage-row actor-damage-head"><span>Target</span><span>Dmg</span><span>DPS</span></div>
                {targets.map((target) => {
                    const key = `${prefix}:target:${target.target}`;
                    return (
                        <div className="outgoing-target" key={key}>
                            <button className="actor-damage-row actor-damage-button outgoing-target-row" onClick={() => toggle(key)} type="button">
                                <span><span className="chevron">{expandedRows[key] ? 'v' : '>'}</span>{target.target}</span>
                                <span>{target.damage.toLocaleString()}</span>
                                <span>{target.dps.toFixed(1)}</span>
                            </button>
                            {expandedRows[key] && <div className="target-source-nest">{renderSources(key, target.sources as any)}</div>}
                        </div>
                    );
                })}
            </div>
        );
    }

    function renderInstances(instances: main.EncounterSourceInstance[], key: string) {
        return (
            <div className="instance-list">
                <div className="instance-row instance-head"><span>Time</span><span>Target</span><span>Event</span><span>Amt</span></div>
                {instances.length > 0 ? instances.map((instance, idx) => (
                    <div className="instance-row" key={`${key}:${idx}:${instance.time}`}>
                        <span>{instance.time}</span>
                        <span>{instance.target || 'Unknown target'}</span>
                        <span>{instance.detail || instance.eventType || 'event'}</span>
                        <span>{instance.amount > 0 ? instance.amount.toLocaleString() : '-'}</span>
                    </div>
                )) : <p className="empty compact-empty">No instances for this source.</p>}
            </div>
        );
    }

    function renderLootRow(row: any, historical = false, forceExpanded = false) {
        const byNPC = historical || lootMode === 'npc';
        const key = historical ? `historical-npc:${row.npc}` : byNPC ? `npc:${row.npc}` : `item:${row.item}`;
        const expanded = forceExpanded || !!expandedLoot[key];
        const label = byNPC ? row.npc : row.item;
        const detailRows = sortLootDetailRows(byNPC ? row.items ?? [] : row.npcs ?? [], lootDetailSort);
        return (
            <section className="loot-row" key={key}>
                <button className="loot-summary-row" onClick={() => setExpandedLoot((current) => ({ ...current, [key]: !current[key] }))} type="button">
                    <span><span className="chevron">{expanded ? 'v' : '>'}</span>{label}{byNPC && row.classification === 'named_npc' ? ' [Named NPC]' : ''}</span>
                    <span>{row.totalDrops.toLocaleString()}</span>
                    <span>{(byNPC ? row.itemTypes : row.npcCount).toLocaleString()}</span>
                </button>
                {byNPC && (
                    <div className="classification-actions loot-classification-actions">
                        <button className="mini-btn" onClick={() => classifyEntity(row.npc, 'named_npc')} type="button">Named NPC</button>
                        <button className="mini-btn" onClick={() => classifyEntity(row.npc, 'npc')} type="button">NPC</button>
                    </div>
                )}
                {expanded && (
                    <div className="loot-detail-list">
                        <div className="loot-detail-row loot-head">
                            <button className="sort-head" onClick={() => setLootDetailSort(nextLootDetailSort(lootDetailSort, 'name'))} type="button">{byNPC ? 'Item' : 'NPC'} {lootDetailSortArrow(lootDetailSort, 'name')}</button>
                            <button className="sort-head" onClick={() => setLootDetailSort(nextLootDetailSort(lootDetailSort, 'count'))} type="button">Count {lootDetailSortArrow(lootDetailSort, 'count')}</button>
                        </div>
                        {detailRows.map((item: main.LootCount) => <div className={`loot-detail-row ${!byNPC ? 'loot-detail-action-row' : ''}`} key={`${key}:${item.name}`}>
                            <span>{item.name}{item.classification === 'named_npc' ? ' [Named NPC]' : ''}</span>
                            <span>{item.count.toLocaleString()}</span>
                            {!byNPC && <button className="mini-btn" onClick={() => classifyEntity(item.name, item.classification === 'named_npc' ? 'npc' : 'named_npc')} type="button">{item.classification === 'named_npc' ? 'Set NPC' : 'Set Named'}</button>}
                        </div>)}
                    </div>
                )}
            </section>
        );
    }

    function renderEntityPanel(title: string, rows: main.EntityClassification[], selected: string, setSelected: (name: string) => void, sort: SortState, setSort: (state: SortState) => void) {
        const options = ['player', 'player_pet', 'npc', 'named_npc', 'npc_pet', 'unknown'];
        const selectedClassification = rows.find((entity) => entity.name === selected)?.classification ?? 'unknown';
        const optionLabel = (option: string) => {
            if (option === 'npc' && selectedClassification === 'named_npc') return 'Unmark Named';
            if (option === 'named_npc') return 'Named NPC';
            if (option === 'player_pet') return 'Player Pet';
            if (option === 'npc_pet') return 'NPC Pet';
            return option.charAt(0).toUpperCase() + option.slice(1);
        };
        return (
            <div className="entity-panel">
                <div className="entity-list-header"><h2>{title}</h2><span>{rows.length.toLocaleString()}</span></div>
                {rows.length > 0 ? (
                    <div className="entity-list" role="listbox" aria-label={title}>
                        <div className="entity-row entity-row-head">
                            {(['name', 'classification', 'confidence', 'source'] as SortKey[]).map((key) => <button className="sort-head" onClick={() => setSort(nextSort(sort, key))} type="button" key={key}>{keyLabel(key)} {sortArrow(sort, key)}</button>)}
                        </div>
                        {rows.map((entity) => (
                            <button className={`entity-row ${selected === entity.name ? 'selected' : ''}`} role="option" aria-selected={selected === entity.name} onClick={() => setSelected(entity.name)} type="button" key={entity.name}>
                                <span>{entity.name}</span><span>{entity.classification || 'unknown'}</span><span>{(entity.confidence ?? 0).toFixed(2)}</span><span>{entity.source || '-'}</span>
                            </button>
                        ))}
                    </div>
                ) : <p className="empty compact-empty">No entities found yet.</p>}
                <div className="classification-actions">
                    {options.map((option) => <button className="mini-btn" disabled={!selected} onClick={() => classifyEntity(selected, option)} type="button" key={option}>{optionLabel(option)}</button>)}
                </div>
            </div>
        );
    }

    function buildTargetBreakdown(actor: main.EncounterActorTotal, durationSeconds: number) {
        const duration = Math.max(1, durationSeconds || 1);
        const targets = new Map<string, { damage: number; sources: Map<string, { damage: number; instances: main.EncounterSourceInstance[] }> }>();
        for (const source of actor.sources ?? []) {
            for (const instance of source.instances ?? []) {
                if (!instance.target) continue;
                let target = targets.get(instance.target);
                if (!target) {
                    target = { damage: 0, sources: new Map() };
                    targets.set(instance.target, target);
                }
                let targetSource = target.sources.get(source.name);
                if (!targetSource) {
                    targetSource = { damage: 0, instances: [] };
                    target.sources.set(source.name, targetSource);
                }
                const damage = instance.amount > 0 ? instance.amount : 0;
                target.damage += damage;
                targetSource.damage += damage;
                targetSource.instances.push(instance);
            }
        }
        return [...targets.entries()].map(([target, bucket]) => ({
            target,
            damage: bucket.damage,
            dps: bucket.damage / duration,
            sources: [...bucket.sources.entries()].map(([name, source]) => ({ name, damage: source.damage, dps: source.damage / duration, ...sourceStats(source.instances), instances: source.instances })).sort((a, b) => b.damage - a.damage || a.name.localeCompare(b.name)),
        })).sort((a, b) => b.damage - a.damage || a.target.localeCompare(b.target));
    }

    function mergeTargetSources(actors: main.EncounterActorTotal[], durationSeconds: number) {
        const duration = Math.max(1, durationSeconds || 1);
        const sources = new Map<string, { damage: number; instances: main.EncounterSourceInstance[] }>();
        for (const actor of actors) {
            for (const source of actor.sources ?? []) {
                let bucket = sources.get(source.name);
                if (!bucket) {
                    bucket = { damage: 0, instances: [] };
                    sources.set(source.name, bucket);
                }
                bucket.damage += source.damage;
                bucket.instances.push(...(source.instances ?? []));
            }
        }
        return [...sources.entries()].map(([name, source]) => ({ name, damage: source.damage, dps: source.damage / duration, ...sourceStats(source.instances), instances: source.instances })).sort((a, b) => b.damage - a.damage || a.name.localeCompare(b.name));
    }

    function buildTimelineBuckets(encounter: main.EncounterSummary): TimelineBucket[] {
        const duration = Math.max(1, Math.ceil(encounter.durationSeconds ?? 1));
        const buckets = Array.from({ length: duration + 1 }, (_, second) => ({
            second,
            outgoing: 0,
            incoming: 0,
            healing: 0,
            rollingDps: 0,
            casts: 0,
            resists: 0,
            interrupts: 0,
        }));
        const startMs = parseLogDateMs(encounter.startTime);
        if (startMs === null) return [];

        const addInstance = (instance: main.EncounterSourceInstance, kind: 'outgoing' | 'incoming' | 'healing') => {
            const eventMs = parseLogDateMs(instance.time);
            if (eventMs === null) return;
            const second = Math.max(0, Math.min(duration, Math.floor((eventMs - startMs) / 1000)));
            const detail = (instance.detail || instance.eventType || '').toLowerCase();
            const amount = Math.max(0, instance.amount ?? 0);
            buckets[second][kind] += amount;
            if (detail.startsWith('casting /')) buckets[second].casts += 1;
            if (detail.includes('resist')) buckets[second].resists += 1;
            if (detail.includes('interrupt')) buckets[second].interrupts += 1;
        };

        for (const actor of encounter.outgoingActors ?? []) {
            for (const source of actor.sources ?? []) {
                for (const instance of source.instances ?? []) addInstance(instance, 'outgoing');
            }
        }
        for (const target of encounter.incomingTargets ?? []) {
            for (const actor of target.actors ?? []) {
                for (const source of actor.sources ?? []) {
                    for (const instance of source.instances ?? []) addInstance(instance, 'incoming');
                }
            }
        }
        for (const actor of encounter.healingActors ?? []) {
            for (const source of actor.sources ?? []) {
                for (const instance of source.instances ?? []) addInstance(instance, 'healing');
            }
        }

        for (let idx = 0; idx < buckets.length; idx += 1) {
            const windowStart = Math.max(0, idx - 4);
            const seconds = idx - windowStart + 1;
            const damage = buckets.slice(windowStart, idx + 1).reduce((sum, bucket) => sum + bucket.outgoing, 0);
            buckets[idx].rollingDps = damage / seconds;
        }
        return buckets;
    }
}

function Stat({ label, value }: { label: string; value: string }) {
    return <div className="stat"><span>{label}</span><strong>{value}</strong></div>;
}

function LogPicker({ listing, message, selectedPath, onOpenDirectory, onSelectFile }: {
    listing: main.LogDirectoryListing | null;
    message: string;
    selectedPath: string;
    onOpenDirectory: (path: string) => void;
    onSelectFile: (path: string) => void;
}) {
    return (
        <div className="log-picker">
            <div className="log-picker-bar">
                <span>{listing?.path || 'Loading log directory...'}</span>
                <div className="actions">
                    <button className="mini-btn" disabled={!listing?.parentPath} onClick={() => listing?.parentPath && onOpenDirectory(listing.parentPath)} type="button">Up</button>
                    <button className="mini-btn" disabled={!listing?.path} onClick={() => listing?.path && onOpenDirectory(listing.path)} type="button">Refresh</button>
                </div>
            </div>
            {message && <p className="status">{message}</p>}
            {selectedPath ? <p className="loaded-path">{selectedPath}</p> : <p className="empty compact-empty">No log selected.</p>}
            <div className="file-list" role="listbox" aria-label="Log files">
                <div className="file-row file-head"><span>Name</span><span>Modified</span><span>Size</span></div>
                {listing?.entries?.length ? listing.entries.map((entry) => (
                    <button className={`file-row file-button ${selectedPath === entry.path ? 'selected' : ''}`} onClick={() => entry.isDir ? onOpenDirectory(entry.path) : onSelectFile(entry.path)} role="option" aria-selected={selectedPath === entry.path} type="button" key={entry.path}>
                        <span>{entry.isDir ? `[${entry.name}]` : entry.name}</span><span>{entry.modifiedAt || '-'}</span><span>{entry.isDir ? 'Folder' : formatBytes(entry.sizeBytes)}</span>
                    </button>
                )) : <p className="empty compact-empty">No folders or .txt logs found here.</p>}
            </div>
        </div>
    );
}

function parseLogDateMs(value: string): number | null {
    if (!value) return null;
    const parsed = Date.parse(value);
    return Number.isNaN(parsed) ? null : parsed;
}

function sourceStats(instances: main.EncounterSourceInstance[]) {
    let meleeAttempted = 0;
    let meleeLanded = 0;
    let spellBegins = 0;
    let spellOutcomes = 0;
    let spellResists = 0;
    let critEligible = 0;
    let criticals = 0;
    for (const instance of instances) {
        const detail = instance.detail || '';
        const amount = instance.amount > 0 ? instance.amount : 0;
        if (detail.startsWith('melee / ')) {
            meleeAttempted++;
            if (amount > 0) meleeLanded++;
        }
        if (['casting / begin', 'casting / npc_begin', 'casting / song_begin', 'casting / protected'].includes(detail)) spellBegins++;
        if (detail.startsWith('spell / ')) {
            if (detail === 'spell / resist') spellResists++;
            if (detail === 'spell / resist' || amount > 0) spellOutcomes++;
        }
        if (detail.startsWith('healing / ') && amount > 0) spellOutcomes++;
        if (amount > 0 && (detail.startsWith('melee / ') || detail.startsWith('spell / ') || detail.startsWith('dot / ') || detail.startsWith('damage / ') || detail.startsWith('healing / '))) {
            critEligible++;
            if (detail.toLowerCase().includes('critical')) criticals++;
        }
    }
    const attempted = meleeAttempted > 0 ? meleeAttempted : spellBegins > 0 ? spellBegins : spellOutcomes;
    const landed = meleeAttempted > 0 ? meleeLanded : spellBegins > 0 ? Math.max(0, attempted - spellResists) : Math.max(0, spellOutcomes - spellResists);
    return {
        landed,
        attempted,
        accuracy: attempted > 0 ? (landed / attempted) * 100 : 0,
        hasAccuracy: attempted > 0 || landed > 0,
        critRate: critEligible > 0 ? (criticals / critEligible) * 100 : 0,
        hasCritRate: critEligible > 0,
    };
}

function formatDuration(seconds: number) {
    const safeSeconds = Math.max(0, Math.floor(seconds || 0));
    const hours = Math.floor(safeSeconds / 3600);
    const minutes = Math.floor((safeSeconds % 3600) / 60);
    const secs = safeSeconds % 60;
    if (hours > 0) return `${hours}h ${minutes}m`;
    if (minutes > 0) return `${minutes}m ${secs}s`;
    return `${secs}s`;
}

function formatLevelMilestone(levelGains: number, highestLevel: string) {
    if (levelGains <= 0) return '0';
    return highestLevel ? `${levelGains.toLocaleString()} to ${highestLevel}` : levelGains.toLocaleString();
}

function totalMilestoneCount(rows: main.MilestoneCount[]) {
    return rows.reduce((total, row) => total + (row.count ?? 0), 0);
}

function formatBytes(value: number) {
    if (!value) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB'];
    let size = value;
    let unit = 0;
    while (size >= 1024 && unit < units.length - 1) {
        size /= 1024;
        unit++;
    }
    return `${size.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`;
}

function joinWindowsPath(base: string, child: string) {
    const trimmedBase = (base || '').replace(/[\\/]+$/, '');
    if (!trimmedBase) return child;
    return `${trimmedBase}\\${child}`;
}

function isVisibleEntityName(name: string) {
    const value = (name ?? '').trim().replace(/[\u200b\u200e\ufeff]/g, '');
    if (!value) return false;
    if (/^Your\s+/.test(value)) return false;
    if (/^(himself|herself|itself|themself|themselves|yourself|myself)$/i.test(value)) return false;
    if (/(^|[\s[\]()<>-])[^,'"[\]()\s]+:\d+($|[\s[\]()<>-])/.test(value)) return false;
    const chatWords = ['general', 'newplayers', 'auction', 'ooc', 'shout', 'say', 'guild', 'group', 'raid'];
    return !value.toLowerCase().split(/[\s[\]()<>\-:,]+/).some((part) => chatWords.includes(part));
}

function sortEntities(rows: main.EntityClassification[], sort: SortState) {
    return [...rows].sort((left, right) => {
        let result = 0;
        if (sort.key === 'confidence') {
            result = (left.confidence ?? 0) - (right.confidence ?? 0);
        } else {
            result = String(left[sort.key] ?? '').toLowerCase().localeCompare(String(right[sort.key] ?? '').toLowerCase());
        }
        if (result === 0) result = (left.name ?? '').localeCompare(right.name ?? '');
        return sort.direction === 'asc' ? result : -result;
    });
}

function nextSort(current: SortState, key: SortKey): SortState {
    return current.key === key ? { key, direction: current.direction === 'asc' ? 'desc' : 'asc' } : { key, direction: key === 'confidence' ? 'desc' : 'asc' };
}

function sortArrow(current: SortState, key: SortKey) {
    if (current.key !== key) return '';
    return current.direction === 'asc' ? '^' : 'v';
}

function keyLabel(key: SortKey) {
    switch (key) {
        case 'classification': return 'Class';
        case 'confidence': return 'Conf';
        default: return key[0].toUpperCase() + key.slice(1);
    }
}

function filterLootRows(rows: any[], byNPC: boolean, query: string): any[] {
    if (!query) return [...rows];
    return rows.flatMap((row) => {
        const parentName = String(byNPC ? row.npc : row.item).toLocaleLowerCase();
        const details: main.LootCount[] = byNPC ? row.items ?? [] : row.npcs ?? [];
        const parentMatches = parentName.includes(query);
        const matchingDetails = parentMatches ? details : details.filter((detail) => String(detail.name ?? '').toLocaleLowerCase().includes(query));
        if (!parentMatches && matchingDetails.length === 0) return [];
        if (parentMatches) return [{ ...row }];

        const totalDrops = matchingDetails.reduce((total, detail) => total + (detail.count ?? 0), 0);
        return byNPC
            ? [{ ...row, items: matchingDetails, totalDrops, itemTypes: matchingDetails.length }]
            : [{ ...row, npcs: matchingDetails, totalDrops, npcCount: matchingDetails.length }];
    });
}

function sortLootRows(rows: any[], byNPC: boolean, sort: LootSortState): any[] {
    return [...rows].sort((left, right) => {
        const leftName = String(byNPC ? left.npc : left.item);
        const rightName = String(byNPC ? right.npc : right.item);
        let result = 0;
        if (sort.key === 'drops') {
            result = (left.totalDrops ?? 0) - (right.totalDrops ?? 0);
        } else if (sort.key === 'related') {
            result = (byNPC ? left.itemTypes ?? 0 : left.npcCount ?? 0) - (byNPC ? right.itemTypes ?? 0 : right.npcCount ?? 0);
        } else {
            result = leftName.toLocaleLowerCase().localeCompare(rightName.toLocaleLowerCase());
        }
        if (result === 0) result = leftName.localeCompare(rightName);
        return sort.direction === 'asc' ? result : -result;
    });
}

function nextLootSort(current: LootSortState, key: LootSortKey): LootSortState {
    return current.key === key
        ? { key, direction: current.direction === 'asc' ? 'desc' : 'asc' }
        : { key, direction: key === 'name' ? 'asc' : 'desc' };
}

function lootSortArrow(current: LootSortState, key: LootSortKey) {
    if (current.key !== key) return '';
    return current.direction === 'asc' ? '^' : 'v';
}

function sortLootDetailRows(rows: main.LootCount[], sort: LootDetailSortState): main.LootCount[] {
    return [...rows].sort((left, right) => {
        const leftName = String(left.name ?? '');
        const rightName = String(right.name ?? '');
        let result = sort.key === 'count'
            ? (left.count ?? 0) - (right.count ?? 0)
            : leftName.toLocaleLowerCase().localeCompare(rightName.toLocaleLowerCase());
        if (result === 0) result = leftName.localeCompare(rightName);
        return sort.direction === 'asc' ? result : -result;
    });
}

function nextLootDetailSort(current: LootDetailSortState, key: LootDetailSortKey): LootDetailSortState {
    return current.key === key
        ? { key, direction: current.direction === 'asc' ? 'desc' : 'asc' }
        : { key, direction: key === 'name' ? 'asc' : 'desc' };
}

function lootDetailSortArrow(current: LootDetailSortState, key: LootDetailSortKey) {
    if (current.key !== key) return '';
    return current.direction === 'asc' ? '^' : 'v';
}

function sortPlannerRows<T extends PlannerRow>(rows: T[], sort: PlannerSortState): T[] {
    return [...rows].sort((left, right) => {
        let result = 0;
        if (sort.key === 'level') {
            result = left.level - right.level;
        } else {
            result = String(left[sort.key] ?? '').toLowerCase().localeCompare(String(right[sort.key] ?? '').toLowerCase());
        }
        if (result === 0) result = left.name.localeCompare(right.name);
        return sort.direction === 'asc' ? result : -result;
    });
}

function dedupePlannerSpells(rows: PlannerRow[]): PlannerSpellRow[] {
    return dedupePlannerClassRows(rows);
}

function dedupePlannerSkills(rows: PlannerRow[]): PlannerSkillRow[] {
    return dedupePlannerClassRows(rows);
}

function dedupePlannerClassRows<T extends PlannerMergedRow>(rows: PlannerRow[]): T[] {
    const rowsByName = new Map<string, PlannerMergedRow>();
    for (const row of rows) {
        const key = plannerSpellKey(row);
        const current = rowsByName.get(key);
        if (!current) {
            rowsByName.set(key, { ...row, sourceClasses: [row.sourceClass], classLevels: { [row.sourceClass]: row.level } });
            continue;
        }
        const sourceClasses = current.sourceClasses.includes(row.sourceClass)
            ? current.sourceClasses
            : [...current.sourceClasses, row.sourceClass].sort((left, right) => left.localeCompare(right));
        rowsByName.set(key, {
            ...lowerLevelPlannerRow(current, row),
            sourceClasses,
            classLevels: {
                ...current.classLevels,
                [row.sourceClass]: row.level,
            },
        });
    }
    return [...rowsByName.values()] as T[];
}

function lowerLevelPlannerRow(current: PlannerRow, candidate: PlannerRow) {
    if (current.level <= 0 && candidate.level > 0) return candidate;
    if (candidate.level <= 0) return current;
    return candidate.level < current.level ? candidate : current;
}

function isPlannerRowUsable(row: PlannerRow | PlannerMergedRow, characterData: PlannerCharacterData) {
    if ('classLevels' in row) {
        return row.sourceClasses.some((className) => {
            const requiredLevel = row.classLevels[className] ?? row.level;
            return isPlannerClassLevelUsable(requiredLevel, characterData.classProgress[className]?.level);
        });
    }
    return isPlannerClassLevelUsable(row.level, characterData.classProgress[row.sourceClass]?.level);
}

function isPlannerClassLevelUsable(requiredLevel: number, characterLevel: number | undefined) {
    if (requiredLevel <= 0) return true;
    return (characterLevel ?? 1) >= requiredLevel;
}

function plannerRowClassNames(row: PlannerRow | PlannerMergedRow) {
    return 'sourceClasses' in row ? row.sourceClasses.join(', ') : row.sourceClass;
}

function calculatePlannerPowerScores(characterData: PlannerCharacterData, selectedClasses: PlannerClass[]): PlannerPowerScores {
    const selectedClassLevels = selectedClasses.map((className) => characterData.classProgress[className]?.level ?? 1);
    const allClassLevels = PLANNER_CLASSES.map((className) => characterData.classProgress[className]?.level ?? 1);
    const selectedSpells = dedupePlannerSpells(PLANNER_ROWS.filter((row) => row.kind === 'Spell' && selectedClasses.includes(row.sourceClass)));
    const allSpells = dedupePlannerSpells(PLANNER_ROWS.filter((row) => row.kind === 'Spell'));
    const selectedSpellStats = calculateSpellPowerStats(selectedSpells, characterData.spellState);
    const totalSpellStats = calculateSpellPowerStats(allSpells, characterData.spellState);
    const raceRatio = ratio(countTrue(Object.values(characterData.raceUnlocks)), PLANNER_RACES.length);
    const deityRatio = ratio(countTrue(Object.values(characterData.deityUnlocks)), PLANNER_DEITIES.length);

    return {
        selected: Math.round(
            425 * ratio(average(effectivePlannerLevels(selectedClassLevels)), 50)
            + 300 * ratio(selectedSpellStats.averageBonusLevel, 10)
            + 225 * selectedSpellStats.ownedRatio
            + 30 * deityRatio
            + 20 * raceRatio,
        ),
        total: Math.round(
            400 * ratio(average(effectivePlannerLevels(allClassLevels)), 50)
            + 300 * ratio(totalSpellStats.averageBonusLevel, 10)
            + 200 * totalSpellStats.ownedRatio
            + 60 * deityRatio
            + 40 * raceRatio,
        ),
    };
}

function calculateSpellPowerStats(spells: PlannerSpellRow[], spellState: Record<string, PlannerSpellState>) {
    const ownedSpells = spells.filter((spell) => spellState[plannerSpellKey(spell)]?.owned);
    return {
        ownedRatio: ratio(ownedSpells.length, spells.length),
        averageBonusLevel: average(ownedSpells.map((spell) => normalizeSpellBonusLevel(spellState[plannerSpellKey(spell)]?.bonusLevel))),
    };
}

function effectivePlannerLevels(levels: number[]) {
    const hasSharedLevelFloor = levels.some((level) => level >= 10);
    return levels.map((level) => hasSharedLevelFloor && level < 10 ? 10 : level);
}

function average(values: number[]) {
    if (values.length === 0) return 0;
    return values.reduce((sum, value) => sum + value, 0) / values.length;
}

function ratio(value: number, max: number) {
    if (max <= 0) return 0;
    return Math.min(1, Math.max(0, value / max));
}

function countTrue(values: boolean[]) {
    return values.filter(Boolean).length;
}

function normalizeCharacterDataMap(source?: Record<string, any>): Record<string, PlannerCharacterData> {
    return Object.entries(source ?? {}).reduce<Record<string, PlannerCharacterData>>((data, [characterName, characterData]) => {
        if (characterName.trim()) {
            data[characterName] = normalizePlannerCharacterData(characterData);
        }
        return data;
    }, {});
}

function normalizePlannerCharacterData(source?: Partial<PlannerCharacterData> | null): PlannerCharacterData {
    const sourceProgress = (source?.classProgress ?? {}) as Partial<Record<PlannerClass, Partial<PlannerClassProgress>>>;
    const sourceRaceUnlocks = (source?.raceUnlocks ?? {}) as Partial<Record<PlannerRace, boolean>>;
    const sourceDeityUnlocks = (source?.deityUnlocks ?? {}) as Partial<Record<PlannerDeity, boolean>>;
    const sourceSpellState = (source?.spellState ?? {}) as Record<string, Partial<PlannerSpellState>>;
    const normalizedClassLevels = PLANNER_CLASSES.reduce<Record<PlannerClass, number>>((levels, className) => {
        levels[className] = normalizePlannerLevel(sourceProgress[className]?.level);
        return levels;
    }, {} as Record<PlannerClass, number>);
    const classLevels = applySharedPlannerLevelFloor(normalizedClassLevels);
    return {
        classProgress: PLANNER_CLASSES.reduce<Record<PlannerClass, PlannerClassProgress>>((progress, className) => {
            const current = sourceProgress[className] ?? {};
            progress[className] = {
                primary: !!current.primary,
                level: classLevels[className],
            };
            return progress;
        }, {} as Record<PlannerClass, PlannerClassProgress>),
        raceUnlocks: PLANNER_RACES.reduce<Record<PlannerRace, boolean>>((unlocks, race) => {
            unlocks[race] = sourceRaceUnlocks[race] ?? race === 'Iksar';
            return unlocks;
        }, {} as Record<PlannerRace, boolean>),
        deityUnlocks: PLANNER_DEITIES.reduce<Record<PlannerDeity, boolean>>((unlocks, deity) => {
            unlocks[deity] = sourceDeityUnlocks[deity] ?? deity === 'Cazic Thule';
            return unlocks;
        }, {} as Record<PlannerDeity, boolean>),
        spellState: Object.entries(sourceSpellState).reduce<Record<string, PlannerSpellState>>((spellState, [spellKey, state]) => {
            const key = plannerSpellNameKey(spellKey);
            if (key) {
                spellState[key] = {
                    owned: !!state.owned,
                    bonusLevel: normalizeSpellBonusLevel(state.bonusLevel),
                };
            }
            return spellState;
        }, {}),
    };
}

function normalizePlannerLevel(level: unknown) {
    const value = Number(level);
    if (!Number.isFinite(value)) return 1;
    return Math.min(50, Math.max(1, Math.round(value)));
}

function applySharedPlannerLevelFloor(levels: Record<PlannerClass, number>) {
    const hasSharedLevelFloor = Object.values(levels).some((level) => level >= 10);
    if (!hasSharedLevelFloor) return levels;
    return PLANNER_CLASSES.reduce<Record<PlannerClass, number>>((nextLevels, className) => {
        nextLevels[className] = Math.max(10, levels[className]);
        return nextLevels;
    }, {} as Record<PlannerClass, number>);
}

function normalizeSpellBonusLevel(level: unknown) {
    const value = Number(level);
    if (!Number.isFinite(value)) return 0;
    return Math.min(10, Math.max(0, Math.round(value)));
}

function plannerSpellKey(row: Pick<PlannerRow, 'name'>) {
    return plannerSpellNameKey(row.name);
}

function plannerSpellNameKey(name: string) {
    return name.trim().toLowerCase();
}

function nextPlannerSort(current: PlannerSortState, key: PlannerSortKey): PlannerSortState {
    return current.key === key ? { key, direction: current.direction === 'asc' ? 'desc' : 'asc' } : { key, direction: 'asc' };
}

function plannerSortArrow(current: PlannerSortState, key: PlannerSortKey) {
    if (current.key !== key) return '';
    return current.direction === 'asc' ? '^' : 'v';
}

function plannerKeyLabel(key: PlannerSortKey) {
    switch (key) {
        case 'subcategory': return 'Subcategory';
        default: return key[0].toUpperCase() + key.slice(1);
    }
}

export default App;
