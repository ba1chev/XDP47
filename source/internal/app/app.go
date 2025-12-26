package app

import (
	"context"

	xdb "github.com/example/xdp47/internal/db"
	domain "github.com/example/xdp47/internal/domain"
	"github.com/example/xdp47/internal/infra/memory"
	"github.com/example/xdp47/internal/infra/pgstore"
	"github.com/example/xdp47/internal/services"
)

// Config collects wiring options for the composition root.
type Config struct {
	UseMemory bool

	SchedulerOptions domain.SchedulerOptions
}

// App bundles all domain services. It keeps construction in one place so that
// the HTTP layer can be thin and dependency-injected.
type App struct {
	Devices   domain.DeviceService
	Rollouts  domain.RolloutService
	Policies  domain.PolicyService
	Artifacts domain.ArtifactService
	Tenants   domain.TenantService
	Tokens    domain.TokenService

	Repos struct {
		Devices   domain.DeviceRepo
		Rollouts  domain.RolloutRepo
		Policies  domain.PolicyRepo
		Artifacts domain.ArtifactRepo
		Tenants   domain.TenantRepo
		Tokens    domain.TokenRepo
	}

	Scheduler domain.Scheduler
	Clock     domain.Clock
	IDs       domain.IDGenerator
	Logger    domain.Logger
}

// Build wires repositories (PG or in-memory), services and scheduler.
func Build(ctx context.Context, cfg Config, store *xdb.Store) (*App, error) {
	clk := services.RealClock{}
	ids := services.NanoIDGenerator{}
	log := services.StdLogger{}

	var devRepo domain.DeviceRepo
	var roRepo domain.RolloutRepo
	var polRepo domain.PolicyRepo
	var artRepo domain.ArtifactRepo
	var tenRepo domain.TenantRepo
	var tokRepo domain.TokenRepo
	var sched domain.Scheduler

	if cfg.UseMemory || store == nil || !store.Enabled {
		mem := memory.New()
		devRepo = mem
		roRepo = mem
		polRepo = mem
		artRepo = mem
		tenRepo = mem
		tokRepo = mem
		sched = services.NopScheduler{}
	} else {
		if err := store.Migrate(ctx); err != nil {
			return nil, err
		}
		_ = store.MigrateArtifacts(ctx)
		_ = store.MigratePolicies(ctx)
		_ = store.MigrateTenants(ctx)
		_ = store.MigrateRollouts(ctx)
		_ = store.MigrateScheduler(ctx)

		pg := pgstore.New(store)
		devRepo = pg
		roRepo = pg
		polRepo = pg
		artRepo = pg
		tenRepo = pg
		tokRepo = pg
		sched = &services.DBScheduler{Store: store}
	}

	app := &App{
		Devices:   services.NewDeviceService(devRepo, clk, ids, log),
		Policies:  services.NewPolicyService(polRepo, clk, ids),
		Artifacts: services.NewArtifactService(artRepo, clk, ids),
		Tenants:   services.NewTenantService(tenRepo, clk, ids),
		Tokens:    services.NewTokenService(tokRepo, clk, ids),
		Clock:     clk,
		IDs:       ids,
		Logger:    log,
		Scheduler: sched,
	}
	app.Rollouts = services.NewRolloutService(roRepo, devRepo, polRepo, sched, clk, ids, log, cfg.SchedulerOptions)

	app.Repos.Devices = devRepo
	app.Repos.Rollouts = roRepo
	app.Repos.Policies = polRepo
	app.Repos.Artifacts = artRepo
	app.Repos.Tenants = tenRepo
	app.Repos.Tokens = tokRepo

	return app, nil
}
