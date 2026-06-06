package kanjidic2

import (
	"bytes"
	"encoding/xml"
	"log/slog"

	"github.com/dudanian/jmdict/src/kanjidic2/dtd"
)

func DecodeXml(data []byte) (Kanjidic2, error) {
	d := xml.NewDecoder(bytes.NewReader(data))

	in := dtd.Kanjidic2{}
	err := d.Decode(&in)
	if err != nil {
		return Kanjidic2{}, err
	}

	return FromXml(in)
}

func FromXml(data dtd.Kanjidic2) (Kanjidic2, error) {
	dest := Kanjidic2{}

	for _, c := range data.Characters {
		strokes, miscounts := splitStrokes(&c)
		radical, nelson := findRadicals(c.Radical.Values)

		entry := Character{
			Literal:   c.Literal,
			Strokes:   strokes,
			Miscounts: miscounts,
			Radical:   radical,
			Nelson:    nelson,
			Grade:     c.Misc.Grade,
			Freq:      c.Misc.Freq,
			JLPT:      c.Misc.JLPT,

			Entries:  buildEntries(c.ReadingMeaning.Values),
			Nanori:   c.ReadingMeaning.Nanori,
			RadNames: c.Misc.RadNames,

			Codepoints:   buildCodepoints(c.Codepoint.Values),
			Dictionaries: buildDictionaries(c.DicNumber.Values),
			Variants:     buildVariants(c.Misc.Variants),
			Queries:      buildQueries(c.QueryCode.QCodes),
		}

		dest.Characters = append(dest.Characters, entry)
	}

	return dest, nil
}

func splitStrokes(c *dtd.Character) (int, []int) {
	if len(c.Misc.StrokeCounts) > 1 {
		return c.Misc.StrokeCounts[0], c.Misc.StrokeCounts[1:len(c.Misc.StrokeCounts)]
	} else {
		return c.Misc.StrokeCounts[0], nil
	}
}

func buildEntries(values []dtd.RMGroup) []Entry {
	res := []Entry{}

	for _, g := range values {
		e := Entry{}

		for _, r := range g.Readings {
			switch r.Type {
			case "ja_on":
				e.Onyomi = append(e.Onyomi, r.Value)
			case "ja_kun":
				e.Kunyomi = append(e.Kunyomi, r.Value)
			default:
				// nothing
			}
		}

		for _, m := range g.Meanings {
			if m.Lang == "" {
				e.Meanings = append(e.Meanings, m.Value)
			} else {
				if e.Foreign == nil {
					e.Foreign = map[string][]string{}
				}
				e.Foreign[m.Lang] = append(e.Foreign[m.Lang], m.Value)
			}
		}

		res = append(res, e)
	}

	return res
}

func buildCodepoints(values []dtd.CPValue) map[string]string {
	m := map[string]string{}

	for _, kv := range values {
		prev, exists := m[kv.Type]
		if exists {
			slog.Warn("existing codepoint", "key", kv.Type, "value", kv.Value, "prev", prev)
			continue
		}

		m[kv.Type] = kv.Value
	}

	return m
}

func findRadicals(values []dtd.RadValue) (int, int) {
	radical := 0
	nelson := 0

	for _, kv := range values {
		switch kv.Type {
		case "classical":
			if radical != 0 {
				slog.Warn("duplicate classical radical", "radical", kv.Value)
				continue
			}

			radical = kv.Value
		case "nelson_c":
			if nelson != 0 {
				slog.Warn("duplicate nelson radical", "radical", kv.Value)
				continue
			}

			nelson = kv.Value
		default:
			slog.Warn("unknown radical type", "type", kv.Type)
		}
	}

	return radical, nelson
}

func buildDictionaries(values []dtd.DicRef) map[string]string {
	m := map[string]string{}

	for _, kv := range values {
		prev, exists := m[kv.Type]
		if exists {
			slog.Warn("existing dictionary", "key", kv.Type, "value", kv.Value, "prev", prev)
			continue
		}

		m[kv.Type] = kv.Value
	}

	return m
}

func buildVariants(values []dtd.Variant) []Variant {
	s := []Variant{}

	for _, kv := range values {
		s = append(s, Variant{
			Type:  kv.Type,
			Value: kv.Value,
		})
	}

	return s
}

func buildQueries(values []dtd.QCode) []Query {
	s := []Query{}

	for _, kv := range values {
		s = append(s, Query{
			Type:     kv.Type,
			Value:    kv.Value,
			Misclass: kv.SkipMisclass,
		})
	}

	return s
}
