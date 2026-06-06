package jmdict

import (
	"bytes"
	"encoding/xml"

	"github.com/dudanian/jmdict/src/jmdict/dtd"
)

func DecodeXml(data []byte, expand bool) (JMdict, error) {
	custom := dtd.FindEntities(string(data))
	if !expand {
		// use key as the entity value, essentially removes the & and ;
		for k := range custom {
			custom[k] = k
		}
	}

	d := xml.NewDecoder(bytes.NewReader(data))
	d.Entity = custom

	val := dtd.JMdict{}
	err := d.Decode(&val)
	if err != nil {
		return JMdict{}, err
	}

	return FromXml(val)
}

func FromXml(data dtd.JMdict) (JMdict, error) {
	dict := JMdict{}

	for _, e := range data.Entries {
		_ = e
		entry := Entry{
			Sequence: e.Sequence,
			Kanji:    mapKanji(e.Kanji),
			Reading:  mapReading(e.Reading),
			Sense:    mapSense(e.Sense),
		}

		dict.Entries = append(dict.Entries, entry)
	}

	return dict, nil
}

func mapKanji(values []dtd.KanjiEle) []Kanji {
	s := []Kanji{}

	for _, v := range values {
		s = append(s, Kanji{
			Keb:      v.Keb,
			Info:     v.KeInf,
			Priority: v.KePri,
		})
	}

	return s

}

func mapReading(values []dtd.ReadEle) []Reading {
	s := []Reading{}

	for _, v := range values {
		s = append(s, Reading{
			Reb:      v.Reb,
			NoKanji:  v.ReNoKanji != nil,
			RestrK:   v.ReRestr,
			Info:     v.ReInf,
			Priority: v.RePri,
		})
	}

	return s
}

func mapSense(values []dtd.Sense) []Sense {
	s := []Sense{}

	for _, v := range values {
		s = append(s, Sense{
			RestrK:  v.StagK,
			RestrR:  v.StagR,
			Pos:     v.Pos,
			Xref:    v.Xref,
			Ant:     v.Ant,
			Field:   v.Field,
			Misc:    v.Misc,
			Info:    v.SInf,
			Dialect: v.Dial,
			Source:  mapSource(v.LSource),
			Gloss:   mapGloss(v.Gloss),
		})
	}

	return s
}

func mapSource(values []dtd.LSource) []Source {
	s := []Source{}

	for _, v := range values {
		s = append(s, Source{
			Lang:  v.Lang,
			Wasei: v.Wasei != "",
			Value: v.Value,
		})
	}

	return s
}

func mapGloss(values []dtd.Gloss) []Gloss {
	s := []Gloss{}

	for _, v := range values {
		s = append(s, Gloss{
			Lang:  v.Lang,
			Type:  v.Type,
			Value: v.Value,
		})
	}

	return s
}
