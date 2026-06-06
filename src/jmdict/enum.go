package jmdict

import (
	"github.com/dudanian/jmdict/src/enum"
)

func Enum(entries []Entry) enum.Enum {
	return enum.Collect(
		enum.Add("kanji.info", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Kanji {
					for _, v := range k.Info {
						if !yield(v) {
							return
						}
					}
				}
			}
		}),
		enum.Add("kanji.pri", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Kanji {
					for _, v := range k.Priority {
						if !yield(v) {
							return
						}
					}
				}
			}
		}),

		enum.Add("reading.info", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Reading {
					for _, v := range k.Info {
						if !yield(v) {
							return
						}
					}
				}
			}
		}),
		enum.Add("reading.pri", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Reading {
					for _, v := range k.Priority {
						if !yield(v) {
							return
						}
					}
				}
			}
		}),

		enum.Add("sense.pos", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Sense {
					for _, v := range k.Pos {
						if !yield(v) {
							return
						}
					}
				}
			}
		}),
		enum.Add("sense.field", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Sense {
					for _, v := range k.Field {
						if !yield(v) {
							return
						}
					}
				}
			}
		}),
		enum.Add("sense.misc", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Sense {
					for _, v := range k.Misc {
						if !yield(v) {
							return
						}
					}
				}
			}
		}),
		enum.Add("sense.dial", func(yield func(string) bool) {
			for _, e := range entries {
				for _, k := range e.Sense {
					for _, v := range k.Dialect {
						if !yield(v) {
							return
						}
					}
				}
			}
		}),
		enum.Add("sense.source.lang", func(yield func(string) bool) {
			for _, e := range entries {
				for _, s := range e.Sense {
					for _, so := range s.Source {
						if !yield(so.Lang) {
							return
						}
					}
				}
			}
		}),
		enum.Add("sense.gloss.lang", func(yield func(string) bool) {
			for _, e := range entries {
				for _, s := range e.Sense {
					for _, so := range s.Gloss {
						if !yield(so.Lang) {
							return
						}
					}
				}
			}
		}),
		enum.Add("sense.gloss.type", func(yield func(string) bool) {
			for _, e := range entries {
				for _, s := range e.Sense {
					for _, so := range s.Gloss {
						if !yield(so.Type) {
							return
						}
					}
				}
			}
		}),
	)
}
