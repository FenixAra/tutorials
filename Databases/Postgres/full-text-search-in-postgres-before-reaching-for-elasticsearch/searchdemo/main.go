// searchdemo runs a full-text search against the posts table and falls back
// to a pg_trgm "did you mean" suggestion when nothing matches.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Hit struct {
	Slug    string
	Rank    float32
	Snippet string
}

const searchSQL = `
SELECT slug, ts_rank(search, q) AS rank,
       ts_headline('english', body, q, 'MaxFragments=1, MaxWords=18, MinWords=8') AS snippet
FROM posts, websearch_to_tsquery('english', $1) q
WHERE search @@ q
ORDER BY rank DESC
LIMIT $2`

const suggestSQL = `
SELECT word FROM search_words
WHERE word % $1
ORDER BY similarity(word, $1) DESC, ndoc DESC
LIMIT 1`

func search(ctx context.Context, db *pgxpool.Pool, query string, limit int) ([]Hit, error) {
	rows, err := db.Query(ctx, searchSQL, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []Hit
	for rows.Next() {
		var h Hit
		if err := rows.Scan(&h.Slug, &h.Rank, &h.Snippet); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

// suggest fixes each word of the query on its own, so "terrafrom imprt"
// becomes "terraform import".
func suggest(ctx context.Context, db *pgxpool.Pool, query string) (string, error) {
	words := strings.Fields(strings.ToLower(query))
	for i, w := range words {
		var best string
		err := db.QueryRow(ctx, suggestSQL, w).Scan(&best)
		if err == nil {
			words[i] = best
		}
	}
	return strings.Join(words, " "), nil
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: searchdemo <query>")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	query := strings.Join(os.Args[1:], " ")
	hits, err := search(ctx, db, query, 3)
	if err != nil {
		log.Fatal(err)
	}
	if len(hits) == 0 {
		fixed, _ := suggest(ctx, db, query)
		if fixed != strings.ToLower(query) {
			fmt.Printf("no results for %q, showing %q\n", query, fixed)
			hits, err = search(ctx, db, fixed, 3)
			if err != nil {
				log.Fatal(err)
			}
		}
	}
	for _, h := range hits {
		fmt.Printf("%.3f  %s\n       %s\n", h.Rank, h.Slug, strings.ReplaceAll(h.Snippet, "\n", " "))
	}
}
