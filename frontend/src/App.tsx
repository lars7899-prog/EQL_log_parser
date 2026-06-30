import { useCallback, useEffect, useMemo, useState } from 'react';
import './App.css';
import {
    AnalyzeLog,
    ArchiveActiveLogFiles,
    BrowseLogDirectory,
    GetChatSummary,
    GetCombatEncounters,
    GetLiveTailStatus,
    GetLootSummary,
    GetSessionSummary,
    ImportEntitySeeds,
    ReadDeadLetterTail,
    SetEntityClassification,
    SetLiveLogFile,
    StartLiveTail,
    StopLiveTail,
} from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';
import { main } from '../wailsjs/go/models';
import eqlLogo from './assets/images/eql-log-parser-logo.png';

type Tab = 'summary' | 'combat' | 'loot' | 'chats' | 'navigation' | 'setup' | 'diagnostics';
type SortKey = 'name' | 'classification' | 'confidence' | 'source';
type SortState = { key: SortKey; direction: 'asc' | 'desc' };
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
    const [activeTab, setActiveTab] = useState<Tab>('summary');
    const [status, setStatus] = useState('No log loaded.');
    const [logFile, setLogFile] = useState('');
    const [summary, setSummary] = useState<any | null>(null);
    const [sessionSummary, setSessionSummary] = useState<any | null>(null);
    const [sessionMessage, setSessionMessage] = useState('No session loaded.');
    const [encounters, setEncounters] = useState<main.EncounterSummary[]>([]);
    const [combatMessage, setCombatMessage] = useState('No encounters loaded.');
    const [lootSummary, setLootSummary] = useState<main.LootSummary | null>(null);
    const [lootMessage, setLootMessage] = useState('No loot loaded.');
    const [lootMode, setLootMode] = useState<'npc' | 'item'>('npc');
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
        loadLogDirectory('archive', '');
        loadLogDirectory('live', '');
    }, []);

    useEffect(() => {
        if (activeTab !== 'setup') {
            return;
        }
        const timer = window.setInterval(() => {
            loadLogDirectory('live', liveListing?.path || liveStatus?.logPath || '');
            loadLogDirectory('archive', archiveListing?.path || logFile || '');
        }, 3000);
        return () => window.clearInterval(timer);
    }, [activeTab, archiveListing?.path, liveListing?.path, liveStatus?.logPath, logFile]);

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

    const refreshCombatEncounters = useCallback(async (silent = false) => {
        if (!activeLogPath) {
            setCombatMessage('Select an archive log or start live tail first.');
            return;
        }
        try {
            if (!silent) setCombatMessage('Building encounters...');
            const result = await GetCombatEncounters(activeLogPath);
            setEncounters(result ?? []);
            setCombatMessage((result?.length ?? 0) > 0 ? 'Encounters loaded.' : 'No damage encounters found.');
        } catch (err: any) {
            setCombatMessage(`Combat refresh error: ${err}`);
        }
    }, [activeLogPath]);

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
        if (activeTab === 'loot') refreshLootSummary(true);
        if (activeTab === 'chats') refreshChatSummary(true);
        if (!liveStatus?.running || !['summary', 'combat', 'loot', 'chats'].includes(activeTab)) return;
        const timer = window.setInterval(() => {
            if (activeTab === 'summary') refreshSessionSummary(true);
            if (activeTab === 'combat') refreshCombatEncounters(true);
            if (activeTab === 'loot') refreshLootSummary(true);
            if (activeTab === 'chats') refreshChatSummary(true);
        }, 2000);
        return () => window.clearInterval(timer);
    }, [activeTab, activeLogPath, liveStatus?.running, refreshChatSummary, refreshCombatEncounters, refreshLootSummary, refreshSessionSummary]);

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
                        : activeTab === 'setup' ? 'Setup'
                            : 'Diagnostics';
    const viewMessage = activeTab === 'summary' ? sessionMessage
        : activeTab === 'combat' ? combatMessage
            : activeTab === 'loot' ? lootMessage
                : activeTab === 'chats' ? chatMessage
                    : activeTab === 'navigation' ? 'Zone-to-zone travel routes.'
                        : activeTab === 'setup' ? 'Configure archive and live log sources.'
                            : liveMessage;

    return (
        <div id="App">
            <aside className="sidebar">
                <div className="sidebar-brand">
                    <img className="brand-logo" src={eqlLogo} alt="" />
                    <h1>EQL - Log Parser</h1>
                    <p className="status">{status}</p>
                </div>
                <nav className="tabs" aria-label="Primary views">
                    {([
                        ['summary', 'Session Summary'],
                        ['combat', 'Combat'],
                        ['loot', 'Loot'],
                        ['chats', 'Chats'],
                        ['navigation', 'Navigation'],
                        ['setup', 'Setup'],
                        ['diagnostics', 'Diagnostics'],
                    ] as Array<[Tab, string]>).map(([tab, label]) => (
                        <button className={`tab ${activeTab === tab ? 'active' : ''}`} onClick={() => setActiveTab(tab)} type="button" key={tab}>
                            {label}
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
                </header>
                {!['setup', 'navigation'].includes(activeTab) && activeLogPath && <p className="loaded-path">{activeLogPath}</p>}
                <main>
                    {activeTab === 'summary' && renderSessionSummary()}
                    {activeTab === 'combat' && renderCombat()}
                    {activeTab === 'loot' && renderLoot()}
                    {activeTab === 'chats' && renderChats()}
                    {activeTab === 'navigation' && renderNavigation()}
                    {activeTab === 'setup' && renderSetup()}
                    {activeTab === 'diagnostics' && renderDiagnostics()}
                </main>
            </div>
        </div>
    );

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
                    <button className="btn" onClick={() => refreshSessionSummary()} type="button">Refresh Summary</button>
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
        const rows = lootMode === 'npc' ? lootSummary?.byNpc ?? [] : lootSummary?.byItem ?? [];
        return (
            <section className="loot-panel">
                <div className="section-header panel-toolbar">
                    <span />
                    <button className="btn" onClick={() => refreshLootSummary()} type="button">Refresh Loot</button>
                </div>
                <section className="stats compact loot-stats">
                    <Stat label="Currency This Session" value={lootSummary?.currency ?? '0 cp'} />
                    <Stat label="Currency Events" value={(lootSummary?.currencyEvents ?? 0).toLocaleString()} />
                    <Stat label="Total Drops" value={(lootSummary?.totalDrops ?? 0).toLocaleString()} />
                    <Stat label="Unique Items" value={(lootSummary?.uniqueItems ?? 0).toLocaleString()} />
                </section>
                <div className="segmented" role="tablist" aria-label="Loot view mode">
                    <button className={lootMode === 'npc' ? 'active' : ''} onClick={() => setLootMode('npc')} type="button">By NPC</button>
                    <button className={lootMode === 'item' ? 'active' : ''} onClick={() => setLootMode('item')} type="button">By Item</button>
                </div>
                <div className="loot-list">
                    <div className="loot-summary-row loot-head">
                        <span>{lootMode === 'npc' ? 'NPC' : 'Item'}</span>
                        <span>Drops</span>
                        <span>{lootMode === 'npc' ? 'Items' : 'NPCs'}</span>
                    </div>
                    {rows.length === 0 ? <p className="empty compact-empty">No corpse loot found.</p> : rows.map((row: any) => renderLootRow(row))}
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

    function renderLootRow(row: any) {
        const key = lootMode === 'npc' ? `npc:${row.npc}` : `item:${row.item}`;
        const expanded = !!expandedLoot[key];
        const label = lootMode === 'npc' ? row.npc : row.item;
        const detailRows = lootMode === 'npc' ? row.items ?? [] : row.npcs ?? [];
        return (
            <section className="loot-row" key={key}>
                <button className="loot-summary-row" onClick={() => setExpandedLoot((current) => ({ ...current, [key]: !current[key] }))} type="button">
                    <span><span className="chevron">{expanded ? 'v' : '>'}</span>{label}</span>
                    <span>{row.totalDrops.toLocaleString()}</span>
                    <span>{(lootMode === 'npc' ? row.itemTypes : row.npcCount).toLocaleString()}</span>
                </button>
                {expanded && (
                    <div className="loot-detail-list">
                        <div className="loot-detail-row loot-head"><span>{lootMode === 'npc' ? 'Item' : 'NPC'}</span><span>Count</span></div>
                        {detailRows.map((item: main.LootCount) => <div className="loot-detail-row" key={`${key}:${item.name}`}><span>{item.name}</span><span>{item.count.toLocaleString()}</span></div>)}
                    </div>
                )}
            </section>
        );
    }

    function renderEntityPanel(title: string, rows: main.EntityClassification[], selected: string, setSelected: (name: string) => void, sort: SortState, setSort: (state: SortState) => void) {
        const options = ['player', 'player_pet', 'npc', 'npc_pet', 'unknown'];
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
                    {options.map((option) => <button className="mini-btn" disabled={!selected} onClick={() => classifyEntity(selected, option)} type="button" key={option}>{option}</button>)}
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

export default App;
