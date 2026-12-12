export namespace backup {
	
	export class Manifest {
	    format: string;
	    version: number;
	    // Go type: time
	    createdAt: any;
	    appVersion: string;
	    statistics: boolean;
	    history: boolean;
	    images: boolean;
	    historyCount: number;
	    imageCount: number;
	
	    static createFrom(source: any = {}) {
	        return new Manifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.version = source["version"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.appVersion = source["appVersion"];
	        this.statistics = source["statistics"];
	        this.history = source["history"];
	        this.images = source["images"];
	        this.historyCount = source["historyCount"];
	        this.imageCount = source["imageCount"];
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
	export class Options {
	    includeHistory: boolean;
	    includeImages: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.includeHistory = source["includeHistory"];
	        this.includeImages = source["includeImages"];
	    }
	}
	export class Result {
	    statistics: boolean;
	    history: store.MergeResult;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.statistics = source["statistics"];
	        this.history = this.convertValues(source["history"], store.MergeResult);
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

export namespace main {
	
	export class BackupPreview {
	    name: string;
	    manifest: backup.Manifest;
	
	    static createFrom(source: any = {}) {
	        return new BackupPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.manifest = this.convertValues(source["manifest"], backup.Manifest);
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
	export class Environment {
	    platform: string;
	    modifierName: string;
	    version: string;
	    canPaste: boolean;
	    pasteSupported: boolean;
	    notificationStatus: string;
	    hotkeyError: string;
	
	    static createFrom(source: any = {}) {
	        return new Environment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.modifierName = source["modifierName"];
	        this.version = source["version"];
	        this.canPaste = source["canPaste"];
	        this.pasteSupported = source["pasteSupported"];
	        this.notificationStatus = source["notificationStatus"];
	        this.hotkeyError = source["hotkeyError"];
	    }
	}
	export class SaveResult {
	    name: string;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.folder = source["folder"];
	    }
	}

}

export namespace savefile {
	
	export class Option {
	    format: string;
	    label: string;
	    extension: string;
	    original: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Option(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.label = source["label"];
	        this.extension = source["extension"];
	        this.original = source["original"];
	    }
	}

}

export namespace settings {
	
	export class Settings {
	    maxItems: number;
	    notifyOnCopy: boolean;
	    notifyOnPaste: boolean;
	    notificationPreview: boolean;
	    notificationSound: boolean;
	    pasteOnSelect: boolean;
	    moveToTopOnSelect: boolean;
	    hotkey: string;
	    launchAtLogin: boolean;
	    showDockIcon: boolean;
	    ignoredApps: string[];
	    ignoreConcealed: boolean;
	    ignoreTransient: boolean;
	    captureImages: boolean;
	    captureFiles: boolean;
	    popupWidth: number;
	    popupHeight: number;
	    popupPlacement: string;
	    previewOnHover: boolean;
	    imagePreviewSize: string;
	    clearPinnedOnHistoryClear: boolean;
	    saveLocation: string;
	    saveFolder: string;
	    saveFolderBookmark?: string;
	    layoutVersion: number;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.maxItems = source["maxItems"];
	        this.notifyOnCopy = source["notifyOnCopy"];
	        this.notifyOnPaste = source["notifyOnPaste"];
	        this.notificationPreview = source["notificationPreview"];
	        this.notificationSound = source["notificationSound"];
	        this.pasteOnSelect = source["pasteOnSelect"];
	        this.moveToTopOnSelect = source["moveToTopOnSelect"];
	        this.hotkey = source["hotkey"];
	        this.launchAtLogin = source["launchAtLogin"];
	        this.showDockIcon = source["showDockIcon"];
	        this.ignoredApps = source["ignoredApps"];
	        this.ignoreConcealed = source["ignoreConcealed"];
	        this.ignoreTransient = source["ignoreTransient"];
	        this.captureImages = source["captureImages"];
	        this.captureFiles = source["captureFiles"];
	        this.popupWidth = source["popupWidth"];
	        this.popupHeight = source["popupHeight"];
	        this.popupPlacement = source["popupPlacement"];
	        this.previewOnHover = source["previewOnHover"];
	        this.imagePreviewSize = source["imagePreviewSize"];
	        this.clearPinnedOnHistoryClear = source["clearPinnedOnHistoryClear"];
	        this.saveLocation = source["saveLocation"];
	        this.saveFolder = source["saveFolder"];
	        this.saveFolderBookmark = source["saveFolderBookmark"];
	        this.layoutVersion = source["layoutVersion"];
	    }
	}

}

export namespace statistics {
	
	export class Counts {
	    total: number;
	    text: number;
	    image: number;
	    repeated: number;
	
	    static createFrom(source: any = {}) {
	        return new Counts(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.text = source["text"];
	        this.image = source["image"];
	        this.repeated = source["repeated"];
	    }
	}
	export class Point {
	    // Go type: time
	    start: any;
	    counts: Counts;
	
	    static createFrom(source: any = {}) {
	        return new Point(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = this.convertValues(source["start"], null);
	        this.counts = this.convertValues(source["counts"], Counts);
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
	export class Snapshot {
	    period: string;
	    // Go type: time
	    startedAt?: any;
	    retentionDays: number;
	    totals: Counts;
	    points: Point[];
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.period = source["period"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
	        this.retentionDays = source["retentionDays"];
	        this.totals = this.convertValues(source["totals"], Counts);
	        this.points = this.convertValues(source["points"], Point);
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

export namespace store {
	
	export class FileReference {
	    path: string;
	    name: string;
	    directory?: boolean;
	    bytes?: number;
	    missing?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileReference(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.directory = source["directory"];
	        this.bytes = source["bytes"];
	        this.missing = source["missing"];
	    }
	}
	export class SourceOption {
	    id: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class FilterOptions {
	    hasOther: boolean;
	    sources: SourceOption[];
	
	    static createFrom(source: any = {}) {
	        return new FilterOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hasOther = source["hasOther"];
	        this.sources = this.convertValues(source["sources"], SourceOption);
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
	export class Item {
	    id: string;
	    kind: string;
	    text?: string;
	    textChars?: number;
	    textLines?: number;
	    imageFile?: string;
	    thumb?: string;
	    imageW?: number;
	    imageH?: number;
	    bytes?: number;
	    files?: FileReference[];
	    fileCount?: number;
	    hash: string;
	    sourceApp?: string;
	    sourceIconKey?: string;
	    sourceIcon?: string;
	    // Go type: time
	    firstCopy: any;
	    // Go type: time
	    lastCopy: any;
	    copyCount: number;
	    // Go type: time
	    lastUsed: any;
	    pinned: boolean;
	    pinPriority?: number;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.text = source["text"];
	        this.textChars = source["textChars"];
	        this.textLines = source["textLines"];
	        this.imageFile = source["imageFile"];
	        this.thumb = source["thumb"];
	        this.imageW = source["imageW"];
	        this.imageH = source["imageH"];
	        this.bytes = source["bytes"];
	        this.files = this.convertValues(source["files"], FileReference);
	        this.fileCount = source["fileCount"];
	        this.hash = source["hash"];
	        this.sourceApp = source["sourceApp"];
	        this.sourceIconKey = source["sourceIconKey"];
	        this.sourceIcon = source["sourceIcon"];
	        this.firstCopy = this.convertValues(source["firstCopy"], null);
	        this.lastCopy = this.convertValues(source["lastCopy"], null);
	        this.copyCount = source["copyCount"];
	        this.lastUsed = this.convertValues(source["lastUsed"], null);
	        this.pinned = source["pinned"];
	        this.pinPriority = source["pinPriority"];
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
	export class MergeResult {
	    added: number;
	    merged: number;
	    skipped: number;
	    evicted: number;
	
	    static createFrom(source: any = {}) {
	        return new MergeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.added = source["added"];
	        this.merged = source["merged"];
	        this.skipped = source["skipped"];
	        this.evicted = source["evicted"];
	    }
	}

}

export namespace tray {
	
	export class Rect {
	    X: number;
	    Y: number;
	    W: number;
	    H: number;
	
	    static createFrom(source: any = {}) {
	        return new Rect(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.X = source["X"];
	        this.Y = source["Y"];
	        this.W = source["W"];
	        this.H = source["H"];
	    }
	}
	export class Anchor {
	    Icon: Rect;
	    Work: Rect;
	
	    static createFrom(source: any = {}) {
	        return new Anchor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Icon = this.convertValues(source["Icon"], Rect);
	        this.Work = this.convertValues(source["Work"], Rect);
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

