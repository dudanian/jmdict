// Package jmdict provides Go struct definitions for the JMdict XML format.
//
// Generated from the JMdict DTD (Version 1.09).
package jmdict

type JMdict struct {
	Entries []Entry `json:"entry"`
}

type Entry struct {
	Sequence int       `json:"sequence"`
	Kanji    []Kanji   `json:"kanji,omitempty"` // sometimes 0
	Reading  []Reading `json:"reading"`         // at least 1
	Sense    []Sense   `json:"sense"`           // at least 1
}

type Kanji struct {
	Keb      string   `json:"keb"`            // the kanji element
	Info     []string `json:"info,omitempty"` // coded
	Priority []string `json:"pri,omitempty"`  // coded
}

type Reading struct {
	Reb      string   `json:"reb"`                // the reading element
	NoKanji  bool     `json:"no_kanji,omitempty"` // not a true reading of kanji
	RestrK   []string `json:"restr_k,omitempty"`  // restricted keb
	Info     []string `json:"info,omitempty"`     // coded
	Priority []string `json:"pri,omitempty"`      // coded
}

type Sense struct {
	RestrK  []string `json:"restr_k,omitempty"` // restricted keb
	RestrR  []string `json:"restr_r,omitempty"` // restricted reb
	Pos     []string `json:"pos,omitempty"`     // coded; usually applies to later senses
	Xref    []string `json:"xref,omitempty"`    // ref keb/reb in another entry ('・' delimited)
	Ant     []string `json:"ant,omitempty"`     // antonym keb/reb
	Field   []string `json:"field,omitempty"`   // coded
	Misc    []string `json:"misc,omitempty"`    // coded; usually applies to later senses
	Info    []string `json:"info,omitempty"`    // additional info string
	Dialect []string `json:"dial,omitempty"`    // coded
	Source  []Source `json:"source,omitempty"`  // source words / languages
	Gloss   []Gloss  `json:"gloss,omitempty"`   // glosses / meanings
}

type Source struct {
	Lang  string `json:"lang,omitempty"`  // source language (default eng)
	Wasei bool   `json:"wasei,omitempty"` // japanese creation
	Value string `json:"value,omitempty"` // source word
}

type Gloss struct {
	Lang  string `json:"lang,omitempty"` // source language (default eng)
	Type  string `json:"type,omitempty"` // lit | fig | expl
	Value string `json:"value"`
}
