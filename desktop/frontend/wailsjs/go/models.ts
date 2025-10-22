export namespace main {
	
	export class ClientConfig {
	    serverUrl: string;
	    token: string;
	    email: string;
	
	    static createFrom(source: any = {}) {
	        return new ClientConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverUrl = source["serverUrl"];
	        this.token = source["token"];
	        this.email = source["email"];
	    }
	}
	export class Domain {
	    id: number;
	    userId: number;
	    domain: string;
	    displayName?: string;
	    groupId?: number;
	    checkInterval: number;
	    // Go type: time
	    lastChecked: any;
	
	    static createFrom(source: any = {}) {
	        return new Domain(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.userId = source["userId"];
	        this.domain = source["domain"];
	        this.displayName = source["displayName"];
	        this.groupId = source["groupId"];
	        this.checkInterval = source["checkInterval"];
	        this.lastChecked = this.convertValues(source["lastChecked"], null);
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
	export class DomainStatus {
	    id: number;
	    domainId: number;
	    httpStatus: number;
	    isUp: boolean;
	    // Go type: time
	    sslExpiry: any;
	    sslDaysLeft: number;
	    errorMessage: string;
	    // Go type: time
	    checkedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new DomainStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.domainId = source["domainId"];
	        this.httpStatus = source["httpStatus"];
	        this.isUp = source["isUp"];
	        this.sslExpiry = this.convertValues(source["sslExpiry"], null);
	        this.sslDaysLeft = source["sslDaysLeft"];
	        this.errorMessage = source["errorMessage"];
	        this.checkedAt = this.convertValues(source["checkedAt"], null);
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
	export class DomainWithStatus {
	    id: number;
	    userId: number;
	    domain: string;
	    displayName?: string;
	    groupId?: number;
	    checkInterval: number;
	    // Go type: time
	    lastChecked: any;
	    status?: DomainStatus;
	
	    static createFrom(source: any = {}) {
	        return new DomainWithStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.userId = source["userId"];
	        this.domain = source["domain"];
	        this.displayName = source["displayName"];
	        this.groupId = source["groupId"];
	        this.checkInterval = source["checkInterval"];
	        this.lastChecked = this.convertValues(source["lastChecked"], null);
	        this.status = this.convertValues(source["status"], DomainStatus);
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
	export class Group {
	    id: number;
	    userId: number;
	    name: string;
	    isPublic: boolean;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Group(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.userId = source["userId"];
	        this.name = source["name"];
	        this.isPublic = source["isPublic"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class GroupSubscription {
	    id: number;
	    userId: number;
	    groupId: number;
	    // Go type: time
	    subscribedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new GroupSubscription(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.userId = source["userId"];
	        this.groupId = source["groupId"];
	        this.subscribedAt = this.convertValues(source["subscribedAt"], null);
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

