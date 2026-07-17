export namespace main {

	export class BestFightDPSSummary {
	    id: number;
	    startTime: string;
	    primaryTarget: string;
	    damage: number;
	    dps: number;
	    durationSeconds: number;

	    static createFrom(source: any = {}) {
	        return new BestFightDPSSummary(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.startTime = source["startTime"];
	        this.primaryTarget = source["primaryTarget"];
	        this.damage = source["damage"];
	        this.dps = source["dps"];
	        this.durationSeconds = source["durationSeconds"];
	    }
	}
	export class BiggestCritSummary {
	    time: string;
	    actor: string;
	    target: string;
	    source: string;
	    amount: number;
	    details: string;

	    static createFrom(source: any = {}) {
	        return new BiggestCritSummary(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.actor = source["actor"];
	        this.target = source["target"];
	        this.source = source["source"];
	        this.amount = source["amount"];
	        this.details = source["details"];
	    }
	}
	export class SpellState {
	    owned: boolean;
	    bonusLevel: number;

	    static createFrom(source: any = {}) {
	        return new SpellState(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.owned = source["owned"];
	        this.bonusLevel = source["bonusLevel"];
	    }
	}
	export class ClassProgress {
	    primary: boolean;
	    level: number;

	    static createFrom(source: any = {}) {
	        return new ClassProgress(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.primary = source["primary"];
	        this.level = source["level"];
	    }
	}
	export class CharacterData {
	    classProgress?: Record<string, ClassProgress>;
	    raceUnlocks?: Record<string, boolean>;
	    deityUnlocks?: Record<string, boolean>;
	    spellState?: Record<string, SpellState>;

	    static createFrom(source: any = {}) {
	        return new CharacterData(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.classProgress = this.convertValues(source["classProgress"], ClassProgress, true);
	        this.raceUnlocks = source["raceUnlocks"];
	        this.deityUnlocks = source["deityUnlocks"];
	        this.spellState = this.convertValues(source["spellState"], SpellState, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CharacterLogOption {
	    name: string;
	    lastLogPath: string;
	    modifiedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new CharacterLogOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.lastLogPath = source["lastLogPath"];
	        this.modifiedAt = source["modifiedAt"];
	    }
	}
	export class CharacterSpellbook {
	    path: string;
	    spells: string[];
	
	    static createFrom(source: any = {}) {
	        return new CharacterSpellbook(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.spells = source["spells"];
	    }
	}
	export class ChatMessage {
	    time: string;
	    actor: string;
	    target: string;
	    message: string;
	    rawLine: string;
	
	    static createFrom(source: any = {}) {
	        return new ChatMessage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.actor = source["actor"];
	        this.target = source["target"];
	        this.message = source["message"];
	        this.rawLine = source["rawLine"];
	    }
	}
	export class ChatGroup {
	    name: string;
	    kind: string;
	    count: number;
	    messages: ChatMessage[];
	
	    static createFrom(source: any = {}) {
	        return new ChatGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.count = source["count"];
	        this.messages = this.convertValues(source["messages"], ChatMessage);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ChatSummary {
	    totalMessages: number;
	    sources: ChatGroup[];
	
	    static createFrom(source: any = {}) {
	        return new ChatSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalMessages = source["totalMessages"];
	        this.sources = this.convertValues(source["sources"], ChatGroup);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class DPSOverlaySource {
	    name: string;
	    damage: number;
	    dps: number;

	    static createFrom(source: any = {}) {
	        return new DPSOverlaySource(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.damage = source["damage"];
	        this.dps = source["dps"];
	    }
	}
	export class DPSOverlayActor {
	    actor: string;
	    damage: number;
	    dps: number;
	    sources: DPSOverlaySource[];

	    static createFrom(source: any = {}) {
	        return new DPSOverlayActor(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actor = source["actor"];
	        this.damage = source["damage"];
	        this.dps = source["dps"];
	        this.sources = this.convertValues(source["sources"], DPSOverlaySource);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DPSOverlaySnapshot {
	    friendlyDps: number;
	    experiencePerHour: number;
	    actors: DPSOverlayActor[];

	    static createFrom(source: any = {}) {
	        return new DPSOverlaySnapshot(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.friendlyDps = source["friendlyDps"];
	        this.experiencePerHour = source["experiencePerHour"];
	        this.actors = this.convertValues(source["actors"], DPSOverlayActor);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

	export class EncounterSourceInstance {
	    time: string;
	    target: string;
	    eventType: string;
	    amount: number;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new EncounterSourceInstance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.target = source["target"];
	        this.eventType = source["eventType"];
	        this.amount = source["amount"];
	        this.detail = source["detail"];
	    }
	}
	export class EncounterDamageSource {
	    name: string;
	    damage: number;
	    dps: number;
	    landed: number;
	    attempted: number;
	    accuracy: number;
	    hasAccuracy: boolean;
	    criticals: number;
	    critRate: number;
	    hasCritRate: boolean;
	    isMelee: boolean;
	    instances: EncounterSourceInstance[];
	
	    static createFrom(source: any = {}) {
	        return new EncounterDamageSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.damage = source["damage"];
	        this.dps = source["dps"];
	        this.landed = source["landed"];
	        this.attempted = source["attempted"];
	        this.accuracy = source["accuracy"];
	        this.hasAccuracy = source["hasAccuracy"];
	        this.criticals = source["criticals"];
	        this.critRate = source["critRate"];
	        this.hasCritRate = source["hasCritRate"];
	        this.isMelee = source["isMelee"];
	        this.instances = this.convertValues(source["instances"], EncounterSourceInstance);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EncounterActorTotal {
	    actor: string;
	    classification: string;
	    confidence: number;
	    damage: number;
	    dps: number;
	    sources: EncounterDamageSource[];
	
	    static createFrom(source: any = {}) {
	        return new EncounterActorTotal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actor = source["actor"];
	        this.classification = source["classification"];
	        this.confidence = source["confidence"];
	        this.damage = source["damage"];
	        this.dps = source["dps"];
	        this.sources = this.convertValues(source["sources"], EncounterDamageSource);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class EncounterIncomingTarget {
	    target: string;
	    damage: number;
	    dps: number;
	    actors: EncounterActorTotal[];
	
	    static createFrom(source: any = {}) {
	        return new EncounterIncomingTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.target = source["target"];
	        this.damage = source["damage"];
	        this.dps = source["dps"];
	        this.actors = this.convertValues(source["actors"], EncounterActorTotal);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class EncounterSummary {
	    id: number;
	    startTime: string;
	    endTime: string;
	    durationSeconds: number;
	    totalDamage: number;
	    outgoingDamage: number;
	    outgoingDps: number;
	    incomingDamage: number;
	    incomingDps: number;
	    outgoingHealing: number;
	    outgoingHps: number;
	    incomingHealing: number;
	    incomingHps: number;
	    primaryTarget: string;
	    actors: EncounterActorTotal[];
	    outgoingActors: EncounterActorTotal[];
	    incomingActors: EncounterActorTotal[];
	    incomingTargets: EncounterIncomingTarget[];
	    healingActors: EncounterActorTotal[];
	    healingTargets: EncounterIncomingTarget[];
	
	    static createFrom(source: any = {}) {
	        return new EncounterSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.startTime = source["startTime"];
	        this.endTime = source["endTime"];
	        this.durationSeconds = source["durationSeconds"];
	        this.totalDamage = source["totalDamage"];
	        this.outgoingDamage = source["outgoingDamage"];
	        this.outgoingDps = source["outgoingDps"];
	        this.incomingDamage = source["incomingDamage"];
	        this.incomingDps = source["incomingDps"];
	        this.outgoingHealing = source["outgoingHealing"];
	        this.outgoingHps = source["outgoingHps"];
	        this.incomingHealing = source["incomingHealing"];
	        this.incomingHps = source["incomingHps"];
	        this.primaryTarget = source["primaryTarget"];
	        this.actors = this.convertValues(source["actors"], EncounterActorTotal);
	        this.outgoingActors = this.convertValues(source["outgoingActors"], EncounterActorTotal);
	        this.incomingActors = this.convertValues(source["incomingActors"], EncounterActorTotal);
	        this.incomingTargets = this.convertValues(source["incomingTargets"], EncounterIncomingTarget);
	        this.healingActors = this.convertValues(source["healingActors"], EncounterActorTotal);
	        this.healingTargets = this.convertValues(source["healingTargets"], EncounterIncomingTarget);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EntityClassification {
	    name: string;
	    classification: string;
	    confidence: number;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new EntityClassification(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.classification = source["classification"];
	        this.confidence = source["confidence"];
	        this.source = source["source"];
	    }
	}
	export class LaunchMode {
	    overlay: boolean;
	    logPath: string;
	    afterRawLineId: number;
	    controlFile: string;
	    liveSession: boolean;

	    static createFrom(source: any = {}) {
	        return new LaunchMode(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.overlay = source["overlay"];
	        this.logPath = source["logPath"];
	        this.afterRawLineId = source["afterRawLineId"];
	        this.controlFile = source["controlFile"];
	        this.liveSession = source["liveSession"];
	    }
	}
	export class LiveTailStatus {
	    running: boolean;
	    logPath: string;
	    deadLetterPath: string;
	    totalLines: number;
	    parsedLines: number;
	    unknownLines: number;
	    actorsFound: number;
	    targetsFound: number;
	    actorNames: string[];
	    targetNames: string[];
	    actorEntities: EntityClassification[];
	    targetEntities: EntityClassification[];
	    recentUnknowns: string[];
	    lastError: string;
	
	    static createFrom(source: any = {}) {
	        return new LiveTailStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.logPath = source["logPath"];
	        this.deadLetterPath = source["deadLetterPath"];
	        this.totalLines = source["totalLines"];
	        this.parsedLines = source["parsedLines"];
	        this.unknownLines = source["unknownLines"];
	        this.actorsFound = source["actorsFound"];
	        this.targetsFound = source["targetsFound"];
	        this.actorNames = source["actorNames"];
	        this.targetNames = source["targetNames"];
	        this.actorEntities = this.convertValues(source["actorEntities"], EntityClassification);
	        this.targetEntities = this.convertValues(source["targetEntities"], EntityClassification);
	        this.recentUnknowns = source["recentUnknowns"];
	        this.lastError = source["lastError"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LogArchiveResult {
	    renamed: number;
	    skipped: number;
	    files: string[];
	
	    static createFrom(source: any = {}) {
	        return new LogArchiveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.renamed = source["renamed"];
	        this.skipped = source["skipped"];
	        this.files = source["files"];
	    }
	}
	export class LogFileEntry {
	    name: string;
	    path: string;
	    isDir: boolean;
	    sizeBytes: number;
	    modifiedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new LogFileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.sizeBytes = source["sizeBytes"];
	        this.modifiedAt = source["modifiedAt"];
	    }
	}
	export class LogDirectoryListing {
	    path: string;
	    parentPath: string;
	    entries: LogFileEntry[];
	
	    static createFrom(source: any = {}) {
	        return new LogDirectoryListing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.parentPath = source["parentPath"];
	        this.entries = this.convertValues(source["entries"], LogFileEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class LogSummary {
	    parserVersion: string;
	    parserSelfCheck: string;
	    lineCount: number;
	    chatEvents: number;
	    combatEvents: number;
	    castingEvents: number;
	    meleeHits: number;
	    meleeMisses: number;
	    spellHits: number;
	    dotTicks: number;
	    totalDamage: number;
	    meleeAvoids: number;
	    unknownLines: number;
	    unknownExamples: string[];
	    unknownNormalizedExamples: string[];
	    zoneEvents: number;
	    systemEvents: number;
	    achievementEvents: number;
	    channelEvents: number;
	    loadingEvents: number;
	    spellSystemEvents: number;
	    healEvents: number;
	    totalHealing: number;
	    statusEvents: number;
	    effectEvents: number;
	    actorsFound: number;
	    targetsFound: number;
	
	    static createFrom(source: any = {}) {
	        return new LogSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.parserVersion = source["parserVersion"];
	        this.parserSelfCheck = source["parserSelfCheck"];
	        this.lineCount = source["lineCount"];
	        this.chatEvents = source["chatEvents"];
	        this.combatEvents = source["combatEvents"];
	        this.castingEvents = source["castingEvents"];
	        this.meleeHits = source["meleeHits"];
	        this.meleeMisses = source["meleeMisses"];
	        this.spellHits = source["spellHits"];
	        this.dotTicks = source["dotTicks"];
	        this.totalDamage = source["totalDamage"];
	        this.meleeAvoids = source["meleeAvoids"];
	        this.unknownLines = source["unknownLines"];
	        this.unknownExamples = source["unknownExamples"];
	        this.unknownNormalizedExamples = source["unknownNormalizedExamples"];
	        this.zoneEvents = source["zoneEvents"];
	        this.systemEvents = source["systemEvents"];
	        this.achievementEvents = source["achievementEvents"];
	        this.channelEvents = source["channelEvents"];
	        this.loadingEvents = source["loadingEvents"];
	        this.spellSystemEvents = source["spellSystemEvents"];
	        this.healEvents = source["healEvents"];
	        this.totalHealing = source["totalHealing"];
	        this.statusEvents = source["statusEvents"];
	        this.effectEvents = source["effectEvents"];
	        this.actorsFound = source["actorsFound"];
	        this.targetsFound = source["targetsFound"];
	    }
	}
	export class LootCount {
	    name: string;
	    count: number;
	    classification?: string;
	
	    static createFrom(source: any = {}) {
	        return new LootCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.count = source["count"];
	        this.classification = source["classification"];
	    }
	}
	export class LootItemSummary {
	    item: string;
	    totalDrops: number;
	    npcCount: number;
	    npcs: LootCount[];
	
	    static createFrom(source: any = {}) {
	        return new LootItemSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.item = source["item"];
	        this.totalDrops = source["totalDrops"];
	        this.npcCount = source["npcCount"];
	        this.npcs = this.convertValues(source["npcs"], LootCount);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LootNPCSummary {
	    npc: string;
	    classification: string;
	    totalDrops: number;
	    itemTypes: number;
	    items: LootCount[];
	
	    static createFrom(source: any = {}) {
	        return new LootNPCSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.npc = source["npc"];
	        this.classification = source["classification"];
	        this.totalDrops = source["totalDrops"];
	        this.itemTypes = source["itemTypes"];
	        this.items = this.convertValues(source["items"], LootCount);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LootSummary {
	    currencyCopper: number;
	    currency: string;
	    currencyEvents: number;
	    totalDrops: number;
	    uniqueItems: number;
	    byNpc: LootNPCSummary[];
	    byItem: LootItemSummary[];
	
	    static createFrom(source: any = {}) {
	        return new LootSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currencyCopper = source["currencyCopper"];
	        this.currency = source["currency"];
	        this.currencyEvents = source["currencyEvents"];
	        this.totalDrops = source["totalDrops"];
	        this.uniqueItems = source["uniqueItems"];
	        this.byNpc = this.convertValues(source["byNpc"], LootNPCSummary);
	        this.byItem = this.convertValues(source["byItem"], LootItemSummary);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MilestoneCount {
	    name: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new MilestoneCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.count = source["count"];
	    }
	}
	export class SeedImportResult {
	    loaded: number;
	    updated: number;
	    skipped: number;
	
	    static createFrom(source: any = {}) {
	        return new SeedImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.loaded = source["loaded"];
	        this.updated = source["updated"];
	        this.skipped = source["skipped"];
	    }
	}
	export class SessionMilestones {
	    levelGains: number;
	    highestLevel: string;
	    aaGained: number;
	    deaths: number;
	    zonesVisited: MilestoneCount[];
	    namedMobsKilled: MilestoneCount[];
	    totalItemDrops: number;
	    biggestCrit?: BiggestCritSummary;
	    bestFightDps?: BestFightDPSSummary;
	    killsByNpc: MilestoneCount[];
	
	    static createFrom(source: any = {}) {
	        return new SessionMilestones(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.levelGains = source["levelGains"];
	        this.highestLevel = source["highestLevel"];
	        this.aaGained = source["aaGained"];
	        this.deaths = source["deaths"];
	        this.zonesVisited = this.convertValues(source["zonesVisited"], MilestoneCount);
	        this.namedMobsKilled = this.convertValues(source["namedMobsKilled"], MilestoneCount);
	        this.totalItemDrops = source["totalItemDrops"];
	        this.biggestCrit = this.convertValues(source["biggestCrit"], BiggestCritSummary);
	        this.bestFightDps = this.convertValues(source["bestFightDps"], BestFightDPSSummary);
	        this.killsByNpc = this.convertValues(source["killsByNpc"], MilestoneCount);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SessionSummary {
	    logPath: string;
	    playerName: string;
	    startTime: string;
	    endTime: string;
	    durationSeconds: number;
	    experiencePercent: number;
	    experienceEvents: number;
	    aaPoints: number;
	    experiencePerHour: number;
	    currencyCopper: number;
	    currency: string;
	    fightSeconds: number;
	    friendlyDamage: number;
	    friendlyDps: number;
	    incomingDamage: number;
	    incomingDps: number;
	    friendlyHealing: number;
	    friendlyHps: number;
	    outgoingActors: EncounterActorTotal[];
	    incomingActors: EncounterActorTotal[];
	    incomingTargets: EncounterIncomingTarget[];
	    healingActors: EncounterActorTotal[];
	    healingTargets: EncounterIncomingTarget[];
	    milestones: SessionMilestones;
	
	    static createFrom(source: any = {}) {
	        return new SessionSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.logPath = source["logPath"];
	        this.playerName = source["playerName"];
	        this.startTime = source["startTime"];
	        this.endTime = source["endTime"];
	        this.durationSeconds = source["durationSeconds"];
	        this.experiencePercent = source["experiencePercent"];
	        this.experienceEvents = source["experienceEvents"];
	        this.aaPoints = source["aaPoints"];
	        this.experiencePerHour = source["experiencePerHour"];
	        this.currencyCopper = source["currencyCopper"];
	        this.currency = source["currency"];
	        this.fightSeconds = source["fightSeconds"];
	        this.friendlyDamage = source["friendlyDamage"];
	        this.friendlyDps = source["friendlyDps"];
	        this.incomingDamage = source["incomingDamage"];
	        this.incomingDps = source["incomingDps"];
	        this.friendlyHealing = source["friendlyHealing"];
	        this.friendlyHps = source["friendlyHps"];
	        this.outgoingActors = this.convertValues(source["outgoingActors"], EncounterActorTotal);
	        this.incomingActors = this.convertValues(source["incomingActors"], EncounterActorTotal);
	        this.incomingTargets = this.convertValues(source["incomingTargets"], EncounterIncomingTarget);
	        this.healingActors = this.convertValues(source["healingActors"], EncounterActorTotal);
	        this.healingTargets = this.convertValues(source["healingTargets"], EncounterIncomingTarget);
	        this.milestones = this.convertValues(source["milestones"], SessionMilestones);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetupSettings {
	    gameDirectory: string;
	    characterName: string;
	    sidebarCollapsed: boolean;
	    characterData?: Record<string, CharacterData>;
	
	    static createFrom(source: any = {}) {
	        return new SetupSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gameDirectory = source["gameDirectory"];
	        this.characterName = source["characterName"];
	        this.sidebarCollapsed = source["sidebarCollapsed"];
	        this.characterData = this.convertValues(source["characterData"], CharacterData, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}
