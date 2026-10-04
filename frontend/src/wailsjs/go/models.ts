export namespace core {
	
	export class AppProcessInfo {
	    pid: number;
	    name: string;
	    path: string;
	    memoryMB: number;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new AppProcessInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.memoryMB = source["memoryMB"];
	        this.source = source["source"];
	    }
	}
	export class AppProcessesResult {
	    ok: boolean;
	    message: string;
	    processes: AppProcessInfo[];
	    killedCount: number;
	
	    static createFrom(source: any = {}) {
	        return new AppProcessesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.processes = this.convertValues(source["processes"], AppProcessInfo);
	        this.killedCount = source["killedCount"];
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
	export class BackupInfo {
	    group: string;
	    dir: string;
	    xmlCount: number;
	    modTime: string;
	    canResume: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BackupInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.group = source["group"];
	        this.dir = source["dir"];
	        this.xmlCount = source["xmlCount"];
	        this.modTime = source["modTime"];
	        this.canResume = source["canResume"];
	    }
	}
	export class BackupResult {
	    ok: boolean;
	    message: string;
	    group: string;
	    outDir: string;
	    succeeded: number;
	    total: number;
	    files: string[];
	    errors: string[];
	    pathLost: string[];
	
	    static createFrom(source: any = {}) {
	        return new BackupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.group = source["group"];
	        this.outDir = source["outDir"];
	        this.succeeded = source["succeeded"];
	        this.total = source["total"];
	        this.files = source["files"];
	        this.errors = source["errors"];
	        this.pathLost = source["pathLost"];
	    }
	}
	export class ProgramTarget {
	    leaf: string;
	    targetDir: string;
	    exists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProgramTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.leaf = source["leaf"];
	        this.targetDir = source["targetDir"];
	        this.exists = source["exists"];
	    }
	}
	export class DriveInfo {
	    letter: string;
	    root: string;
	    label: string;
	    driveType: string;
	    totalBytes: number;
	    freeBytes: number;
	    targets: ProgramTarget[];
	    default: boolean;
	    suggested: boolean;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new DriveInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.letter = source["letter"];
	        this.root = source["root"];
	        this.label = source["label"];
	        this.driveType = source["driveType"];
	        this.totalBytes = source["totalBytes"];
	        this.freeBytes = source["freeBytes"];
	        this.targets = this.convertValues(source["targets"], ProgramTarget);
	        this.default = source["default"];
	        this.suggested = source["suggested"];
	        this.note = source["note"];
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
	export class EnvPathItem {
	    scope: string;
	    key: string;
	    origin: string;
	    final: string;
	    exists: boolean;
	    fixed: boolean;
	    missing: boolean;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new EnvPathItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scope = source["scope"];
	        this.key = source["key"];
	        this.origin = source["origin"];
	        this.final = source["final"];
	        this.exists = source["exists"];
	        this.fixed = source["fixed"];
	        this.missing = source["missing"];
	        this.note = source["note"];
	    }
	}
	export class GroupInfo {
	    name: string;
	    taskCount: number;
	
	    static createFrom(source: any = {}) {
	        return new GroupInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.taskCount = source["taskCount"];
	    }
	}
	export class HomeBackupInfo {
	    username: string;
	    dir: string;
	    modTime: string;
	    dotfileCount: number;
	    sshFileCount: number;
	    mavenFileCount: number;
	    gradleFileCount: number;
	    totalBytes: number;
	    homePathHint: string;
	
	    static createFrom(source: any = {}) {
	        return new HomeBackupInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.dir = source["dir"];
	        this.modTime = source["modTime"];
	        this.dotfileCount = source["dotfileCount"];
	        this.sshFileCount = source["sshFileCount"];
	        this.mavenFileCount = source["mavenFileCount"];
	        this.gradleFileCount = source["gradleFileCount"];
	        this.totalBytes = source["totalBytes"];
	        this.homePathHint = source["homePathHint"];
	    }
	}
	export class HomeBackupResult {
	    ok: boolean;
	    message: string;
	    outDir: string;
	    homePath: string;
	    username: string;
	    succeeded: number;
	    total: number;
	    dotfiles: string[];
	    sshFiles: string[];
	    sshFileCount: number;
	    mavenFiles: string[];
	    gradleFiles: string[];
	    mavenFileCount: number;
	    gradleFileCount: number;
	    totalBytes: number;
	    errors: string[];
	    skipped: string[];
	
	    static createFrom(source: any = {}) {
	        return new HomeBackupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.outDir = source["outDir"];
	        this.homePath = source["homePath"];
	        this.username = source["username"];
	        this.succeeded = source["succeeded"];
	        this.total = source["total"];
	        this.dotfiles = source["dotfiles"];
	        this.sshFiles = source["sshFiles"];
	        this.sshFileCount = source["sshFileCount"];
	        this.mavenFiles = source["mavenFiles"];
	        this.gradleFiles = source["gradleFiles"];
	        this.mavenFileCount = source["mavenFileCount"];
	        this.gradleFileCount = source["gradleFileCount"];
	        this.totalBytes = source["totalBytes"];
	        this.errors = source["errors"];
	        this.skipped = source["skipped"];
	    }
	}
	export class HomeInfo {
	    homePath: string;
	    username: string;
	
	    static createFrom(source: any = {}) {
	        return new HomeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.homePath = source["homePath"];
	        this.username = source["username"];
	    }
	}
	export class HomePreviewItem {
	    group: string;
	    relativePath: string;
	    size: number;
	    targetPath: string;
	    targetExists: boolean;
	    action: string;
	
	    static createFrom(source: any = {}) {
	        return new HomePreviewItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.group = source["group"];
	        this.relativePath = source["relativePath"];
	        this.size = source["size"];
	        this.targetPath = source["targetPath"];
	        this.targetExists = source["targetExists"];
	        this.action = source["action"];
	    }
	}
	export class HomePreviewResult {
	    homePath: string;
	    username: string;
	    sourceDir: string;
	    items: HomePreviewItem[];
	    overwriteN: number;
	    createN: number;
	    totalBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new HomePreviewResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.homePath = source["homePath"];
	        this.username = source["username"];
	        this.sourceDir = source["sourceDir"];
	        this.items = this.convertValues(source["items"], HomePreviewItem);
	        this.overwriteN = source["overwriteN"];
	        this.createN = source["createN"];
	        this.totalBytes = source["totalBytes"];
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
	export class HomeRestoreResult {
	    ok: boolean;
	    message: string;
	    sourceDir: string;
	    homePath: string;
	    username: string;
	    succeeded: number;
	    total: number;
	    overwritten: string[];
	    created: string[];
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new HomeRestoreResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.sourceDir = source["sourceDir"];
	        this.homePath = source["homePath"];
	        this.username = source["username"];
	        this.succeeded = source["succeeded"];
	        this.total = source["total"];
	        this.overwritten = source["overwritten"];
	        this.created = source["created"];
	        this.errors = source["errors"];
	    }
	}
	export class PathFix {
	    kind: string;
	    origin: string;
	    final: string;
	    exists: boolean;
	    fixed: boolean;
	    missing: boolean;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new PathFix(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.origin = source["origin"];
	        this.final = source["final"];
	        this.exists = source["exists"];
	        this.fixed = source["fixed"];
	        this.missing = source["missing"];
	        this.note = source["note"];
	    }
	}
	export class PreviewItem {
	    taskName: string;
	    taskPath: string;
	    notes: string[];
	    needPwd: boolean;
	    command: string;
	    cmdFix: string;
	    cmdExists: boolean;
	    cmdNote: string;
	    paths: PathFix[];
	
	    static createFrom(source: any = {}) {
	        return new PreviewItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.taskName = source["taskName"];
	        this.taskPath = source["taskPath"];
	        this.notes = source["notes"];
	        this.needPwd = source["needPwd"];
	        this.command = source["command"];
	        this.cmdFix = source["cmdFix"];
	        this.cmdExists = source["cmdExists"];
	        this.cmdNote = source["cmdNote"];
	        this.paths = this.convertValues(source["paths"], PathFix);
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
	export class ProgramBackupInfo {
	    filename: string;
	    leaf: string;
	    sourceDir: string;
	    path: string;
	    size: number;
	    modTime: string;
	
	    static createFrom(source: any = {}) {
	        return new ProgramBackupInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filename = source["filename"];
	        this.leaf = source["leaf"];
	        this.sourceDir = source["sourceDir"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.modTime = source["modTime"];
	    }
	}
	export class ProgramSourceBackupResult {
	    leaf: string;
	    sourceDir: string;
	    ok: boolean;
	    message: string;
	    archivePath: string;
	    size: number;
	    duration: string;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProgramSourceBackupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.leaf = source["leaf"];
	        this.sourceDir = source["sourceDir"];
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.archivePath = source["archivePath"];
	        this.size = source["size"];
	        this.duration = source["duration"];
	        this.errors = source["errors"];
	    }
	}
	export class ProgramBackupResult {
	    ok: boolean;
	    message: string;
	    tarPath: string;
	    results: ProgramSourceBackupResult[];
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProgramBackupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.tarPath = source["tarPath"];
	        this.results = this.convertValues(source["results"], ProgramSourceBackupResult);
	        this.errors = source["errors"];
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
	export class ProgramPreviewItem {
	    relativePath: string;
	    size: number;
	    targetExists: boolean;
	    action: string;
	
	    static createFrom(source: any = {}) {
	        return new ProgramPreviewItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.relativePath = source["relativePath"];
	        this.size = source["size"];
	        this.targetExists = source["targetExists"];
	        this.action = source["action"];
	    }
	}
	export class ProgramPreviewResult {
	    archivePath: string;
	    baseDir: string;
	    leaf: string;
	    targetDir: string;
	    items: ProgramPreviewItem[];
	    totalSize: number;
	    fileCount: number;
	    overwriteN: number;
	    createN: number;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProgramPreviewResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.archivePath = source["archivePath"];
	        this.baseDir = source["baseDir"];
	        this.leaf = source["leaf"];
	        this.targetDir = source["targetDir"];
	        this.items = this.convertValues(source["items"], ProgramPreviewItem);
	        this.totalSize = source["totalSize"];
	        this.fileCount = source["fileCount"];
	        this.overwriteN = source["overwriteN"];
	        this.createN = source["createN"];
	        this.errors = source["errors"];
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
	export class ProgramRestoreResult {
	    ok: boolean;
	    message: string;
	    archivePath: string;
	    baseDir: string;
	    leaf: string;
	    targetDir: string;
	    fileCount: number;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProgramRestoreResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.archivePath = source["archivePath"];
	        this.baseDir = source["baseDir"];
	        this.leaf = source["leaf"];
	        this.targetDir = source["targetDir"];
	        this.fileCount = source["fileCount"];
	        this.errors = source["errors"];
	    }
	}
	
	export class ProgramSourceInfo {
	    leaf: string;
	    dir: string;
	    exists: boolean;
	    tarPath: string;
	
	    static createFrom(source: any = {}) {
	        return new ProgramSourceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.leaf = source["leaf"];
	        this.dir = source["dir"];
	        this.exists = source["exists"];
	        this.tarPath = source["tarPath"];
	    }
	}
	
	export class RestoreResult {
	    ok: boolean;
	    message: string;
	    group: string;
	    sourceDir: string;
	    succeeded: number;
	    total: number;
	    needPwd: string[];
	    errors: string[];
	    pathFixed: string[];
	    pathLost: string[];
	
	    static createFrom(source: any = {}) {
	        return new RestoreResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.group = source["group"];
	        this.sourceDir = source["sourceDir"];
	        this.succeeded = source["succeeded"];
	        this.total = source["total"];
	        this.needPwd = source["needPwd"];
	        this.errors = source["errors"];
	        this.pathFixed = source["pathFixed"];
	        this.pathLost = source["pathLost"];
	    }
	}
	export class SystemBackupInfo {
	    name: string;
	    path: string;
	    modTime: string;
	    hkcu: boolean;
	    hklm: boolean;
	    hosts: boolean;
	    totalBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new SystemBackupInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.modTime = source["modTime"];
	        this.hkcu = source["hkcu"];
	        this.hklm = source["hklm"];
	        this.hosts = source["hosts"];
	        this.totalBytes = source["totalBytes"];
	    }
	}
	export class SystemBackupResult {
	    ok: boolean;
	    message: string;
	    outDir: string;
	    hkcu: boolean;
	    hklm: boolean;
	    hosts: boolean;
	    hkcuBytes: number;
	    hklmBytes: number;
	    hostsBytes: number;
	    totalBytes: number;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new SystemBackupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.outDir = source["outDir"];
	        this.hkcu = source["hkcu"];
	        this.hklm = source["hklm"];
	        this.hosts = source["hosts"];
	        this.hkcuBytes = source["hkcuBytes"];
	        this.hklmBytes = source["hklmBytes"];
	        this.hostsBytes = source["hostsBytes"];
	        this.totalBytes = source["totalBytes"];
	        this.errors = source["errors"];
	    }
	}
	export class SystemPreviewResult {
	    archiveDir: string;
	    items: string[];
	    pathItems: EnvPathItem[];
	    fixedCount: number;
	    missingCount: number;
	    fixedLines: string[];
	    missingLines: string[];
	
	    static createFrom(source: any = {}) {
	        return new SystemPreviewResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.archiveDir = source["archiveDir"];
	        this.items = source["items"];
	        this.pathItems = this.convertValues(source["pathItems"], EnvPathItem);
	        this.fixedCount = source["fixedCount"];
	        this.missingCount = source["missingCount"];
	        this.fixedLines = source["fixedLines"];
	        this.missingLines = source["missingLines"];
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
	export class SystemRestoreResult {
	    ok: boolean;
	    message: string;
	    hkcu: boolean;
	    hklm: boolean;
	    hosts: boolean;
	    hostsBackedUp: string;
	    errors: string[];
	    fixedCount: number;
	    missingCount: number;
	    fixedLines: string[];
	    missingLines: string[];
	
	    static createFrom(source: any = {}) {
	        return new SystemRestoreResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.hkcu = source["hkcu"];
	        this.hklm = source["hklm"];
	        this.hosts = source["hosts"];
	        this.hostsBackedUp = source["hostsBackedUp"];
	        this.errors = source["errors"];
	        this.fixedCount = source["fixedCount"];
	        this.missingCount = source["missingCount"];
	        this.fixedLines = source["fixedLines"];
	        this.missingLines = source["missingLines"];
	    }
	}
	export class TargetCheck {
	    ok: boolean;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new TargetCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.reason = source["reason"];
	    }
	}

}

