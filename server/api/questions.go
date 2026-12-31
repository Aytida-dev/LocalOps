package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const fresh = time.Minute

var fields = []string{"slug", "title", "topic", "question", "hint", "review", "mode", "difficulty", "setup", "check", "solution"}

var store struct {
	sync.Mutex
	questions *mongo.Collection
	data      []byte
	at        time.Time
}

func connect() (*mongo.Collection, error) {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		return nil, errors.New("MONGODB_URI is not set")
	}
	client, err := mongo.Connect(options.Client().
		SetServerSelectionTimeout(5 * time.Second).
		SetMaxPoolSize(2).
		SetMaxConnIdleTime(time.Minute).
		ApplyURI(uri))
	if err != nil {
		return nil, errors.New("MONGODB_URI is not valid or its address cannot be found")
	}
	return client.Database("localops").Collection("questions"), nil
}

func load(ctx context.Context) ([]byte, error) {
	store.Lock()
	defer store.Unlock()
	if store.data != nil && time.Since(store.at) < fresh {
		return store.data, nil
	}
	if store.questions == nil {
		c, err := connect()
		if err != nil {
			return nil, err
		}
		store.questions = c
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	only := bson.M{}
	for _, name := range fields {
		only[name] = 1
	}
	rows, err := store.questions.Find(ctx, bson.D{}, options.Find().SetProjection(only).SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var list []bson.M
	if err = rows.All(ctx, &list); err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.New("localops.questions is empty")
	}
	data, err := json.Marshal(map[string]any{"questions": list})
	if err != nil {
		return nil, err
	}
	store.data, store.at = data, time.Now()
	return data, nil
}

func Questions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "use GET", http.StatusMethodNotAllowed)
		return
	}
	data, err := load(r.Context())
	if err != nil {
		log.Print(err)
		http.Error(w, "the questions are not available right now", http.StatusServiceUnavailable)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "public, max-age=0, s-maxage=60, stale-while-revalidate=300, stale-if-error=86400")
	h.Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(data)))
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}
