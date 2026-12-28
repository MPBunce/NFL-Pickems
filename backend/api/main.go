package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/rs/cors"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const version = "1.0.0"

type config struct {
	port int
	env  string
	db   string
}

type application struct {
	config   config
	logger   *log.Logger
	dbClient *mongo.Client

	accounts     *accountService
	jwtSecret    []byte
	verifyGoogle func(ctx context.Context, credential string) (googleIdentity, error)
	limiter      *attemptLimiter
	deadlines    map[string]time.Time // season -> lock-in deadline (LOCKIN_DEADLINES)
}

func main() {

	var cfg config

	flag.IntVar(&cfg.port, "port", 4000, "API server port")
	flag.StringVar(&cfg.env, "env", "development", "Environment (development|staging|production)")
	flag.StringVar(&cfg.db, "db", "", "mongoDB")
	flag.Parse()

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	mongoClient, b := openDB(cfg)
	if b != nil {
		fmt.Printf("Error with database \n")
		fmt.Println(b)
	}
	defer func() {
		if b = mongoClient.Disconnect(context.TODO()); b != nil {
			panic(b)
		}
	}()

	//Cors
	c := cors.New(cors.Options{
		AllowedOrigins:   allowedOrigins(),
		AllowCredentials: true,
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Requested-With", "Accept", "Origin"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	})

	users := newMongoUserStore(mongoClient)
	if err := users.ensureIndexes(context.Background()); err != nil {
		logger.Printf("warning: could not create unique email index (duplicate emails?): %v", err)
	}

	// JWT_SECRET signs session tokens for email+password sign-in. Without it that sign-in is disabled.
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) < 32 {
		if len(jwtSecret) > 0 {
			logger.Printf("warning: JWT_SECRET is shorter than 32 characters; email sign-in is disabled")
		} else {
			logger.Printf("JWT_SECRET not set; email sign-in is disabled (Google sign-in still works)")
		}
		jwtSecret = nil
	}

	deadlines, err := parseDeadlines(os.Getenv("LOCKIN_DEADLINES"))
	if err != nil {
		logger.Fatal(err)
	}
	for year, d := range deadlines {
		logger.Printf("picks for %s close at %s", year, d.Format(time.RFC1123))
	}

	app := &application{
		config:       cfg,
		logger:       logger,
		dbClient:     mongoClient,
		accounts:     &accountService{store: users},
		jwtSecret:    jwtSecret,
		verifyGoogle: verifyGoogleCredential,
		limiter:      newAttemptLimiter(10, 15*time.Minute),
		deadlines:    deadlines,
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.port),
		Handler:      c.Handler(app.routes()),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	logger.Printf("starting %s server on %s", cfg.env, srv.Addr)

	err = srv.ListenAndServe()
	logger.Fatal(err)

}

func openDB(cfg config) (*mongo.Client, error) {

	clientOptions := options.Client().ApplyURI(cfg.db)
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		return nil, err
	}
	return client, nil

}

// allowedOrigins reads a comma separated list from CORS_ORIGINS,
// defaulting to the local vite dev server.
func allowedOrigins() []string {
	if v := os.Getenv("CORS_ORIGINS"); v != "" {
		return strings.Split(v, ",")
	}
	return []string{"http://localhost:5173", "http://127.0.0.1:5173"}
}
