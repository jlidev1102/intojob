export namespace extract {
	
	export class ExtractedSkill {
	    name: string;
	    years?: number;
	
	    static createFrom(source: any = {}) {
	        return new ExtractedSkill(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.years = source["years"];
	    }
	}
	export class Extracted {
	    employer: string;
	    title: string;
	    skills: ExtractedSkill[];
	    salary: string;
	
	    static createFrom(source: any = {}) {
	        return new Extracted(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.employer = source["employer"];
	        this.title = source["title"];
	        this.skills = this.convertValues(source["skills"], ExtractedSkill);
	        this.salary = source["salary"];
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

export namespace job {
	
	export class SkillInput {
	    name: string;
	    yearsExperience?: number;
	
	    static createFrom(source: any = {}) {
	        return new SkillInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.yearsExperience = source["yearsExperience"];
	    }
	}
	export class CreateInput {
	    title: string;
	    employer: string;
	    description: string;
	    salary: string;
	    skills: SkillInput[];
	
	    static createFrom(source: any = {}) {
	        return new CreateInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.employer = source["employer"];
	        this.description = source["description"];
	        this.salary = source["salary"];
	        this.skills = this.convertValues(source["skills"], SkillInput);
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
	export class JobSkill {
	    id: number;
	    name: string;
	    yearsExperience?: number;
	
	    static createFrom(source: any = {}) {
	        return new JobSkill(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.yearsExperience = source["yearsExperience"];
	    }
	}
	export class Job {
	    id: number;
	    title: string;
	    employer: string;
	    description: string;
	    salary: string;
	    status: string;
	    // Go type: time
	    createdAt: any;
	    skills: JobSkill[];
	
	    static createFrom(source: any = {}) {
	        return new Job(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.employer = source["employer"];
	        this.description = source["description"];
	        this.salary = source["salary"];
	        this.status = source["status"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.skills = this.convertValues(source["skills"], JobSkill);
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

