package enum

import (
	"iter"
)

type Collection = map[string]int
type Enum = map[string]Collection

type pair struct {
	key string
	get iter.Seq[string]
}

func Add(key string, get iter.Seq[string]) pair {
	return pair{key, get}
}

func Collect(pairs ...pair) Enum {
	m := Enum{}

	for _, pair := range pairs {
		count := Collection{}

		for v := range pair.get {
			count[v] += 1
		}

		m[pair.key] = count
	}

	return m
}
