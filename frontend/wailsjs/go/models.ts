export namespace ai {
	
	export class AgentBackend {
	    id: string;
	    label: string;
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AgentBackend(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.available = source["available"];
	    }
	}
	export class AgentPersona {
	    name: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentPersona(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	    }
	}
	export class AgentCatalog {
	    backend: string;
	    personas: AgentPersona[];
	    skills: string[];
	    commands: string[];
	
	    static createFrom(source: any = {}) {
	        return new AgentCatalog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.backend = source["backend"];
	        this.personas = this.convertValues(source["personas"], AgentPersona);
	        this.skills = source["skills"];
	        this.commands = source["commands"];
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
	export class AgentLookup {
	    direct: boolean;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentLookup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.direct = source["direct"];
	        this.text = source["text"];
	    }
	}
	
	export class Message {
	    role: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.content = source["content"];
	    }
	}

}

export namespace config {
	
	export class UserSettings {
	    font_size: number;
	    primary_color: string;
	    secondary_color: string;
	    negative_color: string;
	    avatar: string;
	    custom_token: string;
	    primary_bible: string;
	    secondary_bible: string;
	    favorite_commentary: string;
	    favorite_commentaries: string[];
	    favorite_encyclopedia: string;
	    favorite_book: string;
	    favorite_lexicon: string;
	    hebrew_lexicon: string;
	    greek_lexicon: string;
	    opb_ot_trans1: string;
	    opb_ot_trans2: string;
	    opb_nt_trans1: string;
	    opb_nt_trans2: string;
	    odb_ot_trans: string;
	    odb_nt_trans: string;
	    verse_comparison_mode: string;
	    verse_comparison_bibles: string[];
	    chapter_comparison_mode: string;
	    chapter_comparison_bibles: string[];
	    compare_chapter_verse_by_verse: boolean;
	    compare_chapter_diff: boolean;
	    multitool_last: any;
	    multitool_custom_presets: Record<string, any>;
	    multitool_cols: number;
	    multitool_height_scale: number;
	    bookmarks: any[];
	    reading_history: any[];
	    verse_highlights: Record<string, string>;
	    reading_plan_completed: number[];
	    ai_backend: string;
	    ai_model: string;
	    workspace_backend: string;
	    api_endpoint: string;
	    api_key: string;
	    ui_language: string;
	    dark_mode: boolean;
	    hover_tooltip: boolean;
	    notes: boolean;
	    search_case_sensitivity: boolean;
	    search_mode: number;
	    top_similar_entries: number;
	    top_similar_verses: number;
	    default_number_of_tabs1: number;
	    default_number_of_tabs2: number;
	    layout_swap_button: boolean;
	    bible_select_button: boolean;
	    show_tabs: boolean;
	    check_library_on_launch: boolean;
	    check_app_on_launch: boolean;
	    loop_audio: boolean;
	    loop_podcast: boolean;
	    keep_audio_playing: boolean;
	    media_rate: number;
	    prompt_engineering: boolean;
	    use_agent: boolean;
	    auto_scroll: boolean;
	    auto_tool_selection: boolean;
	    chat_mode_review: boolean;
	    max_tokens: number;
	    temperature: number;
	    layout: number;
	    data_dir_override: string;
	    enable_local_http_api: boolean;
	    http_port: number;
	    verses_limit: number;
	    default_tool: string;
	    google_client_id: string;
	    google_client_secret: string;
	    google_redirect_uri: string;
	    shortcuts: Record<string, string>;
	    tabs_state: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new UserSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.font_size = source["font_size"];
	        this.primary_color = source["primary_color"];
	        this.secondary_color = source["secondary_color"];
	        this.negative_color = source["negative_color"];
	        this.avatar = source["avatar"];
	        this.custom_token = source["custom_token"];
	        this.primary_bible = source["primary_bible"];
	        this.secondary_bible = source["secondary_bible"];
	        this.favorite_commentary = source["favorite_commentary"];
	        this.favorite_commentaries = source["favorite_commentaries"];
	        this.favorite_encyclopedia = source["favorite_encyclopedia"];
	        this.favorite_book = source["favorite_book"];
	        this.favorite_lexicon = source["favorite_lexicon"];
	        this.hebrew_lexicon = source["hebrew_lexicon"];
	        this.greek_lexicon = source["greek_lexicon"];
	        this.opb_ot_trans1 = source["opb_ot_trans1"];
	        this.opb_ot_trans2 = source["opb_ot_trans2"];
	        this.opb_nt_trans1 = source["opb_nt_trans1"];
	        this.opb_nt_trans2 = source["opb_nt_trans2"];
	        this.odb_ot_trans = source["odb_ot_trans"];
	        this.odb_nt_trans = source["odb_nt_trans"];
	        this.verse_comparison_mode = source["verse_comparison_mode"];
	        this.verse_comparison_bibles = source["verse_comparison_bibles"];
	        this.chapter_comparison_mode = source["chapter_comparison_mode"];
	        this.chapter_comparison_bibles = source["chapter_comparison_bibles"];
	        this.compare_chapter_verse_by_verse = source["compare_chapter_verse_by_verse"];
	        this.compare_chapter_diff = source["compare_chapter_diff"];
	        this.multitool_last = source["multitool_last"];
	        this.multitool_custom_presets = source["multitool_custom_presets"];
	        this.multitool_cols = source["multitool_cols"];
	        this.multitool_height_scale = source["multitool_height_scale"];
	        this.bookmarks = source["bookmarks"];
	        this.reading_history = source["reading_history"];
	        this.verse_highlights = source["verse_highlights"];
	        this.reading_plan_completed = source["reading_plan_completed"];
	        this.ai_backend = source["ai_backend"];
	        this.ai_model = source["ai_model"];
	        this.workspace_backend = source["workspace_backend"];
	        this.api_endpoint = source["api_endpoint"];
	        this.api_key = source["api_key"];
	        this.ui_language = source["ui_language"];
	        this.dark_mode = source["dark_mode"];
	        this.hover_tooltip = source["hover_tooltip"];
	        this.notes = source["notes"];
	        this.search_case_sensitivity = source["search_case_sensitivity"];
	        this.search_mode = source["search_mode"];
	        this.top_similar_entries = source["top_similar_entries"];
	        this.top_similar_verses = source["top_similar_verses"];
	        this.default_number_of_tabs1 = source["default_number_of_tabs1"];
	        this.default_number_of_tabs2 = source["default_number_of_tabs2"];
	        this.layout_swap_button = source["layout_swap_button"];
	        this.bible_select_button = source["bible_select_button"];
	        this.show_tabs = source["show_tabs"];
	        this.check_library_on_launch = source["check_library_on_launch"];
	        this.check_app_on_launch = source["check_app_on_launch"];
	        this.loop_audio = source["loop_audio"];
	        this.loop_podcast = source["loop_podcast"];
	        this.keep_audio_playing = source["keep_audio_playing"];
	        this.media_rate = source["media_rate"];
	        this.prompt_engineering = source["prompt_engineering"];
	        this.use_agent = source["use_agent"];
	        this.auto_scroll = source["auto_scroll"];
	        this.auto_tool_selection = source["auto_tool_selection"];
	        this.chat_mode_review = source["chat_mode_review"];
	        this.max_tokens = source["max_tokens"];
	        this.temperature = source["temperature"];
	        this.layout = source["layout"];
	        this.data_dir_override = source["data_dir_override"];
	        this.enable_local_http_api = source["enable_local_http_api"];
	        this.http_port = source["http_port"];
	        this.verses_limit = source["verses_limit"];
	        this.default_tool = source["default_tool"];
	        this.google_client_id = source["google_client_id"];
	        this.google_client_secret = source["google_client_secret"];
	        this.google_redirect_uri = source["google_redirect_uri"];
	        this.shortcuts = source["shortcuts"];
	        this.tabs_state = source["tabs_state"];
	    }
	}

}

