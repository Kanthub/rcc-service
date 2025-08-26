package contracts

import (
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/log"

	rcc_stake "github.com/kanthub/rcc-service/bindings"
	"github.com/kanthub/rcc-service/database"
	"github.com/kanthub/rcc-service/database/event"
	"github.com/kanthub/rcc-service/database/worker"
)

type RccStake struct {
	RccStakeAbi    *abi.ABI
	RccStakeFilter *rcc_stake.RCCStakeFilterer
}

func NewRccStake() (*RccStake, error) {
	rccStakeAbi, err := rcc_stake.RCCStakeMetaData.GetAbi()
	if err != nil {
		log.Error("get dapplink vrf factory abi fail", "err", err)
		return nil, err
	}
	rccStakeFilterer, err := rcc_stake.NewRCCStakeFilterer(common.Address{}, nil)
	if err != nil {
		log.Error("new dapplink vrf factory filter fail", "err", err)
		return nil, err
	}
	return &RccStake{
		RccStakeAbi:    rccStakeAbi,
		RccStakeFilter: rccStakeFilterer,
	}, nil
}

func (rs *RccStake) ProcessAddPoolEvent(db *database.DB, rccStakeAddress string, startBlock, endBlock *big.Int) ([]worker.PoolAdded, error) {
	var poolAddedList []worker.PoolAdded

	// 数据库获得事件
	contactFilter := event.ContractEvent{ContractAddress: common.HexToAddress(rccStakeAddress)}
	contractEventList, err := db.ContractEvent.ContractEventsWithFilter(contactFilter, startBlock, endBlock)
	if err != nil {
		log.Error("query contacts event fail", "err", err)
		return poolAddedList, err
	}

	for _, contractEvent := range contractEventList {
		if contractEvent.EventSignature.String() == rs.RccStakeAbi.Events["AddPool"].ID.String() {
			// 解析log构建pool结构体
			poolAdded, err := rs.RccStakeFilter.ParseAddPool(*contractEvent.RLPLog)
			if err != nil {
				log.Error("proxy created fail", "err", err)
				return poolAddedList, err
			}
			log.Info("pool added catched", "TokenAddress", poolAdded.StTokenAddress)
			pool := worker.PoolAdded{
				TokenAddress:        poolAdded.StTokenAddress,
				PoolWeight:          poolAdded.PoolWeight.Uint64(),
				LastRewardBlock:     poolAdded.LastRewardBlock.Uint64(),
				MinDepositAmount:    poolAdded.MinDepositAmount,
				UnstakeLockedBlocks: poolAdded.UnstakeLockedBlocks.Uint64(),
			}
			poolAddedList = append(poolAddedList, pool)
		}
	}
	return poolAddedList, nil
}

/*
type RCCStakeAddPool struct {
	StTokenAddress      common.Address
	PoolWeight          *big.Int
	LastRewardBlock     *big.Int
	MinDepositAmount    *big.Int
	UnstakeLockedBlocks *big.Int
	Raw                 types.Log // Blockchain specific contextual infos
}

*/
