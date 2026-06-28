package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/handrolled/canary/internal/api/rest"
	monitorinfra "github.com/handrolled/canary/internal/monitor/infra"
	getpingresults "github.com/handrolled/canary/internal/monitor/usecases/get_ping_results"
	urlinfra "github.com/handrolled/canary/internal/url/infra"
	"github.com/handrolled/canary/internal/url/usecases/create_url"
	geturl "github.com/handrolled/canary/internal/url/usecases/get_url"
	listurls "github.com/handrolled/canary/internal/url/usecases/list_urls"
)

func setupURLDomain(pool *pgxpool.Pool) *rest.URLHandler {
	ctx := context.Background()

	urlRepo     := urlinfra.NewPostgresURLRepository(ctx, pool)
	txManager   := monitorinfra.NewPostgresCreateURLTxManager(ctx, pool)
	pingResults := monitorinfra.NewPostgresPingResultRepository(ctx, pool)

	return rest.NewURLHandler(rest.URLHandlerDeps{
		CreateURL:      create_url.New(urlRepo, txManager),
		ListURLs:       listurls.New(urlRepo),
		GetURL:         geturl.New(urlRepo),
		GetPingResults: getpingresults.New(pingResults),
	})
}
