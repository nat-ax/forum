package repository

import "strings"

func escapeLikeQuery(query string) string {
	replacer := strings.NewReplacer(
		"!", "!!",
		"%", "!%",
		"_", "!_",
	)

	return "%" + replacer.Replace(query) + "%"

}
