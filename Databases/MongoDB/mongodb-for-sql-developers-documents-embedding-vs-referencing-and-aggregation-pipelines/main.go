package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Author struct {
	ID       int64  `bson:"_id"`
	Name     string `bson:"name"`
	Email    string `bson:"email"`
	Comments int    `bson:"comment_count"`
}

type Comment struct {
	Name string    `bson:"name"`
	Body string    `bson:"body"`
	At   time.Time `bson:"at"`
}

// Post embeds tags and comments (owned by the post, read with it, bounded)
// and references the author (shared by many posts, changes on its own).
type Post struct {
	ID          int64     `bson:"_id"`
	AuthorID    int64     `bson:"author_id"`
	Title       string    `bson:"title"`
	Tags        []string  `bson:"tags"`
	PublishedAt time.Time `bson:"published_at"`
	Comments    []Comment `bson:"comments"`
}

func main() {
	ctx := context.Background()
	client, err := mongo.Connect(options.Client().ApplyURI(os.Getenv("MONGO_URI")))
	check(err)
	defer client.Disconnect(ctx)

	db := client.Database("blog")
	check(db.Drop(ctx))
	authors, posts := db.Collection("authors"), db.Collection("posts")

	// Insert: the rows from four SQL tables become two collections.
	_, err = authors.InsertMany(ctx, []Author{
		{ID: 1, Name: "Aravindhan", Email: "ara@example.com"},
		{ID: 2, Name: "Guest Writer", Email: "guest@example.com"},
	})
	check(err)
	day := func(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }
	_, err = posts.InsertMany(ctx, []Post{
		{ID: 10, AuthorID: 1, Title: "MongoDB setup in AWS instance", Tags: []string{"mongodb", "aws"},
			PublishedAt: day("2019-09-13"), Comments: []Comment{
				{Name: "ravi", Body: "Which port did you use?", At: day("2019-09-14")},
				{Name: "meena", Body: "Worked on Ubuntu too", At: day("2019-09-20")}}},
		{ID: 11, AuthorID: 1, Title: "Golang: Connecting to postgres using ssl", Tags: []string{"golang", "postgres"},
			PublishedAt: day("2021-02-10"), Comments: []Comment{}},
		{ID: 12, AuthorID: 2, Title: "Indexes in MongoDB", Tags: []string{"mongodb"},
			PublishedAt: day("2026-12-01"), Comments: []Comment{{Name: "ravi", Body: "Nice one", At: day("2026-12-02")}}},
	})
	check(err)

	// Indexes: unique email, compound (author, newest first), multikey on tags.
	_, err = authors.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)})
	check(err)
	_, err = posts.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "author_id", Value: 1}, {Key: "published_at", Value: -1}}},
		{Keys: bson.D{{Key: "tags", Value: 1}, {Key: "published_at", Value: -1}}},
	})
	check(err)

	// The unique index behaves like the SQL UNIQUE constraint.
	_, err = authors.InsertOne(ctx, Author{ID: 3, Name: "Copy", Email: "ara@example.com"})
	fmt.Println("duplicate email is a duplicate key error:", mongo.IsDuplicateKeyError(err))

	// WHERE tag = 'mongodb' ORDER BY published_at DESC
	cur, err := posts.Find(ctx, bson.D{{Key: "tags", Value: "mongodb"}},
		options.Find().SetSort(bson.D{{Key: "published_at", Value: -1}}).
			SetProjection(bson.D{{Key: "title", Value: 1}, {Key: "_id", Value: 0}}))
	check(err)
	var titles []bson.M
	check(cur.All(ctx, &titles))
	fmt.Println("tagged mongodb:", titles)

	// Did it use the index? Same idea as EXPLAIN in Postgres.
	var plan explainResult
	check(db.RunCommand(ctx, bson.D{
		{Key: "explain", Value: bson.D{
			{Key: "find", Value: "posts"},
			{Key: "filter", Value: bson.D{{Key: "tags", Value: "mongodb"}}},
			{Key: "sort", Value: bson.D{{Key: "published_at", Value: -1}}},
		}},
		{Key: "verbosity", Value: "queryPlanner"},
	}).Decode(&plan))
	fmt.Println("winning plan:", plan.QueryPlanner.WinningPlan.stages())

	// The SQL join query as an aggregation pipeline.
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "tags", Value: "mongodb"}}}},
		{{Key: "$sort", Value: bson.D{{Key: "published_at", Value: -1}}}},
		{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "authors"},
			{Key: "localField", Value: "author_id"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "author"},
		}}},
		{{Key: "$unwind", Value: "$author"}},
		{{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 0},
			{Key: "title", Value: 1},
			{Key: "author", Value: "$author.name"},
			{Key: "comments", Value: bson.D{{Key: "$size", Value: "$comments"}}},
		}}},
	}
	printAgg(ctx, posts, "posts tagged mongodb with author:", pipeline)

	// GROUP BY tag
	printAgg(ctx, posts, "posts per tag:", mongo.Pipeline{
		{{Key: "$unwind", Value: "$tags"}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tags"},
			{Key: "posts", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "posts", Value: -1}, {Key: "_id", Value: 1}}}},
	})

	// A multi-document transaction: add a comment and bump the author's
	// counter together. Needs a replica set (or mongos).
	sess, err := client.StartSession()
	check(err)
	defer sess.EndSession(ctx)
	_, err = sess.WithTransaction(ctx, func(ctx context.Context) (any, error) {
		if _, err := posts.UpdateByID(ctx, int64(11), bson.D{{Key: "$push", Value: bson.D{
			{Key: "comments", Value: Comment{Name: "kumar", Body: "Thanks", At: time.Now()}}}}}); err != nil {
			return nil, err
		}
		return authors.UpdateByID(ctx, int64(1), bson.D{{Key: "$inc", Value: bson.D{{Key: "comment_count", Value: 1}}}})
	})
	fmt.Println("transaction error:", err)

	var a Author
	check(authors.FindOne(ctx, bson.D{{Key: "_id", Value: 1}}).Decode(&a))
	fmt.Printf("author 1 comment_count=%d\n", a.Comments)
}

func printAgg(ctx context.Context, c *mongo.Collection, label string, p mongo.Pipeline) {
	cur, err := c.Aggregate(ctx, p)
	check(err)
	var out []bson.M
	check(cur.All(ctx, &out))
	b, _ := json.Marshal(out)
	fmt.Println(label, string(b))
}

// The bits of explain output we need. Decoding into bson.M only works for
// the top level: nested documents come back as bson.D in driver v2.
type planNode struct {
	Stage      string    `bson:"stage"`
	IndexName  string    `bson:"indexName"`
	InputStage *planNode `bson:"inputStage"`
	QueryPlan  *planNode `bson:"queryPlan"` // set when the SBE engine is used
}

type explainResult struct {
	QueryPlanner struct {
		WinningPlan planNode `bson:"winningPlan"`
	} `bson:"queryPlanner"`
}

// stages walks the plan tree and returns the stage names, top first.
func (n planNode) stages() []string {
	if n.QueryPlan != nil {
		return n.QueryPlan.stages()
	}
	var out []string
	for p := &n; p != nil; p = p.InputStage {
		s := p.Stage
		if p.IndexName != "" {
			s += "(" + p.IndexName + ")"
		}
		out = append(out, s)
	}
	return out
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
