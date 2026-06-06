package dtd

import (
	"log/slog"
	"regexp"
)

// quick and dirty entity regex
var entity = regexp.MustCompile(`<!ENTITY (.*) "(.*)">`)

// FindEntities uses a regex to find all custom entities in a DTD.
func FindEntities(data string) map[string]string {
	entities := map[string]string{}

	matches := entity.FindAllStringSubmatch(data, -1)

	for _, match := range matches {
		key, value := match[1], match[2]
		if prev, exists := entities[key]; exists {
			if value != prev {
				slog.Error("duplicate entity with different value", "key", key, "value", value, "prev", prev)
			} else {
				slog.Warn("duplicate entity with matching value", "key", key, "value", value)
			}
			// skip
			continue
		}

		entities[key] = value
	}

	return entities
}
