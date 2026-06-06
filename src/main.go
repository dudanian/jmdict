package main

import (
	"encoding/json"
	"flag"
	"log/slog"
	"os"
	"strings"

	"github.com/dudanian/jmdict/src/jmdict"
	"github.com/dudanian/jmdict/src/kanjidic2"
)

type State struct {
	JMdict   string
	Kanjidic string

	Pretty bool
	Enum   bool
}

func main() {
	state := State{}

	flag.StringVar(&state.JMdict, "jmdict", "", "path to JMdict.xml")
	flag.StringVar(&state.Kanjidic, "kanjidic", "", "path to kanjidic2.xml")
	flag.BoolVar(&state.Pretty, "pretty", false, "pretty print json")
	flag.BoolVar(&state.Enum, "enum", false, "generate enum file")
	flag.Parse()

	state.Run()

}

func (s *State) Run() {

	if s.JMdict != "" {
		fname := s.JMdict

		data, err := os.ReadFile(fname)
		if err != nil {
			slog.Error("failed to read file", "err", err)
			os.Exit(1)
		}

		dict, err := jmdict.DecodeXml(data, false)
		if err != nil {
			slog.Error("failed to decode xml", "err", err)
			os.Exit(1)
		}

		if s.Enum {
			out := replaceExt(fname, ".enum.json")
			e := jmdict.Enum(dict.Entries)
			slog.Info("writing enums", "count", len(e))
			err = writeJson(out, e, s.Pretty)
		} else {
			out := replaceExt(fname, ".json")
			err = writeJson(out, &dict, s.Pretty)
		}
		if err != nil {
			slog.Error("failed to write file", "err", err)
			os.Exit(1)
		}
	}

	if s.Kanjidic != "" {
		fname := s.Kanjidic

		data, err := os.ReadFile(fname)
		if err != nil {
			slog.Error("failed to read file", "file", fname, "err", err)
			os.Exit(1)
		}

		dict, err := kanjidic2.DecodeXml(data)
		if err != nil {
			slog.Error("failed to decode xml", "file", fname, "err", err)
			os.Exit(1)
		}

		if s.Enum {
			out := replaceExt(fname, ".enum.json")
			e := kanjidic2.Enum(dict.Characters)
			slog.Info("writing enums", "count", len(e))
			err = writeJson(out, e, s.Pretty)
		} else {
			out := replaceExt(fname, ".json")
			err = writeJson(out, &dict, s.Pretty)
		}
		if err != nil {
			slog.Error("failed to write file", "err", err)
			os.Exit(1)
		}
	}
}

func replaceExt(path string, ext string) string {
	return strings.TrimSuffix(path, ".xml") + ext
}

func writeJson(fname string, val any, pretty bool) error {
	var data []byte
	var err error

	if pretty {
		data, err = json.MarshalIndent(val, "", " ")
	} else {
		data, err = json.Marshal(val)
	}
	if err != nil {
		return err
	}

	return os.WriteFile(fname, data, 0o644)
}
