package catalog

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"localops/internal/lab"
)

const uriName = "MONGODB_URI"

var (
	ErrNotFound    = errors.New("unknown question")
	ErrUnreachable = errors.New("cannot reach MongoDB. Check your connection and the Atlas IP access list")
)

var EnvFile = ".env"

func connectionURI() (string, error) {
	if uri := os.Getenv(uriName); uri != "" {
		return uri, nil
	}
	values, err := godotenv.Read(EnvFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("cannot read %s. Use NAME=\"value\" lines", EnvFile)
	}
	if values[uriName] == "" {
		return "", fmt.Errorf("catalog not configured. Set %s in %s or the environment", uriName, EnvFile)
	}
	return values[uriName], nil
}

var link struct {
	sync.Mutex
	questions *mongo.Collection
}

func questions() (*mongo.Collection, error) {
	link.Lock()
	defer link.Unlock()
	if link.questions != nil {
		return link.questions, nil
	}
	uri, err := connectionURI()
	if err != nil {
		return nil, err
	}
	client, err := mongo.Connect(options.Client().ApplyURI(uri).
		SetServerSelectionTimeout(5 * time.Second).
		SetTimeout(10 * time.Second).
		SetBSONOptions(&options.BSONOptions{UseJSONStructTags: true}))
	var network net.Error
	if errors.As(err, &network) {
		return nil, ErrUnreachable
	}
	if err != nil {
		return nil, fmt.Errorf("%s is not a valid connection string", uriName)
	}
	link.questions = client.Database("localops").Collection("questions")
	return link.questions, nil
}

func explain(err error) error {
	if mongo.IsTimeout(err) || mongo.IsNetworkError(err) {
		return ErrUnreachable
	}
	return fmt.Errorf("MongoDB: %w", err)
}

func Lookup(ctx context.Context, ref string) (Document, error) {
	var d Document
	filter := bson.D{{Key: "slug", Value: ref}}
	if lab.NumericID.MatchString(ref) {
		n, err := strconv.Atoi(ref)
		if err != nil || n <= 0 {
			return d, errors.New("invalid ID")
		}
		filter = bson.D{{Key: "_id", Value: n}}
	}
	c, err := questions()
	if err != nil {
		return d, err
	}
	err = c.FindOne(ctx, filter).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return d, fmt.Errorf("%w %q", ErrNotFound, ref)
	}
	if err != nil {
		return d, explain(err)
	}
	if !d.usable() {
		return d, fmt.Errorf("question %q is incomplete in MongoDB", ref)
	}
	return d, nil
}

func Load(ctx context.Context) (docs []Document, broken []string, err error) {
	c, err := questions()
	if err != nil {
		return nil, nil, err
	}
	rows, err := c.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, nil, explain(err)
	}
	defer rows.Close(ctx)
	for rows.Next(ctx) {
		var d Document
		if err := rows.Decode(&d); err != nil || !d.usable() {
			var id any
			if err := rows.Current.Lookup("_id").Unmarshal(&id); err != nil {
				return nil, nil, err
			}
			broken = append(broken, fmt.Sprint(id))
			continue
		}
		docs = append(docs, d)
	}
	if err = rows.Err(); err != nil {
		return nil, nil, explain(err)
	}
	return docs, broken, nil
}

func List(ctx context.Context) ([]Document, error) {
	docs, _, err := Load(ctx)
	if err == nil && len(docs) == 0 {
		err = errors.New("no usable questions in localops.questions")
	}
	return docs, err
}
