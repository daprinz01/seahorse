// Package postgres implements postgres connection.
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	log "github.com/sirupsen/logrus"
	"persianblack.com/seahorse/config"
	seahorseDb "persianblack.com/seahorse/internal/usecase/repo/seahorse"
)

const (
	_defaultMaxPoolSize  = 1
	_defaultConnAttempts = 10
	_defaultConnTimeout  = time.Second
)

// Postgres -.
type Postgres struct {
	maxPoolSize  int
	connAttempts int
	connTimeout  time.Duration

	Db      *pgxpool.Pool
	Queries *seahorseDb.Queries
}

// New -.
func New(config *config.Config, opts ...Option) (*Postgres, error) {
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "Postgres.New", "application": "Infra"}

	pg := &Postgres{
		maxPoolSize:  _defaultMaxPoolSize,
		connAttempts: _defaultConnAttempts,
		connTimeout:  _defaultConnTimeout,
	}

	// Custom options
	for _, opt := range opts {
		opt(pg)
	}

	// host := config.PG.Host
	// if host == "" {
	// 	log.WithFields(fields).Warn("Host cannot be empty")
	// 	panic("DB_HOST cannot be empty, application intialization failed...")
	// }
	// port := 5432
	// dbport := config.PG.Port
	// if dbport == "" {
	// 	log.WithFields(fields).Warn("Port cannot be empty")
	// 	panic("DB_PORT cannot be empty, application intialization failed...")
	// } else {
	// 	portnumber, err := strconv.Atoi(dbport)
	// 	if err != nil {
	// 		log.WithFields(fields).Warn("Port is not a valid number")
	// 		panic("Port is not a valid number, please enter a valid number for DB_PORT. Application initialization failed...")
	// 	} else {
	// 		port = portnumber
	// 	}
	// }
	// user := config.PG.User
	// if user == "" {
	// 	log.WithFields(fields).Warn("User cannot be empty")
	// 	panic("DB_USER cannot be empty, application intialization failed...")
	// }
	// password := config.PG.Password
	// if user == "" {
	// 	log.WithFields(fields).Warn("User cannot be empty")
	// 	panic("DB_PASSWORD cannot be empty, application intialization failed...")
	// }
	// dbname := config.PG.Name
	// if dbname == "" {
	// 	log.WithFields(fields).Warn("Database name cannot be empty")
	// 	panic("DB_NAME cannot be empty, application intialization failed...")
	// }
	// sslmode := config.PG.SslMode
	// if sslmode == "" {
	// 	log.WithFields(fields).Warn("SSL mode cannot be empty")
	// 	panic("DB_SSL_MODE cannot be empty, application intialization failed...")
	// }
	// //Connect to database
	// psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s binary_parameters=yes", host, port, user, password, dbname, sslmode)

	// db, err := sql.Open("postgres", psqlInfo)
	db, err := pgxpool.New(context.Background(), config.PG.URL)
	if err != nil {
		panic(err)
	}

	err = db.Ping(context.Background())
	if err != nil {
		panic(err)
	}
	queries := seahorseDb.New(db)
	pg.Queries = queries
	pg.Db = db
	log.WithFields(fields).Warn("Successfully connected to database!")

	return pg, nil
}

// Close -.
func (p *Postgres) Close() {
	if p.Db != nil {
		p.Db.Close()
	}
}
