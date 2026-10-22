package repository

import (
	"fmt"
	"strings"
)

func escapeLikeQuery(query string) string {
	replacer := strings.NewReplacer(
		"!", "!!",
		"%", "!%",
		"_", "!_",
	)

	return "%" + replacer.Replace(query) + "%"
}

// postOrderByQueryClause returns the SQL ORDER BY clause corresponding to sortBy.
// It supports:
//   - "date-asc": oldest posts first.
//   - "rating-desc": highest net rating (likes minus dislikes) first.
//   - "rating-asc": lowest net rating first.
//   - default: newest posts first ("date-desc").
//
// Posts with equal rating are sorted by newest creation date first.
func postOrderByQueryClause(sortBy string) string {
	switch sortBy {
	case "date-asc":
		return "ORDER BY p.created_at ASC, p.id ASC"
	case "rating-desc":
		return `ORDER BY
			COALESCE((SELECT SUM(pv.vote) FROM post_votes pv WHERE pv.post_id = p.id), 0) DESC,
			p.created_at DESC,
			p.id DESC`
	case "rating-asc":
		return `ORDER BY
			COALESCE((SELECT SUM(pv.vote) FROM post_votes pv WHERE pv.post_id = p.id), 0) ASC,
			p.created_at DESC,
			p.id DESC`
	default:
		return "ORDER BY p.created_at DESC, p.id DESC"
	}
}

// OffsetLimitClause returns SQL for LIMIT and OFFSET that works with SQLITE.
// The function uses sprintf to make the statement and takes only int64 number inputs.
//
//	"LIMIT ? OFFSET ?"
func resultsOffsetLimitClause(limit, offset int64) string {
	if limit < 0 || limit > 1000 {
		limit = 11
	}

	if offset < 0 {
		offset = 0
	}

	return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
}
