package chromem

import (
	"context"
	"slices"
	"testing"
)

func TestCollectionAddDocumentCopiesSuppliedEmbedding(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name  string
		scale float32
	}{
		{name: "normalized", scale: 1},
		{name: "needs normalization", scale: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			db, err := NewPersistentDB(dir, false)
			if err != nil {
				t.Fatal(err)
			}
			collection, err := db.CreateCollection("reuse", nil, nil)
			if err != nil {
				t.Fatal(err)
			}

			buf := []float32{tc.scale, 0}
			if err := collection.AddDocument(ctx, Document{ID: "first", Embedding: buf}); err != nil {
				t.Fatal(err)
			}
			buf[0], buf[1] = 0, tc.scale
			if err := collection.AddDocument(ctx, Document{ID: "second", Embedding: buf}); err != nil {
				t.Fatal(err)
			}

			reopened, err := NewPersistentDB(dir, false)
			if err != nil {
				t.Fatal(err)
			}
			persisted, err := reopened.GetCollection("reuse", nil).GetByID(ctx, "first")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(persisted.Embedding, []float32{1, 0}) {
				t.Fatalf("persisted first embedding = %v, want [1 0]", persisted.Embedding)
			}

			first, err := collection.GetByID(ctx, "first")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(first.Embedding, persisted.Embedding) {
				t.Fatalf("first embedding in memory = %v, persisted = %v", first.Embedding, persisted.Embedding)
			}
			results, err := collection.QueryEmbedding(ctx, []float32{1, 0}, 2, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(results) != 2 || results[0].ID != "first" || results[0].Similarity != 1 ||
				results[1].ID != "second" || results[1].Similarity != 0 {
				t.Fatalf("unexpected query results: %+v", results)
			}
		})
	}
}
