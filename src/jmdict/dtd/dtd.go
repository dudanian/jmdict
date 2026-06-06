// Package jmdict_xml provides Go struct definitions
// generated from the JMdict DTD (Version 1.09).
package dtd

import "encoding/xml"

// <!ELEMENT JMdict (entry*)>
type JMdict struct {
	XMLName xml.Name `xml:"JMdict"`
	Entries []Entry  `xml:"entry"`
}

// <!ELEMENT entry (ent_seq, k_ele*, r_ele+, sense+)>
type Entry struct {
	XMLName  xml.Name   `xml:"entry"`
	Sequence int        `xml:"ent_seq"` // <!ELEMENT ent_seq (#PCDATA)>
	Kanji    []KanjiEle `xml:"k_ele"`
	Reading  []ReadEle  `xml:"r_ele"`
	Sense    []Sense    `xml:"sense"`
}

// <!ELEMENT k_ele (keb, ke_inf*, ke_pri*)>
type KanjiEle struct {
	XMLName xml.Name `xml:"k_ele"`
	Keb     string   `xml:"keb"`    // <!ELEMENT keb (#PCDATA)>
	KeInf   []string `xml:"ke_inf"` // <!ELEMENT ke_inf (#PCDATA)>
	KePri   []string `xml:"ke_pri"` // <!ELEMENT ke_pri (#PCDATA)>
}

// <!ELEMENT r_ele (reb, re_nokanji?, re_restr*, re_inf*, re_pri*)>
type ReadEle struct {
	XMLName   xml.Name `xml:"r_ele"`
	Reb       string   `xml:"reb"`        // <!ELEMENT reb (#PCDATA)>
	ReNoKanji *string  `xml:"re_nokanji"` // <!ELEMENT re_nokanji (#PCDATA)>
	ReRestr   []string `xml:"re_restr"`   // <!ELEMENT re_restr (#PCDATA)>
	ReInf     []string `xml:"re_inf"`     // <!ELEMENT re_inf (#PCDATA)>
	RePri     []string `xml:"re_pri"`     // <!ELEMENT re_pri (#PCDATA)>
}

// <!ELEMENT sense (stagk*, stagr*, pos*, xref*, ant*, field*, misc*, s_inf*, lsource*, dial*, gloss*, example*)>
type Sense struct {
	XMLName xml.Name  `xml:"sense"`
	StagK   []string  `xml:"stagk"` // <!ELEMENT stagk (#PCDATA)>
	StagR   []string  `xml:"stagr"` // <!ELEMENT stagr (#PCDATA)>
	Pos     []string  `xml:"pos"`   // <!ELEMENT pos (#PCDATA)>
	Xref    []string  `xml:"xref"`  // <!ELEMENT xref (#PCDATA)*>
	Ant     []string  `xml:"ant"`   // <!ELEMENT ant (#PCDATA)*>
	Field   []string  `xml:"field"` // <!ELEMENT field (#PCDATA)>
	Misc    []string  `xml:"misc"`  // <!ELEMENT misc (#PCDATA)>
	SInf    []string  `xml:"s_inf"` // <!ELEMENT s_inf (#PCDATA)>
	LSource []LSource `xml:"lsource"`
	Dial    []string  `xml:"dial"` // <!ELEMENT dial (#PCDATA)>
	Gloss   []Gloss   `xml:"gloss"`
	Example []Example `xml:"example"`
}

// <!ELEMENT lsource (#PCDATA)>
// <!ATTLIST lsource xml:lang CDATA "eng">
// <!ATTLIST lsource ls_type CDATA #IMPLIED>
// <!ATTLIST lsource ls_wasei CDATA #IMPLIED>
type LSource struct {
	XMLName xml.Name `xml:"lsource"`
	Lang    string   `xml:"lang,attr"`
	Type    string   `xml:"ls_type,attr"`
	Wasei   string   `xml:"ls_wasei,attr"`
	Value   string   `xml:",chardata"`
}

// <!ELEMENT gloss (#PCDATA | pri)*>
// <!ATTLIST gloss xml:lang CDATA "eng">
// <!ATTLIST gloss g_gend CDATA #IMPLIED>
// <!ATTLIST gloss g_type CDATA #IMPLIED>
type Gloss struct {
	XMLName xml.Name `xml:"gloss"`
	Lang    string   `xml:"lang,attr"`
	Gender  string   `xml:"g_gend,attr"`
	Type    string   `xml:"g_type,attr"`
	Pri     []string `xml:"pri"` // <!ELEMENT pri (#PCDATA)>
	Value   string   `xml:",chardata"`
}

// <!ELEMENT example (ex_srce,ex_text,ex_sent+)>
type Example struct {
	XMLName xml.Name `xml:"example"`
	Source  ExSource `xml:"ex_srce"`
	Text    string   `xml:"ex_text"` // <!ELEMENT ex_text (#PCDATA)>
	Sent    []ExSent `xml:"ex_sent"`
}

// <!ELEMENT ex_srce (#PCDATA)>
// <!ATTLIST ex_srce exsrc_type CDATA #IMPLIED>
type ExSource struct {
	XMLName    xml.Name `xml:"ex_srce"`
	SourceType string   `xml:"exsrc_type,attr"`
	Value      string   `xml:",chardata"`
}

// <!ELEMENT ex_sent (#PCDATA)>
// <!ATTLIST ex_sent xml:lang CDATA "eng">
type ExSent struct {
	XMLName xml.Name `xml:"ex_sent"`
	Lang    string   `xml:"lang,attr"`
	Value   string   `xml:",chardata"`
}
