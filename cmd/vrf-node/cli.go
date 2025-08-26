package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/urfave/cli/v2"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/log"

	rcc_service "github.com/kanthub/rcc-service"
	"github.com/kanthub/rcc-service/common/cliapp"
	"github.com/kanthub/rcc-service/common/opio"
	"github.com/kanthub/rcc-service/config"
	"github.com/kanthub/rcc-service/database"
	flag2 "github.com/kanthub/rcc-service/flags"
)

func runService(ctx *cli.Context, shutdown context.CancelCauseFunc) (cliapp.Lifecycle, error) {
	cfg, err := config.LoadConfig(ctx)
	if err != nil {
		log.Error("failed to load config", "err", err)
		return nil, err
	}

	return rcc_service.NewRccService(ctx.Context, &cfg, shutdown)

}

func runNode1(ctx *cli.Context) error {
	hostCtx := ctx.Context
	appCtx, appCancel := context.WithCancelCause(hostCtx)
	conCtx, cancel := context.WithTimeout(appCtx, 5*time.Second)
	defer cancel()
	ctx.Context = appCtx

	go func() {
		opio.BlockOnInterruptsContext(appCtx) // 感知停止信号
		appCancel(cliapp.InterruptErr)
	}()

	cfg, err := config.LoadConfig(ctx)
	if err != nil {
		log.Error("failed to load config", "err", err)
		return err
	}
	log.Info("config allset, sir, RPC is: ", "rpcurl", cfg.Chain.ChainRpcUrl)

	db, err := database.NewDB(context.Background(), cfg.MasterDB)
	if err != nil {
		return err
	}
	log.Info("db connected", "db", db)

	client, err := ethclient.DialContext(conCtx, cfg.Chain.ChainRpcUrl)
	if err != nil {
		log.Error("Failed to connect to Ethereum node:", "err", err)
	}
	defer client.Close()
	fmt.Println("Connected to Ethereum node:", cfg.Chain.ChainRpcUrl)

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {

		select {
		case <-ticker.C:
			blockNumber, err := client.BlockNumber(context.Background())
			if err != nil {
				log.Error("Error getting block number: ", "err", err)
				continue
			}
			fmt.Println("Current block number:", blockNumber)
		case <-appCtx.Done():
			return errors.New("context Done")

		}
	}

}

func runMigrations(ctx *cli.Context) error {
	log.Info("Running migrations...")
	cfg, err := config.LoadConfig(ctx)
	if err != nil {
		log.Error("failed to load config", "err", err)
		return err
	}
	ctx.Context = opio.CancelOnInterrupt(ctx.Context)
	db, err := database.NewDB(ctx.Context, cfg.MasterDB)
	if err != nil {
		log.Error("failed to connect to database", "err", err)
		return err
	}
	defer func(db *database.DB) {
		err := db.Close()
		if err != nil {
			return
		}
	}(db)
	return db.ExecuteSQLMigration(cfg.Migrations)
}

func NewCli(GitCommit string, GitDate string) *cli.App {
	flags := flag2.Flags
	return &cli.App{
		Version:              "v0.0.1",
		Description:          "An indexer of all optimism events with a serving api layer",
		EnableBashCompletion: true,
		Commands: []*cli.Command{
			{
				Name:        "index",
				Flags:       flags,
				Description: "Runs the indexing service",
				Action:      cliapp.LifecycleCmd(runService),
			},
			{
				Name:        "index1",
				Flags:       flags,
				Description: "Runs the indexing service",
				Action:      runNode1,
			},

			{
				Name:        "migrate",
				Flags:       flags,
				Description: "Runs the database migrations",
				Action:      runMigrations,
			},
			{
				Name:        "version",
				Description: "print version",
				Action: func(ctx *cli.Context) error {
					cli.ShowVersion(ctx)
					return nil
				},
			},
		},
	}
}
