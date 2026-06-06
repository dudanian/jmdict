// Package kanjidic2.dtd provides Go struct definitions
// generated from the KANJIDIC2 DTD (Version 1.6).
package dtd

import "encoding/xml"

// <!ELEMENT kanjidic2 (header,character*)>
type Kanjidic2 struct {
	XMLName    xml.Name    `xml:"kanjidic2"`
	Header     Header      `xml:"header"`
	Characters []Character `xml:"character"`
}

// <!ELEMENT header (file_version,database_version,date_of_creation)>
type Header struct {
	XMLName         xml.Name `xml:"header"`
	FileVersion     string   `xml:"file_version"`     // <!ELEMENT file_version (#PCDATA)>
	DatabaseVersion string   `xml:"database_version"` // <!ELEMENT database_version (#PCDATA)>
	DateOfCreation  string   `xml:"date_of_creation"` // <!ELEMENT date_of_creation (#PCDATA)>
}

// <!ELEMENT character (literal,codepoint, radical, misc, dic_number?, query_code?, reading_meaning?)>
type Character struct {
	XMLName        xml.Name       `xml:"character"`
	Literal        string         `xml:"literal"` // <!ELEMENT literal (#PCDATA)>
	Codepoint      Codepoint      `xml:"codepoint"`
	Radical        Radical        `xml:"radical"`
	Misc           Misc           `xml:"misc"`
	DicNumber      DicNumber      `xml:"dic_number"`
	QueryCode      QueryCode      `xml:"query_code"`
	ReadingMeaning ReadingMeaning `xml:"reading_meaning"`
}

// <!ELEMENT codepoint (cp_value+)>
type Codepoint struct {
	XMLName xml.Name  `xml:"codepoint"`
	Values  []CPValue `xml:"cp_value"`
}

// <!ELEMENT cp_value (#PCDATA)>
// <!ATTLIST cp_value cp_type CDATA #REQUIRED>
type CPValue struct {
	XMLName xml.Name `xml:"cp_value"`
	Type    string   `xml:"cp_type,attr"`
	Value   string   `xml:",chardata"`
}

// <!ELEMENT radical (rad_value+)>
type Radical struct {
	XMLName xml.Name   `xml:"radical"`
	Values  []RadValue `xml:"rad_value"`
}

// <!ELEMENT rad_value (#PCDATA)>
// <!ATTLIST rad_value rad_type CDATA #REQUIRED>
type RadValue struct {
	XMLName xml.Name `xml:"rad_value"`
	Type    string   `xml:"rad_type,attr"`
	Value   int      `xml:",chardata"`
}

// <!ELEMENT misc (grade?, stroke_count+, variant*, freq?, rad_name*,jlpt?)>
type Misc struct {
	XMLName      xml.Name  `xml:"misc"`
	Grade        int       `xml:"grade,omitempty"` // <!ELEMENT grade (#PCDATA)>
	StrokeCounts []int     `xml:"stroke_count"`    // <!ELEMENT stroke_count (#PCDATA)>
	Variants     []Variant `xml:"variant"`
	Freq         int       `xml:"freq,omitempty"` // <!ELEMENT freq (#PCDATA)>
	RadNames     []string  `xml:"rad_name"`       // <!ELEMENT rad_name (#PCDATA)>
	JLPT         int       `xml:"jlpt,omitempty"` // <!ELEMENT jlpt (#PCDATA)>
}

// <!ELEMENT variant (#PCDATA)>
// <!ATTLIST variant var_type CDATA #REQUIRED>
type Variant struct {
	XMLName xml.Name `xml:"variant"`
	Type    string   `xml:"var_type,attr"`
	Value   string   `xml:",chardata"`
}

// <!ELEMENT dic_number (dic_ref+)>
type DicNumber struct {
	XMLName xml.Name `xml:"dic_number"`
	Values  []DicRef `xml:"dic_ref"`
}

// <!ELEMENT dic_ref (#PCDATA)>
// <!ATTLIST dic_ref dr_type CDATA #REQUIRED>
// <!ATTLIST dic_ref m_vol CDATA #IMPLIED>
// <!ATTLIST dic_ref m_page CDATA #IMPLIED>
type DicRef struct {
	XMLName       xml.Name `xml:"dic_ref"`
	Type          string   `xml:"dr_type,attr"`
	MorohashiVol  string   `xml:"m_vol,attr"`
	MorohashiPage string   `xml:"m_page,attr"`
	Value         string   `xml:",chardata"`
}

// <!ELEMENT query_code (q_code+)>
type QueryCode struct {
	XMLName xml.Name `xml:"query_code"`
	QCodes  []QCode  `xml:"q_code"`
}

// <!ELEMENT q_code (#PCDATA)>
// <!ATTLIST q_code qc_type CDATA #REQUIRED>
// <!ATTLIST q_code skip_misclass CDATA #IMPLIED>
type QCode struct {
	XMLName      xml.Name `xml:"q_code"`
	Type         string   `xml:"qc_type,attr"`
	SkipMisclass string   `xml:"skip_misclass,attr"`
	Value        string   `xml:",chardata"`
}

// <!ELEMENT reading_meaning (rmgroup*, nanori*)>
type ReadingMeaning struct {
	XMLName xml.Name  `xml:"reading_meaning"`
	Values  []RMGroup `xml:"rmgroup"`
	Nanori  []string  `xml:"nanori"`
}

// <!ELEMENT rmgroup (reading*, meaning*)>
type RMGroup struct {
	XMLName  xml.Name  `xml:"rmgroup"`
	Readings []Reading `xml:"reading"`
	Meanings []Meaning `xml:"meaning"`
}

// <!ELEMENT reading (#PCDATA)>
// <!ATTLIST reading r_type CDATA #REQUIRED>
// <!ATTLIST reading on_type CDATA #IMPLIED>
// <!ATTLIST reading r_status CDATA #IMPLIED>
type Reading struct {
	XMLName xml.Name `xml:"reading"`
	Type    string   `xml:"r_type,attr"`
	OnType  string   `xml:"on_type,attr"`  // unused
	RStatus string   `xml:"r_status,attr"` // unused
	Value   string   `xml:",chardata"`
}

// <!ELEMENT meaning (#PCDATA)>
// <!ATTLIST meaning m_lang CDATA #IMPLIED>
type Meaning struct {
	XMLName xml.Name `xml:"meaning"`
	Lang    string   `xml:"m_lang,attr"`
	Value   string   `xml:",chardata"`
}
