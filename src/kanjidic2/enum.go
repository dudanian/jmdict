package kanjidic2

import (
	"github.com/dudanian/jmdict/src/enum"
)

func Enum(entries []Character) enum.Enum {
	return enum.Collect(
		enum.Add("entries.lang", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Entries {
					for k := range k.Foreign {
						if !yield(k) {
							return
						}
					}
				}
			}
		}),
		enum.Add("codepoints.type", func(yield func(string) bool) {
			for _, e := range entries {
				for v := range e.Codepoints {
					if !yield(v) {
						return
					}
				}
			}
		}),
		enum.Add("dictionaries.type", func(yield func(string) bool) {
			for _, e := range entries {
				for v := range e.Dictionaries {
					if !yield(v) {
						return
					}
				}
			}
		}),
		enum.Add("variants.type", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Variants {
					if !yield(k.Type) {
						return
					}
				}
			}
		}),
		enum.Add("queries.type", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Queries {
					if !yield(k.Type) {
						return
					}
				}
			}
		}),
	)
}
