package kanjidic2

type Kanjidic2 struct {
	Characters []Character `json:"characters"`
}

type Character struct {
	Literal   string `json:"literal"`             // UTF-8 encoded character
	Strokes   int    `json:"strokes"`             // accepted stroke count
	Miscounts []int  `json:"miscounts,omitempty"` // common stroke miscounts
	Radical   int    `json:"radical"`             // classic radical 1-214
	Nelson    int    `json:"nelson,omitempty"`    // nelson radical 1-214 (when different)
	Grade     int    `json:"grade,omitempty"`     // kanji grade level 1-10
	Freq      int    `json:"freq,omitempty"`      // frequency of use ranking 1-2500
	JLPT      int    `json:"jlpt,omitempty"`      // (former) jlpt test level 1-4

	Entries  []Entry  `json:"entries,omitempty"`   // reading/meaning entries
	Nanori   []string `json:"nanori,omitempty"`    // name-only readings
	RadNames []string `json:"rad_names,omitempty"` // radical names (only if radical)

	Codepoints   map[string]string `json:"codepoints"`             // codepoints in jis/unicode
	Dictionaries map[string]string `json:"dictionaries,omitempty"` // associated dictionary references
	Variants     []Variant         `json:"variants,omitempty"`     // cross-references to other entries
	Queries      []Query           `json:"queries,omitempty"`      // lookup queries
}

type Variant struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type Query struct {
	Type     string `json:"type"`
	Value    string `json:"value"`
	Misclass string `json:"misclass,omitempty"`
}

type Entry struct {
	Onyomi   []string            `json:"onyomi,omitempty"`
	Kunyomi  []string            `json:"kunyomi,omitempty"`
	Meanings []string            `json:"meanings,omitempty"` // english meanings
	Foreign  map[string][]string `json:"foreign,omitempty"`  // foreign meanings by lang
}
