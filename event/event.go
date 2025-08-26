package event

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
	"github.com/google/uuid"

	"github.com/kanthub/rcc-service/common/bigint"
	"github.com/kanthub/rcc-service/common/tasks"
	"github.com/kanthub/rcc-service/database"
	"github.com/kanthub/rcc-service/database/common"
	"github.com/kanthub/rcc-service/database/worker"
	"github.com/kanthub/rcc-service/event/contracts"
	"github.com/kanthub/rcc-service/synchronizer/retry"
)

type EventsParserConfig struct {
	RccStakeAddress string

	EventLoopInterval time.Duration
	StartHeight       *big.Int
	BlockSize         uint64
}

type EventsParser struct {
	db *database.DB

	rccStake *contracts.RccStake

	epConf            *EventsParserConfig
	latestBlockHeader *common.BlockHeader

	resourceCtx    context.Context
	resourceCancel context.CancelFunc
	tasks          tasks.Group
}

func NewEventsParser(db *database.DB, epConf *EventsParserConfig, shutdown context.CancelCauseFunc) (*EventsParser, error) {
	rccStake, err := contracts.NewRccStake()
	if err != nil {
		log.Error("NewEventsParser: new rccStake fail", "err", err)
		return nil, err
	}

	// 数据库查询上一次处理到的区块
	ltBlockHeader, err := db.EventBlocks.LatestEventBlockHeader()
	if err != nil {
		log.Error("NewEventsParser: fetch latest block header fail", "err", err)
		return nil, err
	}

	resCtx, resCancel := context.WithCancel(context.Background())

	return &EventsParser{
		db:       db,
		rccStake: rccStake,

		epConf:            epConf,
		latestBlockHeader: ltBlockHeader,
		resourceCtx:       resCtx,
		resourceCancel:    resCancel,
		tasks: tasks.Group{HandleCrit: func(err error) {
			shutdown(fmt.Errorf("critical error in event parser: %w", err))
		}},
	}, nil
}

func (ep *EventsParser) Start() error {
	tickerSyncer := time.NewTicker(ep.epConf.EventLoopInterval)
	ep.tasks.Go(func() error {
		defer tickerSyncer.Stop()
		for range tickerSyncer.C {

			select {
			case <-ep.resourceCtx.Done():
				log.Info("EventParser stopped")
				return nil
			default:
				log.Info("EventsParser: start parse event logs")
				err := ep.ProcessEvent()
				if err != nil {
					log.Error("EventsParser: process event error", "err", err)
					return err
				}
			}
		}
		return nil
	})
	return nil
}

func (ep *EventsParser) ProcessEvent() error {
	lastBlockNumber := ep.epConf.StartHeight
	if ep.latestBlockHeader == nil {
		log.Warn("EventParser: no previous block header found, fallback to StartHeight")
	}
	if ep.latestBlockHeader != nil {
		lastBlockNumber = ep.latestBlockHeader.Number
	}
	log.Info("EventParser: process event latest block number", "lastBlockNumber", lastBlockNumber)

	latestHeaderScope := func(db *gorm.DB) *gorm.DB {
		newQuery := db.Session(&gorm.Session{NewDB: true})                                   // 分页查询
		headers := newQuery.Model(common.BlockHeader{}).Where("number > ?", lastBlockNumber) // 构建语义
		return db.Where("number = (?)", newQuery.Table("(?) as block_numbers", headers.Order("number ASC").Limit(int(ep.epConf.BlockSize))).Select("MAX(number)"))
	}

	// if latestHeaderScope == nil {
	// 	return nil
	// }

	latestBlockHeader, err := ep.db.Blocks.BlockHeaderWithScope(latestHeaderScope)
	if err != nil {
		log.Error("EventParser: get latest block header with scope fail", "err", err)
		return err
	} else if latestBlockHeader == nil {
		log.Debug("EventParser: no new block for process event")
		return nil
	}
	fromHeight, toHeight := new(big.Int).Add(lastBlockNumber, bigint.One), latestBlockHeader.Number

	eventBlocks := make([]worker.EventBlocks, 0, toHeight.Uint64()-fromHeight.Uint64()+1)

	for index := fromHeight.Uint64(); index <= toHeight.Uint64(); index++ {
		// 从数据库取出相应区块
		blockHeader, err := ep.db.Blocks.BlockHeaderByNumber(big.NewInt(int64(index)))
		if err != nil {
			return err
		}
		evBlock := worker.EventBlocks{
			GUID:       uuid.New(),
			Hash:       blockHeader.Hash,
			ParentHash: blockHeader.ParentHash,
			Number:     blockHeader.Number,
			Timestamp:  blockHeader.Timestamp,
		}
		eventBlocks = append(eventBlocks, evBlock)
	}

	// 数据库读取事件，并解析区块事件
	poolAddedList, err := ep.rccStake.ProcessAddPoolEvent(ep.db, ep.epConf.RccStakeAddress, fromHeight, toHeight)
	if err != nil {
		log.Error("EventParser: process dapplink vrf event fail", "err", err)
		return err
	}

	retryStrategy := &retry.ExponentialStrategy{Min: 1000, Max: 20_000, MaxJitter: 250}
	if _, err := retry.Do[interface{}](ep.resourceCtx, 10, retryStrategy, func() (interface{}, error) {
		if err := ep.db.Transaction(func(tx *database.DB) error {
			if len(poolAddedList) > 0 {
				err := ep.db.PoolAdded.StorePoolAdded(poolAddedList)
				if err != nil {
					log.Error("ProcessEvent: store pool added scheme fail", "err", err)
					return err
				}
			}

			if len(eventBlocks) > 0 {
				err := ep.db.EventBlocks.StoreEventBlocks(eventBlocks)
				if err != nil {
					log.Error("ProcessEvent: store event blocks fail", "err", err)
					return err
				}
			}
			return nil
		}); err != nil {
			log.Debug("ProcessEvent: unable to persist batch", err)
			return nil, fmt.Errorf("unable to persist batch: %w", err)
		}
		return nil, nil
	}); err != nil {
		return err
	}
	ep.latestBlockHeader = latestBlockHeader
	return nil
}

func (ep *EventsParser) Close() error {
	ep.resourceCancel()
	return ep.tasks.Wait()
}
