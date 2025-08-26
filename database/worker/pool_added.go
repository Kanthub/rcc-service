package worker

import (
	"fmt"
	"math/big"

	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/common"

	_ "github.com/kanthub/rcc-service/database/utils/serializers"
)

/*
CREATE TABLE IF NOT EXISTS pools (
    id SERIAL PRIMARY KEY,
    address VARCHAR(42) NOT NULL UNIQUE,
    st_amount NUMERIC(78, 0) NOT NULL,
    reward_amount NUMERIC(78, 0) DEFAULT 0,
    start_time TIMESTAMP,
    end_time timestamp,
    last_updated TIMESTAMP DEFAULT now()
);

*/

type PoolAdded struct {
	Id                  uint64         `gorm:"primaryKey;column:id" json:"id"`
	TokenAddress        common.Address `gorm:"column:token_address; serializer:bytes" json:"token_address"`
	PoolWeight          uint64         `gorm:"column:pool_weight"`
	LastRewardBlock     uint64
	MinDepositAmount    *big.Int `gorm:"serializer:u256;column:min_deposit_amount"`
	UnstakeLockedBlocks uint64
}

type PoolAddedView interface {
	QueryPoolAddedList() ([]PoolAdded, error)
}

type PoolAddedDB interface {
	PoolAddedView

	StorePoolAdded([]PoolAdded) error
}

type poolAddedDB struct {
	gorm *gorm.DB
}

func NewPoolAddedDB(db *gorm.DB) PoolAddedDB {
	return &poolAddedDB{gorm: db}
}

func (db poolAddedDB) StorePoolAdded(PoxyCreatedList []PoolAdded) error {
	result := db.gorm.Table("pools").CreateInBatches(&PoxyCreatedList, len(PoxyCreatedList))
	return result.Error
}

func (db poolAddedDB) QueryPoolAddedList() ([]PoolAdded, error) {
	var poolAddedList []PoolAdded
	err := db.gorm.Table("pools").Find(&poolAddedList).Error
	if err != nil {
		return nil, fmt.Errorf("database: query Pool added failed: %w", err)
	}
	// var addressList []common.Address
	// for _, poolAdded := range poolAddedList {
	// 	addressList = append(addressList, poolAdded.Address)
	// }
	return poolAddedList, nil
}
