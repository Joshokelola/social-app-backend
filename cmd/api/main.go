package main

import (
	"database/sql"
	"social-app-backend/internal/auth"
	"social-app-backend/internal/db"
	"social-app-backend/internal/env"
	"social-app-backend/internal/mailer"
	"social-app-backend/internal/ratelimiter"
	"social-app-backend/internal/store"
	"social-app-backend/internal/store/cache"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

const version string = "0.0.1"

//	@title	QuantumSocial API

//	@description	API for QuantumSocial.
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath					/v1
//
// @securityDefinitions.apiKey	ApiKeyAuth
// @in							header
// @name						Authorization
// @description
func main() {
	cfg := Config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5432/postgres?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15min"),
		},
		redisCfg: redisConfig{
			addr:     env.GetString("REDIS_ADDR", "localhost:6379"),
			password: env.GetString("REDIS_PASSWORD", ""),
			db:       env.GetInt("REDIS_DB", 0),
			enabled:  env.GetBool("REDIS_ENABLED", true),
		},
		env:         env.GetString("ENV", "production"),
		apiURL:      env.GetString("EXTERNAL_URL", "localhost:8087"),
		frontendURL: env.GetString("FRONTEND_URL", "localhost:4000"),
		mail: mailConfig{
			exp: time.Hour * 24 * 3,
			sendGrid: sendGridConfig{
				apiKey:    env.GetString("SENDGRID_API_KEY", ""),
				fromEmail: env.GetString("SENDGRID_FROM_EMAIL", ""),
			},
		},
		auth: authConfig{
			basic: basicConfig{
				username: env.GetString("AUTH_BASIC_USERNAME", "admin"),
				password: env.GetString("AUTH_BASIC_PASSWORD", "admin"),
			},
			token: tokenConfig{
				secret:     env.GetString("AUTH_TOKEN_SECRET", "example"),
				expiration: time.Hour * 24 * 3, // 3 days
			},
		},
		rateLimiter: ratelimiter.Config{
			RequestsPerTimeFrame: env.GetInt("RATE_LIMIT_REQUEST_PER_TIME", 20),
			TimeFrame:            time.Second * 5,
			Enabled:              env.GetBool("RATE_LIMIT_ENABLED", true),
		},
	}
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer func(logger *zap.SugaredLogger) {
		err := logger.Sync()
		if err != nil {
			panic(err)
		}
	}(logger)
	appDb, err := db.New(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleConns, cfg.db.maxIdleTime)
	if err != nil {
		logger.Fatal(err)
	}

	logger.Info("database connection established")
	defer func(appDb *sql.DB) {
		err := appDb.Close()
		if err != nil {
			logger.Panic(err)
		}
	}(appDb)
	var rdb *redis.Client
	if cfg.redisCfg.enabled {
		rdb = cache.NewRedisClient(cfg.redisCfg.addr, cfg.redisCfg.password, cfg.redisCfg.db)
		logger.Info("redis connection established")
	}
	rl := ratelimiter.NewFixedWindowRateLimiter(
		cfg.rateLimiter.RequestsPerTimeFrame,
		cfg.rateLimiter.TimeFrame,
	)
	storage := store.NewPostgresStorage(appDb)
	appMailer := mailer.NewSendGridMailer(cfg.mail.sendGrid.apiKey, cfg.mail.sendGrid.fromEmail)
	jwtAuthenticator := auth.NewJWTAuthenticator(cfg.auth.token.secret, "quantumsocial", "quantumsocial")
	app := &application{
		config:        cfg,
		store:         storage,
		cacheStorage:  cache.NewRedisStorage(rdb),
		logger:        logger,
		mailer:        appMailer,
		authenticator: jwtAuthenticator,
		rateLimiter:   rl,
	}

	mux := app.mount()
	logger.Fatal(app.run(mux))
}