export namespace db {
	
	export class SearchVerseResult {
	    ref: string;
	    content: string;
	    bible: string;
	    b: number;
	    c: number;
	    v: number;
	    source?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SearchVerseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.content = source["content"];
	        this.bible = source["bible"];
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.source = source["source"];
	    }
	}
	export class BibleSearchResponse {
	    results: SearchVerseResult[];
	    book_counts: Record<number, number>;
	    chapter_counts: Record<string, number>;
	    limit_reached: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BibleSearchResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.results = this.convertValues(source["results"], SearchVerseResult);
	        this.book_counts = source["book_counts"];
	        this.chapter_counts = source["chapter_counts"];
	        this.limit_reached = source["limit_reached"];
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
	export class BookChapter {
	    id: number;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new BookChapter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	    }
	}
	export class BookHit {
	    id: number;
	    title: string;
	    snippet: string;
	
	    static createFrom(source: any = {}) {
	        return new BookHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.snippet = source["snippet"];
	    }
	}
	export class CollectionEntry {
	    tool: number;
	    number: number;
	    topic: string;
	    passages: string;
	
	    static createFrom(source: any = {}) {
	        return new CollectionEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tool = source["tool"];
	        this.number = source["number"];
	        this.topic = source["topic"];
	        this.passages = source["passages"];
	    }
	}
	export class CollectionTopic {
	    tool: number;
	    number: number;
	    topic: string;
	    key: string;
	
	    static createFrom(source: any = {}) {
	        return new CollectionTopic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tool = source["tool"];
	        this.number = source["number"];
	        this.topic = source["topic"];
	        this.key = source["key"];
	    }
	}
	export class FamilyPerson {
	    id: number;
	    name: string;
	    sex: string;
	    role: string;
	
	    static createFrom(source: any = {}) {
	        return new FamilyPerson(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sex = source["sex"];
	        this.role = source["role"];
	    }
	}
	export class FamilyGraph {
	    id: number;
	    name: string;
	    sex: string;
	    parents: FamilyPerson[];
	    spouses: FamilyPerson[];
	    children: FamilyPerson[];
	    siblings: FamilyPerson[];
	    siblings_same_father: FamilyPerson[];
	    siblings_same_mother: FamilyPerson[];
	
	    static createFrom(source: any = {}) {
	        return new FamilyGraph(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sex = source["sex"];
	        this.parents = this.convertValues(source["parents"], FamilyPerson);
	        this.spouses = this.convertValues(source["spouses"], FamilyPerson);
	        this.children = this.convertValues(source["children"], FamilyPerson);
	        this.siblings = this.convertValues(source["siblings"], FamilyPerson);
	        this.siblings_same_father = this.convertValues(source["siblings_same_father"], FamilyPerson);
	        this.siblings_same_mother = this.convertValues(source["siblings_same_mother"], FamilyPerson);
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
	
	export class LexiconHit {
	    topic: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new LexiconHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.topic = source["topic"];
	        this.label = source["label"];
	    }
	}
	export class LocationPin {
	    id: string;
	    name: string;
	    lat: number;
	    lng: number;
	
	    static createFrom(source: any = {}) {
	        return new LocationPin(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lng = source["lng"];
	    }
	}
	export class MorphCount {
	    morphology: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new MorphCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.morphology = source["morphology"];
	        this.count = source["count"];
	    }
	}
	export class MorphWord {
	    word_id: number;
	    clause_id: number;
	    b: number;
	    c: number;
	    v: number;
	    word: string;
	    lexical_entry: string;
	    morphology_code: string;
	    morphology: string;
	    lexeme: string;
	    transliteration: string;
	    pronunciation: string;
	    interlinear: string;
	    translation: string;
	    gloss: string;
	
	    static createFrom(source: any = {}) {
	        return new MorphWord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.word_id = source["word_id"];
	        this.clause_id = source["clause_id"];
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.word = source["word"];
	        this.lexical_entry = source["lexical_entry"];
	        this.morphology_code = source["morphology_code"];
	        this.morphology = source["morphology"];
	        this.lexeme = source["lexeme"];
	        this.transliteration = source["transliteration"];
	        this.pronunciation = source["pronunciation"];
	        this.interlinear = source["interlinear"];
	        this.translation = source["translation"];
	        this.gloss = source["gloss"];
	    }
	}
	export class PeopleRelation {
	    person_id: number;
	    name: string;
	    sex: string;
	    related_person_id: number;
	    relationship: string;
	    relationship_order: number;
	
	    static createFrom(source: any = {}) {
	        return new PeopleRelation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.person_id = source["person_id"];
	        this.name = source["name"];
	        this.sex = source["sex"];
	        this.related_person_id = source["related_person_id"];
	        this.relationship = source["relationship"];
	        this.relationship_order = source["relationship_order"];
	    }
	}
	export class ScopeEdge {
	    from: number;
	    to: number;
	    relationship: string;
	
	    static createFrom(source: any = {}) {
	        return new ScopeEdge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.relationship = source["relationship"];
	    }
	}
	export class ScopePerson {
	    id: number;
	    name: string;
	    sex: string;
	
	    static createFrom(source: any = {}) {
	        return new ScopePerson(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sex = source["sex"];
	    }
	}
	export class ScopePeopleGraph {
	    people: ScopePerson[];
	    edges: ScopeEdge[];
	
	    static createFrom(source: any = {}) {
	        return new ScopePeopleGraph(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.people = this.convertValues(source["people"], ScopePerson);
	        this.edges = this.convertValues(source["edges"], ScopeEdge);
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
	
	export class TransWord {
	    word: string;
	    count: number;
	    verses: string[];
	    lemmas: string[];
	    rare_count?: number;
	    stopword: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TransWord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.word = source["word"];
	        this.count = source["count"];
	        this.verses = source["verses"];
	        this.lemmas = source["lemmas"];
	        this.rare_count = source["rare_count"];
	        this.stopword = source["stopword"];
	    }
	}
	export class VocabLemma {
	    entry: string;
	    lexeme: string;
	    gloss: string;
	    count: number;
	    rare_count?: number;
	
	    static createFrom(source: any = {}) {
	        return new VocabLemma(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entry = source["entry"];
	        this.lexeme = source["lexeme"];
	        this.gloss = source["gloss"];
	        this.count = source["count"];
	        this.rare_count = source["rare_count"];
	    }
	}
	export class ScopeVocabulary {
	    top: VocabLemma[];
	    rare: VocabLemma[];
	    version: string;
	    matched: boolean;
	    translation_top: TransWord[];
	    translation_all: TransWord[];
	    translation_rare: TransWord[];
	
	    static createFrom(source: any = {}) {
	        return new ScopeVocabulary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.top = this.convertValues(source["top"], VocabLemma);
	        this.rare = this.convertValues(source["rare"], VocabLemma);
	        this.version = source["version"];
	        this.matched = source["matched"];
	        this.translation_top = this.convertValues(source["translation_top"], TransWord);
	        this.translation_all = this.convertValues(source["translation_all"], TransWord);
	        this.translation_rare = this.convertValues(source["translation_rare"], TransWord);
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
	
	export class StudyChip {
	    id: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new StudyChip(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	    }
	}
	export class StudyHit {
	    path: string;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new StudyHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.title = source["title"];
	    }
	}
	export class TooltipData {
	    description: string;
	    links: string;
	
	    static createFrom(source: any = {}) {
	        return new TooltipData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.description = source["description"];
	        this.links = source["links"];
	    }
	}
	
	export class VerseRow {
	    b: number;
	    c: number;
	    v: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new VerseRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.text = source["text"];
	    }
	}

}

export namespace deeplink {
	
	export class Link {
	    bible: string;
	    b: number;
	    c: number;
	    v: number;
	    hasPassage: boolean;
	    tool: string;
	    toolBible: string;
	    tb: number;
	    tc: number;
	    tv: number;
	    hasToolPassage: boolean;
	    query: string;
	    layout: number;
	    lang: string;
	    setDark: boolean;
	    dark: boolean;
	    setSync: boolean;
	    sync: boolean;
	    fontSize: number;
	    primaryColor: string;
	    secondaryColor: string;
	    negativeColor: string;
	
	    static createFrom(source: any = {}) {
	        return new Link(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bible = source["bible"];
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.hasPassage = source["hasPassage"];
	        this.tool = source["tool"];
	        this.toolBible = source["toolBible"];
	        this.tb = source["tb"];
	        this.tc = source["tc"];
	        this.tv = source["tv"];
	        this.hasToolPassage = source["hasToolPassage"];
	        this.query = source["query"];
	        this.layout = source["layout"];
	        this.lang = source["lang"];
	        this.setDark = source["setDark"];
	        this.dark = source["dark"];
	        this.setSync = source["setSync"];
	        this.sync = source["sync"];
	        this.fontSize = source["fontSize"];
	        this.primaryColor = source["primaryColor"];
	        this.secondaryColor = source["secondaryColor"];
	        this.negativeColor = source["negativeColor"];
	    }
	}

}

export namespace i18n {
	
	export class TranslationBundle {
	    eng: Record<string, string>;
	    tc: Record<string, string>;
	    sc: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new TranslationBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eng = source["eng"];
	        this.tc = source["tc"];
	        this.sc = source["sc"];
	    }
	}

}

export namespace install {
	
	export class Report {
	    changed: number;
	    seeded: number;
	    skipped: number;
	    errors: string[];
	    offline: boolean;
	    missing: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.changed = source["changed"];
	        this.seeded = source["seeded"];
	        this.skipped = source["skipped"];
	        this.errors = source["errors"];
	        this.offline = source["offline"];
	        this.missing = source["missing"];
	        this.message = source["message"];
	    }
	}

}

export namespace main {
	
	export class AgentLink {
	    kind: string;
	    book: number;
	    chapter: number;
	    verse: number;
	    url: string;
	    file_kind: string;
	    name: string;
	    text: string;
	    image: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentLink(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.book = source["book"];
	        this.chapter = source["chapter"];
	        this.verse = source["verse"];
	        this.url = source["url"];
	        this.file_kind = source["file_kind"];
	        this.name = source["name"];
	        this.text = source["text"];
	        this.image = source["image"];
	        this.path = source["path"];
	    }
	}
	export class AudioTrack {
	    verse: number;
	    label: string;
	    text: string;
	    url: string;
	    clips?: string[];
	
	    static createFrom(source: any = {}) {
	        return new AudioTrack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.verse = source["verse"];
	        this.label = source["label"];
	        this.text = source["text"];
	        this.url = source["url"];
	        this.clips = source["clips"];
	    }
	}
	export class ChapterExport {
	    title: string;
	    markdown: string;
	    text: string;
	    headers: string[];
	    rows: string[][];
	    sheet: string;
	
	    static createFrom(source: any = {}) {
	        return new ChapterExport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.markdown = source["markdown"];
	        this.text = source["text"];
	        this.headers = source["headers"];
	        this.rows = source["rows"];
	        this.sheet = source["sheet"];
	    }
	}
	export class CollectionSearch {
	    entries: db.CollectionEntry[];
	    similar: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CollectionSearch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entries = this.convertValues(source["entries"], db.CollectionEntry);
	        this.similar = source["similar"];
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
	export class JourneyPin {
	    x: number;
	    y: number;
	    n: number;
	
	    static createFrom(source: any = {}) {
	        return new JourneyPin(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	        this.n = source["n"];
	    }
	}
	export class JourneyPicture {
	    png: string;
	    width: number;
	    height: number;
	    pins: JourneyPin[];
	    tiles: boolean;
	
	    static createFrom(source: any = {}) {
	        return new JourneyPicture(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.png = source["png"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.pins = this.convertValues(source["pins"], JourneyPin);
	        this.tiles = source["tiles"];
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
	
	export class LocationArticle {
	    html: string;
	    name: string;
	    lat: number;
	    lng: number;
	
	    static createFrom(source: any = {}) {
	        return new LocationArticle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.html = source["html"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lng = source["lng"];
	    }
	}
	export class MapPlace {
	    id: string;
	    name: string;
	    lat: number;
	    lng: number;
	
	    static createFrom(source: any = {}) {
	        return new MapPlace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lng = source["lng"];
	    }
	}
	export class StudySearch {
	    hits: db.StudyHit[];
	    similar: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StudySearch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hits = this.convertValues(source["hits"], db.StudyHit);
	        this.similar = source["similar"];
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
	export class VerseCompareRow {
	    bible: string;
	    text: string;
	    html: string;
	
	    static createFrom(source: any = {}) {
	        return new VerseCompareRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bible = source["bible"];
	        this.text = source["text"];
	        this.html = source["html"];
	    }
	}
	export class WorkspaceDoc {
	    kind: string;
	    name: string;
	    text: string;
	    image: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceDoc(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.text = source["text"];
	        this.image = source["image"];
	        this.path = source["path"];
	    }
	}
	export class WorkspaceNode {
	    id: string;
	    label: string;
	    dir?: boolean;
	    children?: WorkspaceNode[];
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.dir = source["dir"];
	        this.children = this.convertValues(source["children"], WorkspaceNode);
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

export namespace mcp_tools {
	
	export class Data {
	    tools: Record<string, string>;
	    elements: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new Data(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tools = source["tools"];
	        this.elements = source["elements"];
	    }
	}

}

export namespace notes {
	
	export class NoteHit {
	    key: string;
	    snippet: string;
	
	    static createFrom(source: any = {}) {
	        return new NoteHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.snippet = source["snippet"];
	    }
	}
	export class SyncReport {
	    uploaded: number;
	    downloaded: number;
	    removed: number;
	    conflicts: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uploaded = source["uploaded"];
	        this.downloaded = source["downloaded"];
	        this.removed = source["removed"];
	        this.conflicts = source["conflicts"];
	        this.error = source["error"];
	    }
	}
	export class SyncStatus {
	    configured: boolean;
	    connected: boolean;
	    message: string;
	    last_sync: string;
	    conflicts: number;
	
	    static createFrom(source: any = {}) {
	        return new SyncStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configured = source["configured"];
	        this.connected = source["connected"];
	        this.message = source["message"];
	        this.last_sync = source["last_sync"];
	        this.conflicts = source["conflicts"];
	    }
	}
	export class TopicNote {
	    name: string;
	    title: string;
	    rel_path: string;
	    snippet: string;
	
	    static createFrom(source: any = {}) {
	        return new TopicNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.title = source["title"];
	        this.rel_path = source["rel_path"];
	        this.snippet = source["snippet"];
	    }
	}

}

export namespace parser {
	
	export class BooksData {
	    abbrev: Record<string, any>;
	    chapters: Record<string, number>;
	    verses: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new BooksData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.abbrev = source["abbrev"];
	        this.chapters = source["chapters"];
	        this.verses = source["verses"];
	    }
	}
	export class ReadingPassage {
	    ref: string;
	    b: number;
	    c: number;
	    v: number;
	    chapter_only: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ReadingPassage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.chapter_only = source["chapter_only"];
	    }
	}

}

export namespace staticdata {
	
	export class BibleEvent {
	    year: string;
	    event: string;
	    reference: string;
	    linked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BibleEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.event = source["event"];
	        this.reference = source["reference"];
	        this.linked = source["linked"];
	    }
	}
	export class BibleName {
	    name: string;
	    meaning: string;
	
	    static createFrom(source: any = {}) {
	        return new BibleName(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.meaning = source["meaning"];
	    }
	}

}

export namespace update {
	
	export class Status {
	    state: string;
	    sha: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.sha = source["sha"];
	    }
	}

}

