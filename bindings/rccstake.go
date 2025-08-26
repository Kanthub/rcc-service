// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rccstake

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// RCCStakeMetaData contains all meta data concerning the RCCStake contract.
var RCCStakeMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ETH_PID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RCC\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RCC_PID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADE_INTERFACE_VERSION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADE_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"addPool\",\"inputs\":[{\"name\":\"_stTokenAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_poolWeight\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_minDepositAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_unstakeLockedBlocks\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_withUpdate\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claim\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimPaused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deposit\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"depositETH\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"endBlock\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getMultiplier\",\"inputs\":[{\"name\":\"_from\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_to\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"multiplier\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_RCC\",\"type\":\"address\",\"internalType\":\"contractIERC20\"},{\"name\":\"_startBlock\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_endBlock\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_rccPerBlock\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"massUpdatePools\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pauseClaim\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pauseWithdraw\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingRCC\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingRCCByBlockNumber\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_blockNumber\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pool\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"stTokenAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"poolWeight\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"lastRewardBlock\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"accRCCPerST\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"stTokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minDepositAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"unstakeLockedBlocks\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"poolLength\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"rccPerBlock\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"restakeBySystem\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"restakeByUser\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setEndBlock\",\"inputs\":[{\"name\":\"_endBlock\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setPoolWeight\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_poolWeight\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_withUpdate\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setRCC\",\"inputs\":[{\"name\":\"_RCC\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setRCCPerBlock\",\"inputs\":[{\"name\":\"_rccPerBlock\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setStartBlock\",\"inputs\":[{\"name\":\"_startBlock\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"stakingBalance\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"startBlock\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalPoolWeight\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unpauseClaim\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unpauseWithdraw\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unstake\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updatePool\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updatePool\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_minDepositAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_unstakeLockedBlocks\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"user\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"stAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"finishedRCC\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"pendingRCC\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawAmount\",\"inputs\":[{\"name\":\"_pid\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"requestAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"pendingWithdrawAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdrawPaused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"AddPool\",\"inputs\":[{\"name\":\"stTokenAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"poolWeight\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"lastRewardBlock\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"minDepositAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"unstakeLockedBlocks\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"AutoRestakeBySystem\",\"inputs\":[{\"name\":\"pid\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Claim\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"poolId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"rccReward\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Deposit\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"poolId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PauseClaim\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PauseWithdraw\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RequestUnstake\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"poolId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetEndBlock\",\"inputs\":[{\"name\":\"endBlock\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetPoolWeight\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"poolWeight\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"totalPoolWeight\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetRCC\",\"inputs\":[{\"name\":\"RCC\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"contractIERC20\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetRCCPerBlock\",\"inputs\":[{\"name\":\"rccPerBlock\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetStartBlock\",\"inputs\":[{\"name\":\"startBlock\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UnpauseClaim\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UnpauseWithdraw\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UpdatePool\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"lastRewardBlock\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"totalRCC\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UpdatePoolInfo\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"minDepositAmount\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"unstakeLockedBlocks\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Withdraw\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"poolId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"blockNumber\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"AddressEmptyCode\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC1967InvalidImplementation\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC1967NonPayable\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EnforcedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ExpectedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"FailedCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SafeERC20FailedOperation\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"UUPSUnauthorizedCallContext\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UUPSUnsupportedProxiableUUID\",\"inputs\":[{\"name\":\"slot\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}]",
}

// RCCStakeABI is the input ABI used to generate the binding from.
// Deprecated: Use RCCStakeMetaData.ABI instead.
var RCCStakeABI = RCCStakeMetaData.ABI

// RCCStake is an auto generated Go binding around an Ethereum contract.
type RCCStake struct {
	RCCStakeCaller     // Read-only binding to the contract
	RCCStakeTransactor // Write-only binding to the contract
	RCCStakeFilterer   // Log filterer for contract events
}

// RCCStakeCaller is an auto generated read-only Go binding around an Ethereum contract.
type RCCStakeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RCCStakeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RCCStakeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RCCStakeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RCCStakeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RCCStakeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RCCStakeSession struct {
	Contract     *RCCStake         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RCCStakeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RCCStakeCallerSession struct {
	Contract *RCCStakeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// RCCStakeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RCCStakeTransactorSession struct {
	Contract     *RCCStakeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// RCCStakeRaw is an auto generated low-level Go binding around an Ethereum contract.
type RCCStakeRaw struct {
	Contract *RCCStake // Generic contract binding to access the raw methods on
}

// RCCStakeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RCCStakeCallerRaw struct {
	Contract *RCCStakeCaller // Generic read-only contract binding to access the raw methods on
}

// RCCStakeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RCCStakeTransactorRaw struct {
	Contract *RCCStakeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRCCStake creates a new instance of RCCStake, bound to a specific deployed contract.
func NewRCCStake(address common.Address, backend bind.ContractBackend) (*RCCStake, error) {
	contract, err := bindRCCStake(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RCCStake{RCCStakeCaller: RCCStakeCaller{contract: contract}, RCCStakeTransactor: RCCStakeTransactor{contract: contract}, RCCStakeFilterer: RCCStakeFilterer{contract: contract}}, nil
}

// NewRCCStakeCaller creates a new read-only instance of RCCStake, bound to a specific deployed contract.
func NewRCCStakeCaller(address common.Address, caller bind.ContractCaller) (*RCCStakeCaller, error) {
	contract, err := bindRCCStake(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RCCStakeCaller{contract: contract}, nil
}

// NewRCCStakeTransactor creates a new write-only instance of RCCStake, bound to a specific deployed contract.
func NewRCCStakeTransactor(address common.Address, transactor bind.ContractTransactor) (*RCCStakeTransactor, error) {
	contract, err := bindRCCStake(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RCCStakeTransactor{contract: contract}, nil
}

// NewRCCStakeFilterer creates a new log filterer instance of RCCStake, bound to a specific deployed contract.
func NewRCCStakeFilterer(address common.Address, filterer bind.ContractFilterer) (*RCCStakeFilterer, error) {
	contract, err := bindRCCStake(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RCCStakeFilterer{contract: contract}, nil
}

// bindRCCStake binds a generic wrapper to an already deployed contract.
func bindRCCStake(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RCCStakeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RCCStake *RCCStakeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RCCStake.Contract.RCCStakeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RCCStake *RCCStakeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RCCStake.Contract.RCCStakeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RCCStake *RCCStakeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RCCStake.Contract.RCCStakeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RCCStake *RCCStakeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RCCStake.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RCCStake *RCCStakeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RCCStake.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RCCStake *RCCStakeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RCCStake.Contract.contract.Transact(opts, method, params...)
}

// ADMINROLE is a free data retrieval call binding the contract method 0x75b238fc.
//
// Solidity: function ADMIN_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeCaller) ADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ADMINROLE is a free data retrieval call binding the contract method 0x75b238fc.
//
// Solidity: function ADMIN_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeSession) ADMINROLE() ([32]byte, error) {
	return _RCCStake.Contract.ADMINROLE(&_RCCStake.CallOpts)
}

// ADMINROLE is a free data retrieval call binding the contract method 0x75b238fc.
//
// Solidity: function ADMIN_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeCallerSession) ADMINROLE() ([32]byte, error) {
	return _RCCStake.Contract.ADMINROLE(&_RCCStake.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _RCCStake.Contract.DEFAULTADMINROLE(&_RCCStake.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _RCCStake.Contract.DEFAULTADMINROLE(&_RCCStake.CallOpts)
}

// ETHPID is a free data retrieval call binding the contract method 0xbfc3ebba.
//
// Solidity: function ETH_PID() view returns(uint256)
func (_RCCStake *RCCStakeCaller) ETHPID(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "ETH_PID")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ETHPID is a free data retrieval call binding the contract method 0xbfc3ebba.
//
// Solidity: function ETH_PID() view returns(uint256)
func (_RCCStake *RCCStakeSession) ETHPID() (*big.Int, error) {
	return _RCCStake.Contract.ETHPID(&_RCCStake.CallOpts)
}

// ETHPID is a free data retrieval call binding the contract method 0xbfc3ebba.
//
// Solidity: function ETH_PID() view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) ETHPID() (*big.Int, error) {
	return _RCCStake.Contract.ETHPID(&_RCCStake.CallOpts)
}

// RCC is a free data retrieval call binding the contract method 0xa72d5bf4.
//
// Solidity: function RCC() view returns(address)
func (_RCCStake *RCCStakeCaller) RCC(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "RCC")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RCC is a free data retrieval call binding the contract method 0xa72d5bf4.
//
// Solidity: function RCC() view returns(address)
func (_RCCStake *RCCStakeSession) RCC() (common.Address, error) {
	return _RCCStake.Contract.RCC(&_RCCStake.CallOpts)
}

// RCC is a free data retrieval call binding the contract method 0xa72d5bf4.
//
// Solidity: function RCC() view returns(address)
func (_RCCStake *RCCStakeCallerSession) RCC() (common.Address, error) {
	return _RCCStake.Contract.RCC(&_RCCStake.CallOpts)
}

// RCCPID is a free data retrieval call binding the contract method 0x0522de3c.
//
// Solidity: function RCC_PID() view returns(uint256)
func (_RCCStake *RCCStakeCaller) RCCPID(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "RCC_PID")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RCCPID is a free data retrieval call binding the contract method 0x0522de3c.
//
// Solidity: function RCC_PID() view returns(uint256)
func (_RCCStake *RCCStakeSession) RCCPID() (*big.Int, error) {
	return _RCCStake.Contract.RCCPID(&_RCCStake.CallOpts)
}

// RCCPID is a free data retrieval call binding the contract method 0x0522de3c.
//
// Solidity: function RCC_PID() view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) RCCPID() (*big.Int, error) {
	return _RCCStake.Contract.RCCPID(&_RCCStake.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_RCCStake *RCCStakeCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_RCCStake *RCCStakeSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _RCCStake.Contract.UPGRADEINTERFACEVERSION(&_RCCStake.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_RCCStake *RCCStakeCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _RCCStake.Contract.UPGRADEINTERFACEVERSION(&_RCCStake.CallOpts)
}

// UPGRADEROLE is a free data retrieval call binding the contract method 0xb908afa8.
//
// Solidity: function UPGRADE_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeCaller) UPGRADEROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "UPGRADE_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// UPGRADEROLE is a free data retrieval call binding the contract method 0xb908afa8.
//
// Solidity: function UPGRADE_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeSession) UPGRADEROLE() ([32]byte, error) {
	return _RCCStake.Contract.UPGRADEROLE(&_RCCStake.CallOpts)
}

// UPGRADEROLE is a free data retrieval call binding the contract method 0xb908afa8.
//
// Solidity: function UPGRADE_ROLE() view returns(bytes32)
func (_RCCStake *RCCStakeCallerSession) UPGRADEROLE() ([32]byte, error) {
	return _RCCStake.Contract.UPGRADEROLE(&_RCCStake.CallOpts)
}

// ClaimPaused is a free data retrieval call binding the contract method 0xab5e124a.
//
// Solidity: function claimPaused() view returns(bool)
func (_RCCStake *RCCStakeCaller) ClaimPaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "claimPaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ClaimPaused is a free data retrieval call binding the contract method 0xab5e124a.
//
// Solidity: function claimPaused() view returns(bool)
func (_RCCStake *RCCStakeSession) ClaimPaused() (bool, error) {
	return _RCCStake.Contract.ClaimPaused(&_RCCStake.CallOpts)
}

// ClaimPaused is a free data retrieval call binding the contract method 0xab5e124a.
//
// Solidity: function claimPaused() view returns(bool)
func (_RCCStake *RCCStakeCallerSession) ClaimPaused() (bool, error) {
	return _RCCStake.Contract.ClaimPaused(&_RCCStake.CallOpts)
}

// EndBlock is a free data retrieval call binding the contract method 0x083c6323.
//
// Solidity: function endBlock() view returns(uint256)
func (_RCCStake *RCCStakeCaller) EndBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "endBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EndBlock is a free data retrieval call binding the contract method 0x083c6323.
//
// Solidity: function endBlock() view returns(uint256)
func (_RCCStake *RCCStakeSession) EndBlock() (*big.Int, error) {
	return _RCCStake.Contract.EndBlock(&_RCCStake.CallOpts)
}

// EndBlock is a free data retrieval call binding the contract method 0x083c6323.
//
// Solidity: function endBlock() view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) EndBlock() (*big.Int, error) {
	return _RCCStake.Contract.EndBlock(&_RCCStake.CallOpts)
}

// GetMultiplier is a free data retrieval call binding the contract method 0x8dbb1e3a.
//
// Solidity: function getMultiplier(uint256 _from, uint256 _to) view returns(uint256 multiplier)
func (_RCCStake *RCCStakeCaller) GetMultiplier(opts *bind.CallOpts, _from *big.Int, _to *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "getMultiplier", _from, _to)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMultiplier is a free data retrieval call binding the contract method 0x8dbb1e3a.
//
// Solidity: function getMultiplier(uint256 _from, uint256 _to) view returns(uint256 multiplier)
func (_RCCStake *RCCStakeSession) GetMultiplier(_from *big.Int, _to *big.Int) (*big.Int, error) {
	return _RCCStake.Contract.GetMultiplier(&_RCCStake.CallOpts, _from, _to)
}

// GetMultiplier is a free data retrieval call binding the contract method 0x8dbb1e3a.
//
// Solidity: function getMultiplier(uint256 _from, uint256 _to) view returns(uint256 multiplier)
func (_RCCStake *RCCStakeCallerSession) GetMultiplier(_from *big.Int, _to *big.Int) (*big.Int, error) {
	return _RCCStake.Contract.GetMultiplier(&_RCCStake.CallOpts, _from, _to)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RCCStake *RCCStakeCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RCCStake *RCCStakeSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _RCCStake.Contract.GetRoleAdmin(&_RCCStake.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RCCStake *RCCStakeCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _RCCStake.Contract.GetRoleAdmin(&_RCCStake.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RCCStake *RCCStakeCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RCCStake *RCCStakeSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _RCCStake.Contract.HasRole(&_RCCStake.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RCCStake *RCCStakeCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _RCCStake.Contract.HasRole(&_RCCStake.CallOpts, role, account)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RCCStake *RCCStakeCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RCCStake *RCCStakeSession) Paused() (bool, error) {
	return _RCCStake.Contract.Paused(&_RCCStake.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RCCStake *RCCStakeCallerSession) Paused() (bool, error) {
	return _RCCStake.Contract.Paused(&_RCCStake.CallOpts)
}

// PendingRCC is a free data retrieval call binding the contract method 0x3b82783e.
//
// Solidity: function pendingRCC(uint256 _pid, address _user) view returns(uint256)
func (_RCCStake *RCCStakeCaller) PendingRCC(opts *bind.CallOpts, _pid *big.Int, _user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "pendingRCC", _pid, _user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingRCC is a free data retrieval call binding the contract method 0x3b82783e.
//
// Solidity: function pendingRCC(uint256 _pid, address _user) view returns(uint256)
func (_RCCStake *RCCStakeSession) PendingRCC(_pid *big.Int, _user common.Address) (*big.Int, error) {
	return _RCCStake.Contract.PendingRCC(&_RCCStake.CallOpts, _pid, _user)
}

// PendingRCC is a free data retrieval call binding the contract method 0x3b82783e.
//
// Solidity: function pendingRCC(uint256 _pid, address _user) view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) PendingRCC(_pid *big.Int, _user common.Address) (*big.Int, error) {
	return _RCCStake.Contract.PendingRCC(&_RCCStake.CallOpts, _pid, _user)
}

// PendingRCCByBlockNumber is a free data retrieval call binding the contract method 0x41721ab7.
//
// Solidity: function pendingRCCByBlockNumber(uint256 _pid, address _user, uint256 _blockNumber) view returns(uint256)
func (_RCCStake *RCCStakeCaller) PendingRCCByBlockNumber(opts *bind.CallOpts, _pid *big.Int, _user common.Address, _blockNumber *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "pendingRCCByBlockNumber", _pid, _user, _blockNumber)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingRCCByBlockNumber is a free data retrieval call binding the contract method 0x41721ab7.
//
// Solidity: function pendingRCCByBlockNumber(uint256 _pid, address _user, uint256 _blockNumber) view returns(uint256)
func (_RCCStake *RCCStakeSession) PendingRCCByBlockNumber(_pid *big.Int, _user common.Address, _blockNumber *big.Int) (*big.Int, error) {
	return _RCCStake.Contract.PendingRCCByBlockNumber(&_RCCStake.CallOpts, _pid, _user, _blockNumber)
}

// PendingRCCByBlockNumber is a free data retrieval call binding the contract method 0x41721ab7.
//
// Solidity: function pendingRCCByBlockNumber(uint256 _pid, address _user, uint256 _blockNumber) view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) PendingRCCByBlockNumber(_pid *big.Int, _user common.Address, _blockNumber *big.Int) (*big.Int, error) {
	return _RCCStake.Contract.PendingRCCByBlockNumber(&_RCCStake.CallOpts, _pid, _user, _blockNumber)
}

// Pool is a free data retrieval call binding the contract method 0xfe313112.
//
// Solidity: function pool(uint256 ) view returns(address stTokenAddress, uint256 poolWeight, uint256 lastRewardBlock, uint256 accRCCPerST, uint256 stTokenAmount, uint256 minDepositAmount, uint256 unstakeLockedBlocks)
func (_RCCStake *RCCStakeCaller) Pool(opts *bind.CallOpts, arg0 *big.Int) (struct {
	StTokenAddress      common.Address
	PoolWeight          *big.Int
	LastRewardBlock     *big.Int
	AccRCCPerST         *big.Int
	StTokenAmount       *big.Int
	MinDepositAmount    *big.Int
	UnstakeLockedBlocks *big.Int
}, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "pool", arg0)

	outstruct := new(struct {
		StTokenAddress      common.Address
		PoolWeight          *big.Int
		LastRewardBlock     *big.Int
		AccRCCPerST         *big.Int
		StTokenAmount       *big.Int
		MinDepositAmount    *big.Int
		UnstakeLockedBlocks *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.StTokenAddress = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.PoolWeight = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.LastRewardBlock = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.AccRCCPerST = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.StTokenAmount = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.MinDepositAmount = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.UnstakeLockedBlocks = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Pool is a free data retrieval call binding the contract method 0xfe313112.
//
// Solidity: function pool(uint256 ) view returns(address stTokenAddress, uint256 poolWeight, uint256 lastRewardBlock, uint256 accRCCPerST, uint256 stTokenAmount, uint256 minDepositAmount, uint256 unstakeLockedBlocks)
func (_RCCStake *RCCStakeSession) Pool(arg0 *big.Int) (struct {
	StTokenAddress      common.Address
	PoolWeight          *big.Int
	LastRewardBlock     *big.Int
	AccRCCPerST         *big.Int
	StTokenAmount       *big.Int
	MinDepositAmount    *big.Int
	UnstakeLockedBlocks *big.Int
}, error) {
	return _RCCStake.Contract.Pool(&_RCCStake.CallOpts, arg0)
}

// Pool is a free data retrieval call binding the contract method 0xfe313112.
//
// Solidity: function pool(uint256 ) view returns(address stTokenAddress, uint256 poolWeight, uint256 lastRewardBlock, uint256 accRCCPerST, uint256 stTokenAmount, uint256 minDepositAmount, uint256 unstakeLockedBlocks)
func (_RCCStake *RCCStakeCallerSession) Pool(arg0 *big.Int) (struct {
	StTokenAddress      common.Address
	PoolWeight          *big.Int
	LastRewardBlock     *big.Int
	AccRCCPerST         *big.Int
	StTokenAmount       *big.Int
	MinDepositAmount    *big.Int
	UnstakeLockedBlocks *big.Int
}, error) {
	return _RCCStake.Contract.Pool(&_RCCStake.CallOpts, arg0)
}

// PoolLength is a free data retrieval call binding the contract method 0x081e3eda.
//
// Solidity: function poolLength() view returns(uint256)
func (_RCCStake *RCCStakeCaller) PoolLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "poolLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolLength is a free data retrieval call binding the contract method 0x081e3eda.
//
// Solidity: function poolLength() view returns(uint256)
func (_RCCStake *RCCStakeSession) PoolLength() (*big.Int, error) {
	return _RCCStake.Contract.PoolLength(&_RCCStake.CallOpts)
}

// PoolLength is a free data retrieval call binding the contract method 0x081e3eda.
//
// Solidity: function poolLength() view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) PoolLength() (*big.Int, error) {
	return _RCCStake.Contract.PoolLength(&_RCCStake.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RCCStake *RCCStakeCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RCCStake *RCCStakeSession) ProxiableUUID() ([32]byte, error) {
	return _RCCStake.Contract.ProxiableUUID(&_RCCStake.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RCCStake *RCCStakeCallerSession) ProxiableUUID() ([32]byte, error) {
	return _RCCStake.Contract.ProxiableUUID(&_RCCStake.CallOpts)
}

// RccPerBlock is a free data retrieval call binding the contract method 0x70ff0173.
//
// Solidity: function rccPerBlock() view returns(uint256)
func (_RCCStake *RCCStakeCaller) RccPerBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "rccPerBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RccPerBlock is a free data retrieval call binding the contract method 0x70ff0173.
//
// Solidity: function rccPerBlock() view returns(uint256)
func (_RCCStake *RCCStakeSession) RccPerBlock() (*big.Int, error) {
	return _RCCStake.Contract.RccPerBlock(&_RCCStake.CallOpts)
}

// RccPerBlock is a free data retrieval call binding the contract method 0x70ff0173.
//
// Solidity: function rccPerBlock() view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) RccPerBlock() (*big.Int, error) {
	return _RCCStake.Contract.RccPerBlock(&_RCCStake.CallOpts)
}

// StakingBalance is a free data retrieval call binding the contract method 0x11548234.
//
// Solidity: function stakingBalance(uint256 _pid, address _user) view returns(uint256)
func (_RCCStake *RCCStakeCaller) StakingBalance(opts *bind.CallOpts, _pid *big.Int, _user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "stakingBalance", _pid, _user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// StakingBalance is a free data retrieval call binding the contract method 0x11548234.
//
// Solidity: function stakingBalance(uint256 _pid, address _user) view returns(uint256)
func (_RCCStake *RCCStakeSession) StakingBalance(_pid *big.Int, _user common.Address) (*big.Int, error) {
	return _RCCStake.Contract.StakingBalance(&_RCCStake.CallOpts, _pid, _user)
}

// StakingBalance is a free data retrieval call binding the contract method 0x11548234.
//
// Solidity: function stakingBalance(uint256 _pid, address _user) view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) StakingBalance(_pid *big.Int, _user common.Address) (*big.Int, error) {
	return _RCCStake.Contract.StakingBalance(&_RCCStake.CallOpts, _pid, _user)
}

// StartBlock is a free data retrieval call binding the contract method 0x48cd4cb1.
//
// Solidity: function startBlock() view returns(uint256)
func (_RCCStake *RCCStakeCaller) StartBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "startBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// StartBlock is a free data retrieval call binding the contract method 0x48cd4cb1.
//
// Solidity: function startBlock() view returns(uint256)
func (_RCCStake *RCCStakeSession) StartBlock() (*big.Int, error) {
	return _RCCStake.Contract.StartBlock(&_RCCStake.CallOpts)
}

// StartBlock is a free data retrieval call binding the contract method 0x48cd4cb1.
//
// Solidity: function startBlock() view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) StartBlock() (*big.Int, error) {
	return _RCCStake.Contract.StartBlock(&_RCCStake.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RCCStake *RCCStakeCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RCCStake *RCCStakeSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _RCCStake.Contract.SupportsInterface(&_RCCStake.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RCCStake *RCCStakeCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _RCCStake.Contract.SupportsInterface(&_RCCStake.CallOpts, interfaceId)
}

// TotalPoolWeight is a free data retrieval call binding the contract method 0x02559004.
//
// Solidity: function totalPoolWeight() view returns(uint256)
func (_RCCStake *RCCStakeCaller) TotalPoolWeight(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "totalPoolWeight")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalPoolWeight is a free data retrieval call binding the contract method 0x02559004.
//
// Solidity: function totalPoolWeight() view returns(uint256)
func (_RCCStake *RCCStakeSession) TotalPoolWeight() (*big.Int, error) {
	return _RCCStake.Contract.TotalPoolWeight(&_RCCStake.CallOpts)
}

// TotalPoolWeight is a free data retrieval call binding the contract method 0x02559004.
//
// Solidity: function totalPoolWeight() view returns(uint256)
func (_RCCStake *RCCStakeCallerSession) TotalPoolWeight() (*big.Int, error) {
	return _RCCStake.Contract.TotalPoolWeight(&_RCCStake.CallOpts)
}

// User is a free data retrieval call binding the contract method 0x37849b3c.
//
// Solidity: function user(uint256 , address ) view returns(uint256 stAmount, uint256 finishedRCC, uint256 pendingRCC)
func (_RCCStake *RCCStakeCaller) User(opts *bind.CallOpts, arg0 *big.Int, arg1 common.Address) (struct {
	StAmount    *big.Int
	FinishedRCC *big.Int
	PendingRCC  *big.Int
}, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "user", arg0, arg1)

	outstruct := new(struct {
		StAmount    *big.Int
		FinishedRCC *big.Int
		PendingRCC  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.StAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FinishedRCC = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.PendingRCC = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// User is a free data retrieval call binding the contract method 0x37849b3c.
//
// Solidity: function user(uint256 , address ) view returns(uint256 stAmount, uint256 finishedRCC, uint256 pendingRCC)
func (_RCCStake *RCCStakeSession) User(arg0 *big.Int, arg1 common.Address) (struct {
	StAmount    *big.Int
	FinishedRCC *big.Int
	PendingRCC  *big.Int
}, error) {
	return _RCCStake.Contract.User(&_RCCStake.CallOpts, arg0, arg1)
}

// User is a free data retrieval call binding the contract method 0x37849b3c.
//
// Solidity: function user(uint256 , address ) view returns(uint256 stAmount, uint256 finishedRCC, uint256 pendingRCC)
func (_RCCStake *RCCStakeCallerSession) User(arg0 *big.Int, arg1 common.Address) (struct {
	StAmount    *big.Int
	FinishedRCC *big.Int
	PendingRCC  *big.Int
}, error) {
	return _RCCStake.Contract.User(&_RCCStake.CallOpts, arg0, arg1)
}

// WithdrawAmount is a free data retrieval call binding the contract method 0xff423357.
//
// Solidity: function withdrawAmount(uint256 _pid, address _user) view returns(uint256 requestAmount, uint256 pendingWithdrawAmount)
func (_RCCStake *RCCStakeCaller) WithdrawAmount(opts *bind.CallOpts, _pid *big.Int, _user common.Address) (struct {
	RequestAmount         *big.Int
	PendingWithdrawAmount *big.Int
}, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "withdrawAmount", _pid, _user)

	outstruct := new(struct {
		RequestAmount         *big.Int
		PendingWithdrawAmount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.RequestAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.PendingWithdrawAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// WithdrawAmount is a free data retrieval call binding the contract method 0xff423357.
//
// Solidity: function withdrawAmount(uint256 _pid, address _user) view returns(uint256 requestAmount, uint256 pendingWithdrawAmount)
func (_RCCStake *RCCStakeSession) WithdrawAmount(_pid *big.Int, _user common.Address) (struct {
	RequestAmount         *big.Int
	PendingWithdrawAmount *big.Int
}, error) {
	return _RCCStake.Contract.WithdrawAmount(&_RCCStake.CallOpts, _pid, _user)
}

// WithdrawAmount is a free data retrieval call binding the contract method 0xff423357.
//
// Solidity: function withdrawAmount(uint256 _pid, address _user) view returns(uint256 requestAmount, uint256 pendingWithdrawAmount)
func (_RCCStake *RCCStakeCallerSession) WithdrawAmount(_pid *big.Int, _user common.Address) (struct {
	RequestAmount         *big.Int
	PendingWithdrawAmount *big.Int
}, error) {
	return _RCCStake.Contract.WithdrawAmount(&_RCCStake.CallOpts, _pid, _user)
}

// WithdrawPaused is a free data retrieval call binding the contract method 0x2f3ffb9f.
//
// Solidity: function withdrawPaused() view returns(bool)
func (_RCCStake *RCCStakeCaller) WithdrawPaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RCCStake.contract.Call(opts, &out, "withdrawPaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// WithdrawPaused is a free data retrieval call binding the contract method 0x2f3ffb9f.
//
// Solidity: function withdrawPaused() view returns(bool)
func (_RCCStake *RCCStakeSession) WithdrawPaused() (bool, error) {
	return _RCCStake.Contract.WithdrawPaused(&_RCCStake.CallOpts)
}

// WithdrawPaused is a free data retrieval call binding the contract method 0x2f3ffb9f.
//
// Solidity: function withdrawPaused() view returns(bool)
func (_RCCStake *RCCStakeCallerSession) WithdrawPaused() (bool, error) {
	return _RCCStake.Contract.WithdrawPaused(&_RCCStake.CallOpts)
}

// AddPool is a paid mutator transaction binding the contract method 0xb6d9d919.
//
// Solidity: function addPool(address _stTokenAddress, uint256 _poolWeight, uint256 _minDepositAmount, uint256 _unstakeLockedBlocks, bool _withUpdate) returns()
func (_RCCStake *RCCStakeTransactor) AddPool(opts *bind.TransactOpts, _stTokenAddress common.Address, _poolWeight *big.Int, _minDepositAmount *big.Int, _unstakeLockedBlocks *big.Int, _withUpdate bool) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "addPool", _stTokenAddress, _poolWeight, _minDepositAmount, _unstakeLockedBlocks, _withUpdate)
}

// AddPool is a paid mutator transaction binding the contract method 0xb6d9d919.
//
// Solidity: function addPool(address _stTokenAddress, uint256 _poolWeight, uint256 _minDepositAmount, uint256 _unstakeLockedBlocks, bool _withUpdate) returns()
func (_RCCStake *RCCStakeSession) AddPool(_stTokenAddress common.Address, _poolWeight *big.Int, _minDepositAmount *big.Int, _unstakeLockedBlocks *big.Int, _withUpdate bool) (*types.Transaction, error) {
	return _RCCStake.Contract.AddPool(&_RCCStake.TransactOpts, _stTokenAddress, _poolWeight, _minDepositAmount, _unstakeLockedBlocks, _withUpdate)
}

// AddPool is a paid mutator transaction binding the contract method 0xb6d9d919.
//
// Solidity: function addPool(address _stTokenAddress, uint256 _poolWeight, uint256 _minDepositAmount, uint256 _unstakeLockedBlocks, bool _withUpdate) returns()
func (_RCCStake *RCCStakeTransactorSession) AddPool(_stTokenAddress common.Address, _poolWeight *big.Int, _minDepositAmount *big.Int, _unstakeLockedBlocks *big.Int, _withUpdate bool) (*types.Transaction, error) {
	return _RCCStake.Contract.AddPool(&_RCCStake.TransactOpts, _stTokenAddress, _poolWeight, _minDepositAmount, _unstakeLockedBlocks, _withUpdate)
}

// Claim is a paid mutator transaction binding the contract method 0x379607f5.
//
// Solidity: function claim(uint256 _pid) returns()
func (_RCCStake *RCCStakeTransactor) Claim(opts *bind.TransactOpts, _pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "claim", _pid)
}

// Claim is a paid mutator transaction binding the contract method 0x379607f5.
//
// Solidity: function claim(uint256 _pid) returns()
func (_RCCStake *RCCStakeSession) Claim(_pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Claim(&_RCCStake.TransactOpts, _pid)
}

// Claim is a paid mutator transaction binding the contract method 0x379607f5.
//
// Solidity: function claim(uint256 _pid) returns()
func (_RCCStake *RCCStakeTransactorSession) Claim(_pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Claim(&_RCCStake.TransactOpts, _pid)
}

// Deposit is a paid mutator transaction binding the contract method 0xe2bbb158.
//
// Solidity: function deposit(uint256 _pid, uint256 _amount) returns()
func (_RCCStake *RCCStakeTransactor) Deposit(opts *bind.TransactOpts, _pid *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "deposit", _pid, _amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xe2bbb158.
//
// Solidity: function deposit(uint256 _pid, uint256 _amount) returns()
func (_RCCStake *RCCStakeSession) Deposit(_pid *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Deposit(&_RCCStake.TransactOpts, _pid, _amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xe2bbb158.
//
// Solidity: function deposit(uint256 _pid, uint256 _amount) returns()
func (_RCCStake *RCCStakeTransactorSession) Deposit(_pid *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Deposit(&_RCCStake.TransactOpts, _pid, _amount)
}

// DepositETH is a paid mutator transaction binding the contract method 0xf6326fb3.
//
// Solidity: function depositETH() payable returns()
func (_RCCStake *RCCStakeTransactor) DepositETH(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "depositETH")
}

// DepositETH is a paid mutator transaction binding the contract method 0xf6326fb3.
//
// Solidity: function depositETH() payable returns()
func (_RCCStake *RCCStakeSession) DepositETH() (*types.Transaction, error) {
	return _RCCStake.Contract.DepositETH(&_RCCStake.TransactOpts)
}

// DepositETH is a paid mutator transaction binding the contract method 0xf6326fb3.
//
// Solidity: function depositETH() payable returns()
func (_RCCStake *RCCStakeTransactorSession) DepositETH() (*types.Transaction, error) {
	return _RCCStake.Contract.DepositETH(&_RCCStake.TransactOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RCCStake *RCCStakeTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RCCStake *RCCStakeSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.GrantRole(&_RCCStake.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RCCStake *RCCStakeTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.GrantRole(&_RCCStake.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x4ec81af1.
//
// Solidity: function initialize(address _RCC, uint256 _startBlock, uint256 _endBlock, uint256 _rccPerBlock) returns()
func (_RCCStake *RCCStakeTransactor) Initialize(opts *bind.TransactOpts, _RCC common.Address, _startBlock *big.Int, _endBlock *big.Int, _rccPerBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "initialize", _RCC, _startBlock, _endBlock, _rccPerBlock)
}

// Initialize is a paid mutator transaction binding the contract method 0x4ec81af1.
//
// Solidity: function initialize(address _RCC, uint256 _startBlock, uint256 _endBlock, uint256 _rccPerBlock) returns()
func (_RCCStake *RCCStakeSession) Initialize(_RCC common.Address, _startBlock *big.Int, _endBlock *big.Int, _rccPerBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Initialize(&_RCCStake.TransactOpts, _RCC, _startBlock, _endBlock, _rccPerBlock)
}

// Initialize is a paid mutator transaction binding the contract method 0x4ec81af1.
//
// Solidity: function initialize(address _RCC, uint256 _startBlock, uint256 _endBlock, uint256 _rccPerBlock) returns()
func (_RCCStake *RCCStakeTransactorSession) Initialize(_RCC common.Address, _startBlock *big.Int, _endBlock *big.Int, _rccPerBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Initialize(&_RCCStake.TransactOpts, _RCC, _startBlock, _endBlock, _rccPerBlock)
}

// MassUpdatePools is a paid mutator transaction binding the contract method 0x630b5ba1.
//
// Solidity: function massUpdatePools() returns()
func (_RCCStake *RCCStakeTransactor) MassUpdatePools(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "massUpdatePools")
}

// MassUpdatePools is a paid mutator transaction binding the contract method 0x630b5ba1.
//
// Solidity: function massUpdatePools() returns()
func (_RCCStake *RCCStakeSession) MassUpdatePools() (*types.Transaction, error) {
	return _RCCStake.Contract.MassUpdatePools(&_RCCStake.TransactOpts)
}

// MassUpdatePools is a paid mutator transaction binding the contract method 0x630b5ba1.
//
// Solidity: function massUpdatePools() returns()
func (_RCCStake *RCCStakeTransactorSession) MassUpdatePools() (*types.Transaction, error) {
	return _RCCStake.Contract.MassUpdatePools(&_RCCStake.TransactOpts)
}

// PauseClaim is a paid mutator transaction binding the contract method 0x8ff095f9.
//
// Solidity: function pauseClaim() returns()
func (_RCCStake *RCCStakeTransactor) PauseClaim(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "pauseClaim")
}

// PauseClaim is a paid mutator transaction binding the contract method 0x8ff095f9.
//
// Solidity: function pauseClaim() returns()
func (_RCCStake *RCCStakeSession) PauseClaim() (*types.Transaction, error) {
	return _RCCStake.Contract.PauseClaim(&_RCCStake.TransactOpts)
}

// PauseClaim is a paid mutator transaction binding the contract method 0x8ff095f9.
//
// Solidity: function pauseClaim() returns()
func (_RCCStake *RCCStakeTransactorSession) PauseClaim() (*types.Transaction, error) {
	return _RCCStake.Contract.PauseClaim(&_RCCStake.TransactOpts)
}

// PauseWithdraw is a paid mutator transaction binding the contract method 0x6155e3de.
//
// Solidity: function pauseWithdraw() returns()
func (_RCCStake *RCCStakeTransactor) PauseWithdraw(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "pauseWithdraw")
}

// PauseWithdraw is a paid mutator transaction binding the contract method 0x6155e3de.
//
// Solidity: function pauseWithdraw() returns()
func (_RCCStake *RCCStakeSession) PauseWithdraw() (*types.Transaction, error) {
	return _RCCStake.Contract.PauseWithdraw(&_RCCStake.TransactOpts)
}

// PauseWithdraw is a paid mutator transaction binding the contract method 0x6155e3de.
//
// Solidity: function pauseWithdraw() returns()
func (_RCCStake *RCCStakeTransactorSession) PauseWithdraw() (*types.Transaction, error) {
	return _RCCStake.Contract.PauseWithdraw(&_RCCStake.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_RCCStake *RCCStakeTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_RCCStake *RCCStakeSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.RenounceRole(&_RCCStake.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_RCCStake *RCCStakeTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.RenounceRole(&_RCCStake.TransactOpts, role, callerConfirmation)
}

// RestakeBySystem is a paid mutator transaction binding the contract method 0x4a4ec609.
//
// Solidity: function restakeBySystem(uint256 _pid, address _user) returns()
func (_RCCStake *RCCStakeTransactor) RestakeBySystem(opts *bind.TransactOpts, _pid *big.Int, _user common.Address) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "restakeBySystem", _pid, _user)
}

// RestakeBySystem is a paid mutator transaction binding the contract method 0x4a4ec609.
//
// Solidity: function restakeBySystem(uint256 _pid, address _user) returns()
func (_RCCStake *RCCStakeSession) RestakeBySystem(_pid *big.Int, _user common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.RestakeBySystem(&_RCCStake.TransactOpts, _pid, _user)
}

// RestakeBySystem is a paid mutator transaction binding the contract method 0x4a4ec609.
//
// Solidity: function restakeBySystem(uint256 _pid, address _user) returns()
func (_RCCStake *RCCStakeTransactorSession) RestakeBySystem(_pid *big.Int, _user common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.RestakeBySystem(&_RCCStake.TransactOpts, _pid, _user)
}

// RestakeByUser is a paid mutator transaction binding the contract method 0xf80e79d7.
//
// Solidity: function restakeByUser(uint256 _pid) returns()
func (_RCCStake *RCCStakeTransactor) RestakeByUser(opts *bind.TransactOpts, _pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "restakeByUser", _pid)
}

// RestakeByUser is a paid mutator transaction binding the contract method 0xf80e79d7.
//
// Solidity: function restakeByUser(uint256 _pid) returns()
func (_RCCStake *RCCStakeSession) RestakeByUser(_pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.RestakeByUser(&_RCCStake.TransactOpts, _pid)
}

// RestakeByUser is a paid mutator transaction binding the contract method 0xf80e79d7.
//
// Solidity: function restakeByUser(uint256 _pid) returns()
func (_RCCStake *RCCStakeTransactorSession) RestakeByUser(_pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.RestakeByUser(&_RCCStake.TransactOpts, _pid)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RCCStake *RCCStakeTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RCCStake *RCCStakeSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.RevokeRole(&_RCCStake.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RCCStake *RCCStakeTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.RevokeRole(&_RCCStake.TransactOpts, role, account)
}

// SetEndBlock is a paid mutator transaction binding the contract method 0xc713aa94.
//
// Solidity: function setEndBlock(uint256 _endBlock) returns()
func (_RCCStake *RCCStakeTransactor) SetEndBlock(opts *bind.TransactOpts, _endBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "setEndBlock", _endBlock)
}

// SetEndBlock is a paid mutator transaction binding the contract method 0xc713aa94.
//
// Solidity: function setEndBlock(uint256 _endBlock) returns()
func (_RCCStake *RCCStakeSession) SetEndBlock(_endBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.SetEndBlock(&_RCCStake.TransactOpts, _endBlock)
}

// SetEndBlock is a paid mutator transaction binding the contract method 0xc713aa94.
//
// Solidity: function setEndBlock(uint256 _endBlock) returns()
func (_RCCStake *RCCStakeTransactorSession) SetEndBlock(_endBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.SetEndBlock(&_RCCStake.TransactOpts, _endBlock)
}

// SetPoolWeight is a paid mutator transaction binding the contract method 0xfad07ece.
//
// Solidity: function setPoolWeight(uint256 _pid, uint256 _poolWeight, bool _withUpdate) returns()
func (_RCCStake *RCCStakeTransactor) SetPoolWeight(opts *bind.TransactOpts, _pid *big.Int, _poolWeight *big.Int, _withUpdate bool) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "setPoolWeight", _pid, _poolWeight, _withUpdate)
}

// SetPoolWeight is a paid mutator transaction binding the contract method 0xfad07ece.
//
// Solidity: function setPoolWeight(uint256 _pid, uint256 _poolWeight, bool _withUpdate) returns()
func (_RCCStake *RCCStakeSession) SetPoolWeight(_pid *big.Int, _poolWeight *big.Int, _withUpdate bool) (*types.Transaction, error) {
	return _RCCStake.Contract.SetPoolWeight(&_RCCStake.TransactOpts, _pid, _poolWeight, _withUpdate)
}

// SetPoolWeight is a paid mutator transaction binding the contract method 0xfad07ece.
//
// Solidity: function setPoolWeight(uint256 _pid, uint256 _poolWeight, bool _withUpdate) returns()
func (_RCCStake *RCCStakeTransactorSession) SetPoolWeight(_pid *big.Int, _poolWeight *big.Int, _withUpdate bool) (*types.Transaction, error) {
	return _RCCStake.Contract.SetPoolWeight(&_RCCStake.TransactOpts, _pid, _poolWeight, _withUpdate)
}

// SetRCC is a paid mutator transaction binding the contract method 0xf5485d32.
//
// Solidity: function setRCC(address _RCC) returns()
func (_RCCStake *RCCStakeTransactor) SetRCC(opts *bind.TransactOpts, _RCC common.Address) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "setRCC", _RCC)
}

// SetRCC is a paid mutator transaction binding the contract method 0xf5485d32.
//
// Solidity: function setRCC(address _RCC) returns()
func (_RCCStake *RCCStakeSession) SetRCC(_RCC common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.SetRCC(&_RCCStake.TransactOpts, _RCC)
}

// SetRCC is a paid mutator transaction binding the contract method 0xf5485d32.
//
// Solidity: function setRCC(address _RCC) returns()
func (_RCCStake *RCCStakeTransactorSession) SetRCC(_RCC common.Address) (*types.Transaction, error) {
	return _RCCStake.Contract.SetRCC(&_RCCStake.TransactOpts, _RCC)
}

// SetRCCPerBlock is a paid mutator transaction binding the contract method 0xbed66c08.
//
// Solidity: function setRCCPerBlock(uint256 _rccPerBlock) returns()
func (_RCCStake *RCCStakeTransactor) SetRCCPerBlock(opts *bind.TransactOpts, _rccPerBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "setRCCPerBlock", _rccPerBlock)
}

// SetRCCPerBlock is a paid mutator transaction binding the contract method 0xbed66c08.
//
// Solidity: function setRCCPerBlock(uint256 _rccPerBlock) returns()
func (_RCCStake *RCCStakeSession) SetRCCPerBlock(_rccPerBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.SetRCCPerBlock(&_RCCStake.TransactOpts, _rccPerBlock)
}

// SetRCCPerBlock is a paid mutator transaction binding the contract method 0xbed66c08.
//
// Solidity: function setRCCPerBlock(uint256 _rccPerBlock) returns()
func (_RCCStake *RCCStakeTransactorSession) SetRCCPerBlock(_rccPerBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.SetRCCPerBlock(&_RCCStake.TransactOpts, _rccPerBlock)
}

// SetStartBlock is a paid mutator transaction binding the contract method 0xf35e4a6e.
//
// Solidity: function setStartBlock(uint256 _startBlock) returns()
func (_RCCStake *RCCStakeTransactor) SetStartBlock(opts *bind.TransactOpts, _startBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "setStartBlock", _startBlock)
}

// SetStartBlock is a paid mutator transaction binding the contract method 0xf35e4a6e.
//
// Solidity: function setStartBlock(uint256 _startBlock) returns()
func (_RCCStake *RCCStakeSession) SetStartBlock(_startBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.SetStartBlock(&_RCCStake.TransactOpts, _startBlock)
}

// SetStartBlock is a paid mutator transaction binding the contract method 0xf35e4a6e.
//
// Solidity: function setStartBlock(uint256 _startBlock) returns()
func (_RCCStake *RCCStakeTransactorSession) SetStartBlock(_startBlock *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.SetStartBlock(&_RCCStake.TransactOpts, _startBlock)
}

// UnpauseClaim is a paid mutator transaction binding the contract method 0xde065caa.
//
// Solidity: function unpauseClaim() returns()
func (_RCCStake *RCCStakeTransactor) UnpauseClaim(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "unpauseClaim")
}

// UnpauseClaim is a paid mutator transaction binding the contract method 0xde065caa.
//
// Solidity: function unpauseClaim() returns()
func (_RCCStake *RCCStakeSession) UnpauseClaim() (*types.Transaction, error) {
	return _RCCStake.Contract.UnpauseClaim(&_RCCStake.TransactOpts)
}

// UnpauseClaim is a paid mutator transaction binding the contract method 0xde065caa.
//
// Solidity: function unpauseClaim() returns()
func (_RCCStake *RCCStakeTransactorSession) UnpauseClaim() (*types.Transaction, error) {
	return _RCCStake.Contract.UnpauseClaim(&_RCCStake.TransactOpts)
}

// UnpauseWithdraw is a paid mutator transaction binding the contract method 0x5bb6d007.
//
// Solidity: function unpauseWithdraw() returns()
func (_RCCStake *RCCStakeTransactor) UnpauseWithdraw(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "unpauseWithdraw")
}

// UnpauseWithdraw is a paid mutator transaction binding the contract method 0x5bb6d007.
//
// Solidity: function unpauseWithdraw() returns()
func (_RCCStake *RCCStakeSession) UnpauseWithdraw() (*types.Transaction, error) {
	return _RCCStake.Contract.UnpauseWithdraw(&_RCCStake.TransactOpts)
}

// UnpauseWithdraw is a paid mutator transaction binding the contract method 0x5bb6d007.
//
// Solidity: function unpauseWithdraw() returns()
func (_RCCStake *RCCStakeTransactorSession) UnpauseWithdraw() (*types.Transaction, error) {
	return _RCCStake.Contract.UnpauseWithdraw(&_RCCStake.TransactOpts)
}

// Unstake is a paid mutator transaction binding the contract method 0x9e2c8a5b.
//
// Solidity: function unstake(uint256 _pid, uint256 _amount) returns()
func (_RCCStake *RCCStakeTransactor) Unstake(opts *bind.TransactOpts, _pid *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "unstake", _pid, _amount)
}

// Unstake is a paid mutator transaction binding the contract method 0x9e2c8a5b.
//
// Solidity: function unstake(uint256 _pid, uint256 _amount) returns()
func (_RCCStake *RCCStakeSession) Unstake(_pid *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Unstake(&_RCCStake.TransactOpts, _pid, _amount)
}

// Unstake is a paid mutator transaction binding the contract method 0x9e2c8a5b.
//
// Solidity: function unstake(uint256 _pid, uint256 _amount) returns()
func (_RCCStake *RCCStakeTransactorSession) Unstake(_pid *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Unstake(&_RCCStake.TransactOpts, _pid, _amount)
}

// UpdatePool is a paid mutator transaction binding the contract method 0x51eb05a6.
//
// Solidity: function updatePool(uint256 _pid) returns()
func (_RCCStake *RCCStakeTransactor) UpdatePool(opts *bind.TransactOpts, _pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "updatePool", _pid)
}

// UpdatePool is a paid mutator transaction binding the contract method 0x51eb05a6.
//
// Solidity: function updatePool(uint256 _pid) returns()
func (_RCCStake *RCCStakeSession) UpdatePool(_pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.UpdatePool(&_RCCStake.TransactOpts, _pid)
}

// UpdatePool is a paid mutator transaction binding the contract method 0x51eb05a6.
//
// Solidity: function updatePool(uint256 _pid) returns()
func (_RCCStake *RCCStakeTransactorSession) UpdatePool(_pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.UpdatePool(&_RCCStake.TransactOpts, _pid)
}

// UpdatePool0 is a paid mutator transaction binding the contract method 0xd86c0444.
//
// Solidity: function updatePool(uint256 _pid, uint256 _minDepositAmount, uint256 _unstakeLockedBlocks) returns()
func (_RCCStake *RCCStakeTransactor) UpdatePool0(opts *bind.TransactOpts, _pid *big.Int, _minDepositAmount *big.Int, _unstakeLockedBlocks *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "updatePool0", _pid, _minDepositAmount, _unstakeLockedBlocks)
}

// UpdatePool0 is a paid mutator transaction binding the contract method 0xd86c0444.
//
// Solidity: function updatePool(uint256 _pid, uint256 _minDepositAmount, uint256 _unstakeLockedBlocks) returns()
func (_RCCStake *RCCStakeSession) UpdatePool0(_pid *big.Int, _minDepositAmount *big.Int, _unstakeLockedBlocks *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.UpdatePool0(&_RCCStake.TransactOpts, _pid, _minDepositAmount, _unstakeLockedBlocks)
}

// UpdatePool0 is a paid mutator transaction binding the contract method 0xd86c0444.
//
// Solidity: function updatePool(uint256 _pid, uint256 _minDepositAmount, uint256 _unstakeLockedBlocks) returns()
func (_RCCStake *RCCStakeTransactorSession) UpdatePool0(_pid *big.Int, _minDepositAmount *big.Int, _unstakeLockedBlocks *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.UpdatePool0(&_RCCStake.TransactOpts, _pid, _minDepositAmount, _unstakeLockedBlocks)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_RCCStake *RCCStakeTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_RCCStake *RCCStakeSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RCCStake.Contract.UpgradeToAndCall(&_RCCStake.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_RCCStake *RCCStakeTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RCCStake.Contract.UpgradeToAndCall(&_RCCStake.TransactOpts, newImplementation, data)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 _pid) returns()
func (_RCCStake *RCCStakeTransactor) Withdraw(opts *bind.TransactOpts, _pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.contract.Transact(opts, "withdraw", _pid)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 _pid) returns()
func (_RCCStake *RCCStakeSession) Withdraw(_pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Withdraw(&_RCCStake.TransactOpts, _pid)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 _pid) returns()
func (_RCCStake *RCCStakeTransactorSession) Withdraw(_pid *big.Int) (*types.Transaction, error) {
	return _RCCStake.Contract.Withdraw(&_RCCStake.TransactOpts, _pid)
}

// RCCStakeAddPoolIterator is returned from FilterAddPool and is used to iterate over the raw logs and unpacked data for AddPool events raised by the RCCStake contract.
type RCCStakeAddPoolIterator struct {
	Event *RCCStakeAddPool // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeAddPoolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeAddPool)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeAddPool)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeAddPoolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeAddPoolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeAddPool represents a AddPool event raised by the RCCStake contract.
type RCCStakeAddPool struct {
	StTokenAddress      common.Address
	PoolWeight          *big.Int
	LastRewardBlock     *big.Int
	MinDepositAmount    *big.Int
	UnstakeLockedBlocks *big.Int
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterAddPool is a free log retrieval operation binding the contract event 0x0fa296fce13e7a0e622b3a892e66220c248337289483a3cfa4130cde0caa1346.
//
// Solidity: event AddPool(address indexed stTokenAddress, uint256 indexed poolWeight, uint256 indexed lastRewardBlock, uint256 minDepositAmount, uint256 unstakeLockedBlocks)
func (_RCCStake *RCCStakeFilterer) FilterAddPool(opts *bind.FilterOpts, stTokenAddress []common.Address, poolWeight []*big.Int, lastRewardBlock []*big.Int) (*RCCStakeAddPoolIterator, error) {

	var stTokenAddressRule []interface{}
	for _, stTokenAddressItem := range stTokenAddress {
		stTokenAddressRule = append(stTokenAddressRule, stTokenAddressItem)
	}
	var poolWeightRule []interface{}
	for _, poolWeightItem := range poolWeight {
		poolWeightRule = append(poolWeightRule, poolWeightItem)
	}
	var lastRewardBlockRule []interface{}
	for _, lastRewardBlockItem := range lastRewardBlock {
		lastRewardBlockRule = append(lastRewardBlockRule, lastRewardBlockItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "AddPool", stTokenAddressRule, poolWeightRule, lastRewardBlockRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeAddPoolIterator{contract: _RCCStake.contract, event: "AddPool", logs: logs, sub: sub}, nil
}

// WatchAddPool is a free log subscription operation binding the contract event 0x0fa296fce13e7a0e622b3a892e66220c248337289483a3cfa4130cde0caa1346.
//
// Solidity: event AddPool(address indexed stTokenAddress, uint256 indexed poolWeight, uint256 indexed lastRewardBlock, uint256 minDepositAmount, uint256 unstakeLockedBlocks)
func (_RCCStake *RCCStakeFilterer) WatchAddPool(opts *bind.WatchOpts, sink chan<- *RCCStakeAddPool, stTokenAddress []common.Address, poolWeight []*big.Int, lastRewardBlock []*big.Int) (event.Subscription, error) {

	var stTokenAddressRule []interface{}
	for _, stTokenAddressItem := range stTokenAddress {
		stTokenAddressRule = append(stTokenAddressRule, stTokenAddressItem)
	}
	var poolWeightRule []interface{}
	for _, poolWeightItem := range poolWeight {
		poolWeightRule = append(poolWeightRule, poolWeightItem)
	}
	var lastRewardBlockRule []interface{}
	for _, lastRewardBlockItem := range lastRewardBlock {
		lastRewardBlockRule = append(lastRewardBlockRule, lastRewardBlockItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "AddPool", stTokenAddressRule, poolWeightRule, lastRewardBlockRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeAddPool)
				if err := _RCCStake.contract.UnpackLog(event, "AddPool", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAddPool is a log parse operation binding the contract event 0x0fa296fce13e7a0e622b3a892e66220c248337289483a3cfa4130cde0caa1346.
//
// Solidity: event AddPool(address indexed stTokenAddress, uint256 indexed poolWeight, uint256 indexed lastRewardBlock, uint256 minDepositAmount, uint256 unstakeLockedBlocks)
func (_RCCStake *RCCStakeFilterer) ParseAddPool(log types.Log) (*RCCStakeAddPool, error) {
	event := new(RCCStakeAddPool)
	if err := _RCCStake.contract.UnpackLog(event, "AddPool", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeAutoRestakeBySystemIterator is returned from FilterAutoRestakeBySystem and is used to iterate over the raw logs and unpacked data for AutoRestakeBySystem events raised by the RCCStake contract.
type RCCStakeAutoRestakeBySystemIterator struct {
	Event *RCCStakeAutoRestakeBySystem // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeAutoRestakeBySystemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeAutoRestakeBySystem)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeAutoRestakeBySystem)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeAutoRestakeBySystemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeAutoRestakeBySystemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeAutoRestakeBySystem represents a AutoRestakeBySystem event raised by the RCCStake contract.
type RCCStakeAutoRestakeBySystem struct {
	Pid  *big.Int
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterAutoRestakeBySystem is a free log retrieval operation binding the contract event 0x576ec3b360f140d87afea4d5a33ad02de474575ed2072856aed14eacde0d03db.
//
// Solidity: event AutoRestakeBySystem(uint256 indexed pid, address indexed user)
func (_RCCStake *RCCStakeFilterer) FilterAutoRestakeBySystem(opts *bind.FilterOpts, pid []*big.Int, user []common.Address) (*RCCStakeAutoRestakeBySystemIterator, error) {

	var pidRule []interface{}
	for _, pidItem := range pid {
		pidRule = append(pidRule, pidItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "AutoRestakeBySystem", pidRule, userRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeAutoRestakeBySystemIterator{contract: _RCCStake.contract, event: "AutoRestakeBySystem", logs: logs, sub: sub}, nil
}

// WatchAutoRestakeBySystem is a free log subscription operation binding the contract event 0x576ec3b360f140d87afea4d5a33ad02de474575ed2072856aed14eacde0d03db.
//
// Solidity: event AutoRestakeBySystem(uint256 indexed pid, address indexed user)
func (_RCCStake *RCCStakeFilterer) WatchAutoRestakeBySystem(opts *bind.WatchOpts, sink chan<- *RCCStakeAutoRestakeBySystem, pid []*big.Int, user []common.Address) (event.Subscription, error) {

	var pidRule []interface{}
	for _, pidItem := range pid {
		pidRule = append(pidRule, pidItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "AutoRestakeBySystem", pidRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeAutoRestakeBySystem)
				if err := _RCCStake.contract.UnpackLog(event, "AutoRestakeBySystem", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAutoRestakeBySystem is a log parse operation binding the contract event 0x576ec3b360f140d87afea4d5a33ad02de474575ed2072856aed14eacde0d03db.
//
// Solidity: event AutoRestakeBySystem(uint256 indexed pid, address indexed user)
func (_RCCStake *RCCStakeFilterer) ParseAutoRestakeBySystem(log types.Log) (*RCCStakeAutoRestakeBySystem, error) {
	event := new(RCCStakeAutoRestakeBySystem)
	if err := _RCCStake.contract.UnpackLog(event, "AutoRestakeBySystem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeClaimIterator is returned from FilterClaim and is used to iterate over the raw logs and unpacked data for Claim events raised by the RCCStake contract.
type RCCStakeClaimIterator struct {
	Event *RCCStakeClaim // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeClaimIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeClaim)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeClaim)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeClaimIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeClaimIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeClaim represents a Claim event raised by the RCCStake contract.
type RCCStakeClaim struct {
	User      common.Address
	PoolId    *big.Int
	RccReward *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterClaim is a free log retrieval operation binding the contract event 0x34fcbac0073d7c3d388e51312faf357774904998eeb8fca628b9e6f65ee1cbf7.
//
// Solidity: event Claim(address indexed user, uint256 indexed poolId, uint256 rccReward)
func (_RCCStake *RCCStakeFilterer) FilterClaim(opts *bind.FilterOpts, user []common.Address, poolId []*big.Int) (*RCCStakeClaimIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "Claim", userRule, poolIdRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeClaimIterator{contract: _RCCStake.contract, event: "Claim", logs: logs, sub: sub}, nil
}

// WatchClaim is a free log subscription operation binding the contract event 0x34fcbac0073d7c3d388e51312faf357774904998eeb8fca628b9e6f65ee1cbf7.
//
// Solidity: event Claim(address indexed user, uint256 indexed poolId, uint256 rccReward)
func (_RCCStake *RCCStakeFilterer) WatchClaim(opts *bind.WatchOpts, sink chan<- *RCCStakeClaim, user []common.Address, poolId []*big.Int) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "Claim", userRule, poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeClaim)
				if err := _RCCStake.contract.UnpackLog(event, "Claim", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseClaim is a log parse operation binding the contract event 0x34fcbac0073d7c3d388e51312faf357774904998eeb8fca628b9e6f65ee1cbf7.
//
// Solidity: event Claim(address indexed user, uint256 indexed poolId, uint256 rccReward)
func (_RCCStake *RCCStakeFilterer) ParseClaim(log types.Log) (*RCCStakeClaim, error) {
	event := new(RCCStakeClaim)
	if err := _RCCStake.contract.UnpackLog(event, "Claim", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the RCCStake contract.
type RCCStakeDepositIterator struct {
	Event *RCCStakeDeposit // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeDeposit)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeDeposit)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeDeposit represents a Deposit event raised by the RCCStake contract.
type RCCStakeDeposit struct {
	User   common.Address
	PoolId *big.Int
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0x90890809c654f11d6e72a28fa60149770a0d11ec6c92319d6ceb2bb0a4ea1a15.
//
// Solidity: event Deposit(address indexed user, uint256 indexed poolId, uint256 amount)
func (_RCCStake *RCCStakeFilterer) FilterDeposit(opts *bind.FilterOpts, user []common.Address, poolId []*big.Int) (*RCCStakeDepositIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "Deposit", userRule, poolIdRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeDepositIterator{contract: _RCCStake.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0x90890809c654f11d6e72a28fa60149770a0d11ec6c92319d6ceb2bb0a4ea1a15.
//
// Solidity: event Deposit(address indexed user, uint256 indexed poolId, uint256 amount)
func (_RCCStake *RCCStakeFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *RCCStakeDeposit, user []common.Address, poolId []*big.Int) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "Deposit", userRule, poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeDeposit)
				if err := _RCCStake.contract.UnpackLog(event, "Deposit", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDeposit is a log parse operation binding the contract event 0x90890809c654f11d6e72a28fa60149770a0d11ec6c92319d6ceb2bb0a4ea1a15.
//
// Solidity: event Deposit(address indexed user, uint256 indexed poolId, uint256 amount)
func (_RCCStake *RCCStakeFilterer) ParseDeposit(log types.Log) (*RCCStakeDeposit, error) {
	event := new(RCCStakeDeposit)
	if err := _RCCStake.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the RCCStake contract.
type RCCStakeInitializedIterator struct {
	Event *RCCStakeInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeInitialized represents a Initialized event raised by the RCCStake contract.
type RCCStakeInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_RCCStake *RCCStakeFilterer) FilterInitialized(opts *bind.FilterOpts) (*RCCStakeInitializedIterator, error) {

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &RCCStakeInitializedIterator{contract: _RCCStake.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_RCCStake *RCCStakeFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *RCCStakeInitialized) (event.Subscription, error) {

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeInitialized)
				if err := _RCCStake.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_RCCStake *RCCStakeFilterer) ParseInitialized(log types.Log) (*RCCStakeInitialized, error) {
	event := new(RCCStakeInitialized)
	if err := _RCCStake.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakePauseClaimIterator is returned from FilterPauseClaim and is used to iterate over the raw logs and unpacked data for PauseClaim events raised by the RCCStake contract.
type RCCStakePauseClaimIterator struct {
	Event *RCCStakePauseClaim // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakePauseClaimIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakePauseClaim)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakePauseClaim)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakePauseClaimIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakePauseClaimIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakePauseClaim represents a PauseClaim event raised by the RCCStake contract.
type RCCStakePauseClaim struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPauseClaim is a free log retrieval operation binding the contract event 0x6d73d6b34c378ab3bf6630206d60b7882801b91d03ee20d016ff0d5054db81e1.
//
// Solidity: event PauseClaim()
func (_RCCStake *RCCStakeFilterer) FilterPauseClaim(opts *bind.FilterOpts) (*RCCStakePauseClaimIterator, error) {

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "PauseClaim")
	if err != nil {
		return nil, err
	}
	return &RCCStakePauseClaimIterator{contract: _RCCStake.contract, event: "PauseClaim", logs: logs, sub: sub}, nil
}

// WatchPauseClaim is a free log subscription operation binding the contract event 0x6d73d6b34c378ab3bf6630206d60b7882801b91d03ee20d016ff0d5054db81e1.
//
// Solidity: event PauseClaim()
func (_RCCStake *RCCStakeFilterer) WatchPauseClaim(opts *bind.WatchOpts, sink chan<- *RCCStakePauseClaim) (event.Subscription, error) {

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "PauseClaim")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakePauseClaim)
				if err := _RCCStake.contract.UnpackLog(event, "PauseClaim", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePauseClaim is a log parse operation binding the contract event 0x6d73d6b34c378ab3bf6630206d60b7882801b91d03ee20d016ff0d5054db81e1.
//
// Solidity: event PauseClaim()
func (_RCCStake *RCCStakeFilterer) ParsePauseClaim(log types.Log) (*RCCStakePauseClaim, error) {
	event := new(RCCStakePauseClaim)
	if err := _RCCStake.contract.UnpackLog(event, "PauseClaim", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakePauseWithdrawIterator is returned from FilterPauseWithdraw and is used to iterate over the raw logs and unpacked data for PauseWithdraw events raised by the RCCStake contract.
type RCCStakePauseWithdrawIterator struct {
	Event *RCCStakePauseWithdraw // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakePauseWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakePauseWithdraw)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakePauseWithdraw)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakePauseWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakePauseWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakePauseWithdraw represents a PauseWithdraw event raised by the RCCStake contract.
type RCCStakePauseWithdraw struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPauseWithdraw is a free log retrieval operation binding the contract event 0x8099f593a6aaecd68b6494933cd71f703376ac3975be83692e1b7d800abf6837.
//
// Solidity: event PauseWithdraw()
func (_RCCStake *RCCStakeFilterer) FilterPauseWithdraw(opts *bind.FilterOpts) (*RCCStakePauseWithdrawIterator, error) {

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "PauseWithdraw")
	if err != nil {
		return nil, err
	}
	return &RCCStakePauseWithdrawIterator{contract: _RCCStake.contract, event: "PauseWithdraw", logs: logs, sub: sub}, nil
}

// WatchPauseWithdraw is a free log subscription operation binding the contract event 0x8099f593a6aaecd68b6494933cd71f703376ac3975be83692e1b7d800abf6837.
//
// Solidity: event PauseWithdraw()
func (_RCCStake *RCCStakeFilterer) WatchPauseWithdraw(opts *bind.WatchOpts, sink chan<- *RCCStakePauseWithdraw) (event.Subscription, error) {

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "PauseWithdraw")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakePauseWithdraw)
				if err := _RCCStake.contract.UnpackLog(event, "PauseWithdraw", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePauseWithdraw is a log parse operation binding the contract event 0x8099f593a6aaecd68b6494933cd71f703376ac3975be83692e1b7d800abf6837.
//
// Solidity: event PauseWithdraw()
func (_RCCStake *RCCStakeFilterer) ParsePauseWithdraw(log types.Log) (*RCCStakePauseWithdraw, error) {
	event := new(RCCStakePauseWithdraw)
	if err := _RCCStake.contract.UnpackLog(event, "PauseWithdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakePausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the RCCStake contract.
type RCCStakePausedIterator struct {
	Event *RCCStakePaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakePausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakePaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakePaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakePausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakePausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakePaused represents a Paused event raised by the RCCStake contract.
type RCCStakePaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RCCStake *RCCStakeFilterer) FilterPaused(opts *bind.FilterOpts) (*RCCStakePausedIterator, error) {

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &RCCStakePausedIterator{contract: _RCCStake.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RCCStake *RCCStakeFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *RCCStakePaused) (event.Subscription, error) {

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakePaused)
				if err := _RCCStake.contract.UnpackLog(event, "Paused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RCCStake *RCCStakeFilterer) ParsePaused(log types.Log) (*RCCStakePaused, error) {
	event := new(RCCStakePaused)
	if err := _RCCStake.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeRequestUnstakeIterator is returned from FilterRequestUnstake and is used to iterate over the raw logs and unpacked data for RequestUnstake events raised by the RCCStake contract.
type RCCStakeRequestUnstakeIterator struct {
	Event *RCCStakeRequestUnstake // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeRequestUnstakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeRequestUnstake)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeRequestUnstake)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeRequestUnstakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeRequestUnstakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeRequestUnstake represents a RequestUnstake event raised by the RCCStake contract.
type RCCStakeRequestUnstake struct {
	User   common.Address
	PoolId *big.Int
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRequestUnstake is a free log retrieval operation binding the contract event 0xc80277265097707f6f12a4ac4c09d46c9926e2eea2536f63616cb04d9fcad7d6.
//
// Solidity: event RequestUnstake(address indexed user, uint256 indexed poolId, uint256 amount)
func (_RCCStake *RCCStakeFilterer) FilterRequestUnstake(opts *bind.FilterOpts, user []common.Address, poolId []*big.Int) (*RCCStakeRequestUnstakeIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "RequestUnstake", userRule, poolIdRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeRequestUnstakeIterator{contract: _RCCStake.contract, event: "RequestUnstake", logs: logs, sub: sub}, nil
}

// WatchRequestUnstake is a free log subscription operation binding the contract event 0xc80277265097707f6f12a4ac4c09d46c9926e2eea2536f63616cb04d9fcad7d6.
//
// Solidity: event RequestUnstake(address indexed user, uint256 indexed poolId, uint256 amount)
func (_RCCStake *RCCStakeFilterer) WatchRequestUnstake(opts *bind.WatchOpts, sink chan<- *RCCStakeRequestUnstake, user []common.Address, poolId []*big.Int) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "RequestUnstake", userRule, poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeRequestUnstake)
				if err := _RCCStake.contract.UnpackLog(event, "RequestUnstake", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRequestUnstake is a log parse operation binding the contract event 0xc80277265097707f6f12a4ac4c09d46c9926e2eea2536f63616cb04d9fcad7d6.
//
// Solidity: event RequestUnstake(address indexed user, uint256 indexed poolId, uint256 amount)
func (_RCCStake *RCCStakeFilterer) ParseRequestUnstake(log types.Log) (*RCCStakeRequestUnstake, error) {
	event := new(RCCStakeRequestUnstake)
	if err := _RCCStake.contract.UnpackLog(event, "RequestUnstake", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the RCCStake contract.
type RCCStakeRoleAdminChangedIterator struct {
	Event *RCCStakeRoleAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeRoleAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeRoleAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeRoleAdminChanged represents a RoleAdminChanged event raised by the RCCStake contract.
type RCCStakeRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_RCCStake *RCCStakeFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*RCCStakeRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeRoleAdminChangedIterator{contract: _RCCStake.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_RCCStake *RCCStakeFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *RCCStakeRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeRoleAdminChanged)
				if err := _RCCStake.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_RCCStake *RCCStakeFilterer) ParseRoleAdminChanged(log types.Log) (*RCCStakeRoleAdminChanged, error) {
	event := new(RCCStakeRoleAdminChanged)
	if err := _RCCStake.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the RCCStake contract.
type RCCStakeRoleGrantedIterator struct {
	Event *RCCStakeRoleGranted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeRoleGranted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeRoleGranted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeRoleGranted represents a RoleGranted event raised by the RCCStake contract.
type RCCStakeRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_RCCStake *RCCStakeFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*RCCStakeRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeRoleGrantedIterator{contract: _RCCStake.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_RCCStake *RCCStakeFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *RCCStakeRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeRoleGranted)
				if err := _RCCStake.contract.UnpackLog(event, "RoleGranted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_RCCStake *RCCStakeFilterer) ParseRoleGranted(log types.Log) (*RCCStakeRoleGranted, error) {
	event := new(RCCStakeRoleGranted)
	if err := _RCCStake.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the RCCStake contract.
type RCCStakeRoleRevokedIterator struct {
	Event *RCCStakeRoleRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeRoleRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeRoleRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeRoleRevoked represents a RoleRevoked event raised by the RCCStake contract.
type RCCStakeRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_RCCStake *RCCStakeFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*RCCStakeRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeRoleRevokedIterator{contract: _RCCStake.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_RCCStake *RCCStakeFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *RCCStakeRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeRoleRevoked)
				if err := _RCCStake.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_RCCStake *RCCStakeFilterer) ParseRoleRevoked(log types.Log) (*RCCStakeRoleRevoked, error) {
	event := new(RCCStakeRoleRevoked)
	if err := _RCCStake.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeSetEndBlockIterator is returned from FilterSetEndBlock and is used to iterate over the raw logs and unpacked data for SetEndBlock events raised by the RCCStake contract.
type RCCStakeSetEndBlockIterator struct {
	Event *RCCStakeSetEndBlock // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeSetEndBlockIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeSetEndBlock)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeSetEndBlock)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeSetEndBlockIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeSetEndBlockIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeSetEndBlock represents a SetEndBlock event raised by the RCCStake contract.
type RCCStakeSetEndBlock struct {
	EndBlock *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSetEndBlock is a free log retrieval operation binding the contract event 0x1132c5baccb51da3d049fabc819697dc845fa224ad59d9b555507d6446b40850.
//
// Solidity: event SetEndBlock(uint256 indexed endBlock)
func (_RCCStake *RCCStakeFilterer) FilterSetEndBlock(opts *bind.FilterOpts, endBlock []*big.Int) (*RCCStakeSetEndBlockIterator, error) {

	var endBlockRule []interface{}
	for _, endBlockItem := range endBlock {
		endBlockRule = append(endBlockRule, endBlockItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "SetEndBlock", endBlockRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeSetEndBlockIterator{contract: _RCCStake.contract, event: "SetEndBlock", logs: logs, sub: sub}, nil
}

// WatchSetEndBlock is a free log subscription operation binding the contract event 0x1132c5baccb51da3d049fabc819697dc845fa224ad59d9b555507d6446b40850.
//
// Solidity: event SetEndBlock(uint256 indexed endBlock)
func (_RCCStake *RCCStakeFilterer) WatchSetEndBlock(opts *bind.WatchOpts, sink chan<- *RCCStakeSetEndBlock, endBlock []*big.Int) (event.Subscription, error) {

	var endBlockRule []interface{}
	for _, endBlockItem := range endBlock {
		endBlockRule = append(endBlockRule, endBlockItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "SetEndBlock", endBlockRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeSetEndBlock)
				if err := _RCCStake.contract.UnpackLog(event, "SetEndBlock", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetEndBlock is a log parse operation binding the contract event 0x1132c5baccb51da3d049fabc819697dc845fa224ad59d9b555507d6446b40850.
//
// Solidity: event SetEndBlock(uint256 indexed endBlock)
func (_RCCStake *RCCStakeFilterer) ParseSetEndBlock(log types.Log) (*RCCStakeSetEndBlock, error) {
	event := new(RCCStakeSetEndBlock)
	if err := _RCCStake.contract.UnpackLog(event, "SetEndBlock", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeSetPoolWeightIterator is returned from FilterSetPoolWeight and is used to iterate over the raw logs and unpacked data for SetPoolWeight events raised by the RCCStake contract.
type RCCStakeSetPoolWeightIterator struct {
	Event *RCCStakeSetPoolWeight // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeSetPoolWeightIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeSetPoolWeight)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeSetPoolWeight)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeSetPoolWeightIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeSetPoolWeightIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeSetPoolWeight represents a SetPoolWeight event raised by the RCCStake contract.
type RCCStakeSetPoolWeight struct {
	PoolId          *big.Int
	PoolWeight      *big.Int
	TotalPoolWeight *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSetPoolWeight is a free log retrieval operation binding the contract event 0x4b8fa3d6a87cb21d1bf4978bf60628ae358a28ac7f39de1751a481c6dd957617.
//
// Solidity: event SetPoolWeight(uint256 indexed poolId, uint256 indexed poolWeight, uint256 totalPoolWeight)
func (_RCCStake *RCCStakeFilterer) FilterSetPoolWeight(opts *bind.FilterOpts, poolId []*big.Int, poolWeight []*big.Int) (*RCCStakeSetPoolWeightIterator, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var poolWeightRule []interface{}
	for _, poolWeightItem := range poolWeight {
		poolWeightRule = append(poolWeightRule, poolWeightItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "SetPoolWeight", poolIdRule, poolWeightRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeSetPoolWeightIterator{contract: _RCCStake.contract, event: "SetPoolWeight", logs: logs, sub: sub}, nil
}

// WatchSetPoolWeight is a free log subscription operation binding the contract event 0x4b8fa3d6a87cb21d1bf4978bf60628ae358a28ac7f39de1751a481c6dd957617.
//
// Solidity: event SetPoolWeight(uint256 indexed poolId, uint256 indexed poolWeight, uint256 totalPoolWeight)
func (_RCCStake *RCCStakeFilterer) WatchSetPoolWeight(opts *bind.WatchOpts, sink chan<- *RCCStakeSetPoolWeight, poolId []*big.Int, poolWeight []*big.Int) (event.Subscription, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var poolWeightRule []interface{}
	for _, poolWeightItem := range poolWeight {
		poolWeightRule = append(poolWeightRule, poolWeightItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "SetPoolWeight", poolIdRule, poolWeightRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeSetPoolWeight)
				if err := _RCCStake.contract.UnpackLog(event, "SetPoolWeight", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetPoolWeight is a log parse operation binding the contract event 0x4b8fa3d6a87cb21d1bf4978bf60628ae358a28ac7f39de1751a481c6dd957617.
//
// Solidity: event SetPoolWeight(uint256 indexed poolId, uint256 indexed poolWeight, uint256 totalPoolWeight)
func (_RCCStake *RCCStakeFilterer) ParseSetPoolWeight(log types.Log) (*RCCStakeSetPoolWeight, error) {
	event := new(RCCStakeSetPoolWeight)
	if err := _RCCStake.contract.UnpackLog(event, "SetPoolWeight", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeSetRCCIterator is returned from FilterSetRCC and is used to iterate over the raw logs and unpacked data for SetRCC events raised by the RCCStake contract.
type RCCStakeSetRCCIterator struct {
	Event *RCCStakeSetRCC // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeSetRCCIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeSetRCC)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeSetRCC)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeSetRCCIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeSetRCCIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeSetRCC represents a SetRCC event raised by the RCCStake contract.
type RCCStakeSetRCC struct {
	RCC common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterSetRCC is a free log retrieval operation binding the contract event 0x153aae53b92218044bd5f43922617c6b253e50ac98a41b44c3acb5625ded3488.
//
// Solidity: event SetRCC(address indexed RCC)
func (_RCCStake *RCCStakeFilterer) FilterSetRCC(opts *bind.FilterOpts, RCC []common.Address) (*RCCStakeSetRCCIterator, error) {

	var RCCRule []interface{}
	for _, RCCItem := range RCC {
		RCCRule = append(RCCRule, RCCItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "SetRCC", RCCRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeSetRCCIterator{contract: _RCCStake.contract, event: "SetRCC", logs: logs, sub: sub}, nil
}

// WatchSetRCC is a free log subscription operation binding the contract event 0x153aae53b92218044bd5f43922617c6b253e50ac98a41b44c3acb5625ded3488.
//
// Solidity: event SetRCC(address indexed RCC)
func (_RCCStake *RCCStakeFilterer) WatchSetRCC(opts *bind.WatchOpts, sink chan<- *RCCStakeSetRCC, RCC []common.Address) (event.Subscription, error) {

	var RCCRule []interface{}
	for _, RCCItem := range RCC {
		RCCRule = append(RCCRule, RCCItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "SetRCC", RCCRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeSetRCC)
				if err := _RCCStake.contract.UnpackLog(event, "SetRCC", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetRCC is a log parse operation binding the contract event 0x153aae53b92218044bd5f43922617c6b253e50ac98a41b44c3acb5625ded3488.
//
// Solidity: event SetRCC(address indexed RCC)
func (_RCCStake *RCCStakeFilterer) ParseSetRCC(log types.Log) (*RCCStakeSetRCC, error) {
	event := new(RCCStakeSetRCC)
	if err := _RCCStake.contract.UnpackLog(event, "SetRCC", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeSetRCCPerBlockIterator is returned from FilterSetRCCPerBlock and is used to iterate over the raw logs and unpacked data for SetRCCPerBlock events raised by the RCCStake contract.
type RCCStakeSetRCCPerBlockIterator struct {
	Event *RCCStakeSetRCCPerBlock // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeSetRCCPerBlockIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeSetRCCPerBlock)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeSetRCCPerBlock)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeSetRCCPerBlockIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeSetRCCPerBlockIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeSetRCCPerBlock represents a SetRCCPerBlock event raised by the RCCStake contract.
type RCCStakeSetRCCPerBlock struct {
	RccPerBlock *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSetRCCPerBlock is a free log retrieval operation binding the contract event 0x4c70925b625536dd633f6bd2d615c67fddc2e7c63c31164047a981a0df3fee54.
//
// Solidity: event SetRCCPerBlock(uint256 indexed rccPerBlock)
func (_RCCStake *RCCStakeFilterer) FilterSetRCCPerBlock(opts *bind.FilterOpts, rccPerBlock []*big.Int) (*RCCStakeSetRCCPerBlockIterator, error) {

	var rccPerBlockRule []interface{}
	for _, rccPerBlockItem := range rccPerBlock {
		rccPerBlockRule = append(rccPerBlockRule, rccPerBlockItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "SetRCCPerBlock", rccPerBlockRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeSetRCCPerBlockIterator{contract: _RCCStake.contract, event: "SetRCCPerBlock", logs: logs, sub: sub}, nil
}

// WatchSetRCCPerBlock is a free log subscription operation binding the contract event 0x4c70925b625536dd633f6bd2d615c67fddc2e7c63c31164047a981a0df3fee54.
//
// Solidity: event SetRCCPerBlock(uint256 indexed rccPerBlock)
func (_RCCStake *RCCStakeFilterer) WatchSetRCCPerBlock(opts *bind.WatchOpts, sink chan<- *RCCStakeSetRCCPerBlock, rccPerBlock []*big.Int) (event.Subscription, error) {

	var rccPerBlockRule []interface{}
	for _, rccPerBlockItem := range rccPerBlock {
		rccPerBlockRule = append(rccPerBlockRule, rccPerBlockItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "SetRCCPerBlock", rccPerBlockRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeSetRCCPerBlock)
				if err := _RCCStake.contract.UnpackLog(event, "SetRCCPerBlock", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetRCCPerBlock is a log parse operation binding the contract event 0x4c70925b625536dd633f6bd2d615c67fddc2e7c63c31164047a981a0df3fee54.
//
// Solidity: event SetRCCPerBlock(uint256 indexed rccPerBlock)
func (_RCCStake *RCCStakeFilterer) ParseSetRCCPerBlock(log types.Log) (*RCCStakeSetRCCPerBlock, error) {
	event := new(RCCStakeSetRCCPerBlock)
	if err := _RCCStake.contract.UnpackLog(event, "SetRCCPerBlock", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeSetStartBlockIterator is returned from FilterSetStartBlock and is used to iterate over the raw logs and unpacked data for SetStartBlock events raised by the RCCStake contract.
type RCCStakeSetStartBlockIterator struct {
	Event *RCCStakeSetStartBlock // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeSetStartBlockIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeSetStartBlock)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeSetStartBlock)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeSetStartBlockIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeSetStartBlockIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeSetStartBlock represents a SetStartBlock event raised by the RCCStake contract.
type RCCStakeSetStartBlock struct {
	StartBlock *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSetStartBlock is a free log retrieval operation binding the contract event 0x63b90b79f11a0f132bcb2c4a4ddd44abda45c1308a83b2919318df7f5f8b7be4.
//
// Solidity: event SetStartBlock(uint256 indexed startBlock)
func (_RCCStake *RCCStakeFilterer) FilterSetStartBlock(opts *bind.FilterOpts, startBlock []*big.Int) (*RCCStakeSetStartBlockIterator, error) {

	var startBlockRule []interface{}
	for _, startBlockItem := range startBlock {
		startBlockRule = append(startBlockRule, startBlockItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "SetStartBlock", startBlockRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeSetStartBlockIterator{contract: _RCCStake.contract, event: "SetStartBlock", logs: logs, sub: sub}, nil
}

// WatchSetStartBlock is a free log subscription operation binding the contract event 0x63b90b79f11a0f132bcb2c4a4ddd44abda45c1308a83b2919318df7f5f8b7be4.
//
// Solidity: event SetStartBlock(uint256 indexed startBlock)
func (_RCCStake *RCCStakeFilterer) WatchSetStartBlock(opts *bind.WatchOpts, sink chan<- *RCCStakeSetStartBlock, startBlock []*big.Int) (event.Subscription, error) {

	var startBlockRule []interface{}
	for _, startBlockItem := range startBlock {
		startBlockRule = append(startBlockRule, startBlockItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "SetStartBlock", startBlockRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeSetStartBlock)
				if err := _RCCStake.contract.UnpackLog(event, "SetStartBlock", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetStartBlock is a log parse operation binding the contract event 0x63b90b79f11a0f132bcb2c4a4ddd44abda45c1308a83b2919318df7f5f8b7be4.
//
// Solidity: event SetStartBlock(uint256 indexed startBlock)
func (_RCCStake *RCCStakeFilterer) ParseSetStartBlock(log types.Log) (*RCCStakeSetStartBlock, error) {
	event := new(RCCStakeSetStartBlock)
	if err := _RCCStake.contract.UnpackLog(event, "SetStartBlock", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeUnpauseClaimIterator is returned from FilterUnpauseClaim and is used to iterate over the raw logs and unpacked data for UnpauseClaim events raised by the RCCStake contract.
type RCCStakeUnpauseClaimIterator struct {
	Event *RCCStakeUnpauseClaim // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeUnpauseClaimIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeUnpauseClaim)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeUnpauseClaim)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeUnpauseClaimIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeUnpauseClaimIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeUnpauseClaim represents a UnpauseClaim event raised by the RCCStake contract.
type RCCStakeUnpauseClaim struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterUnpauseClaim is a free log retrieval operation binding the contract event 0xe72cb12952f056e3e7496019725f20a13108ca420f67f1ee9c9cdab73fb8ce85.
//
// Solidity: event UnpauseClaim()
func (_RCCStake *RCCStakeFilterer) FilterUnpauseClaim(opts *bind.FilterOpts) (*RCCStakeUnpauseClaimIterator, error) {

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "UnpauseClaim")
	if err != nil {
		return nil, err
	}
	return &RCCStakeUnpauseClaimIterator{contract: _RCCStake.contract, event: "UnpauseClaim", logs: logs, sub: sub}, nil
}

// WatchUnpauseClaim is a free log subscription operation binding the contract event 0xe72cb12952f056e3e7496019725f20a13108ca420f67f1ee9c9cdab73fb8ce85.
//
// Solidity: event UnpauseClaim()
func (_RCCStake *RCCStakeFilterer) WatchUnpauseClaim(opts *bind.WatchOpts, sink chan<- *RCCStakeUnpauseClaim) (event.Subscription, error) {

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "UnpauseClaim")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeUnpauseClaim)
				if err := _RCCStake.contract.UnpackLog(event, "UnpauseClaim", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpauseClaim is a log parse operation binding the contract event 0xe72cb12952f056e3e7496019725f20a13108ca420f67f1ee9c9cdab73fb8ce85.
//
// Solidity: event UnpauseClaim()
func (_RCCStake *RCCStakeFilterer) ParseUnpauseClaim(log types.Log) (*RCCStakeUnpauseClaim, error) {
	event := new(RCCStakeUnpauseClaim)
	if err := _RCCStake.contract.UnpackLog(event, "UnpauseClaim", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeUnpauseWithdrawIterator is returned from FilterUnpauseWithdraw and is used to iterate over the raw logs and unpacked data for UnpauseWithdraw events raised by the RCCStake contract.
type RCCStakeUnpauseWithdrawIterator struct {
	Event *RCCStakeUnpauseWithdraw // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeUnpauseWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeUnpauseWithdraw)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeUnpauseWithdraw)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeUnpauseWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeUnpauseWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeUnpauseWithdraw represents a UnpauseWithdraw event raised by the RCCStake contract.
type RCCStakeUnpauseWithdraw struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterUnpauseWithdraw is a free log retrieval operation binding the contract event 0x1c84bcaead48b692cc46b9b12e9a068951a59c99a2e2bf10b00b60b403cf12e2.
//
// Solidity: event UnpauseWithdraw()
func (_RCCStake *RCCStakeFilterer) FilterUnpauseWithdraw(opts *bind.FilterOpts) (*RCCStakeUnpauseWithdrawIterator, error) {

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "UnpauseWithdraw")
	if err != nil {
		return nil, err
	}
	return &RCCStakeUnpauseWithdrawIterator{contract: _RCCStake.contract, event: "UnpauseWithdraw", logs: logs, sub: sub}, nil
}

// WatchUnpauseWithdraw is a free log subscription operation binding the contract event 0x1c84bcaead48b692cc46b9b12e9a068951a59c99a2e2bf10b00b60b403cf12e2.
//
// Solidity: event UnpauseWithdraw()
func (_RCCStake *RCCStakeFilterer) WatchUnpauseWithdraw(opts *bind.WatchOpts, sink chan<- *RCCStakeUnpauseWithdraw) (event.Subscription, error) {

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "UnpauseWithdraw")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeUnpauseWithdraw)
				if err := _RCCStake.contract.UnpackLog(event, "UnpauseWithdraw", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpauseWithdraw is a log parse operation binding the contract event 0x1c84bcaead48b692cc46b9b12e9a068951a59c99a2e2bf10b00b60b403cf12e2.
//
// Solidity: event UnpauseWithdraw()
func (_RCCStake *RCCStakeFilterer) ParseUnpauseWithdraw(log types.Log) (*RCCStakeUnpauseWithdraw, error) {
	event := new(RCCStakeUnpauseWithdraw)
	if err := _RCCStake.contract.UnpackLog(event, "UnpauseWithdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the RCCStake contract.
type RCCStakeUnpausedIterator struct {
	Event *RCCStakeUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeUnpaused represents a Unpaused event raised by the RCCStake contract.
type RCCStakeUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RCCStake *RCCStakeFilterer) FilterUnpaused(opts *bind.FilterOpts) (*RCCStakeUnpausedIterator, error) {

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &RCCStakeUnpausedIterator{contract: _RCCStake.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RCCStake *RCCStakeFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *RCCStakeUnpaused) (event.Subscription, error) {

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeUnpaused)
				if err := _RCCStake.contract.UnpackLog(event, "Unpaused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RCCStake *RCCStakeFilterer) ParseUnpaused(log types.Log) (*RCCStakeUnpaused, error) {
	event := new(RCCStakeUnpaused)
	if err := _RCCStake.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeUpdatePoolIterator is returned from FilterUpdatePool and is used to iterate over the raw logs and unpacked data for UpdatePool events raised by the RCCStake contract.
type RCCStakeUpdatePoolIterator struct {
	Event *RCCStakeUpdatePool // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeUpdatePoolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeUpdatePool)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeUpdatePool)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeUpdatePoolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeUpdatePoolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeUpdatePool represents a UpdatePool event raised by the RCCStake contract.
type RCCStakeUpdatePool struct {
	PoolId          *big.Int
	LastRewardBlock *big.Int
	TotalRCC        *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterUpdatePool is a free log retrieval operation binding the contract event 0xf5d2d72d9b25d6853afd7d0554a113b705234b6a68bb36b7f143662994632411.
//
// Solidity: event UpdatePool(uint256 indexed poolId, uint256 indexed lastRewardBlock, uint256 totalRCC)
func (_RCCStake *RCCStakeFilterer) FilterUpdatePool(opts *bind.FilterOpts, poolId []*big.Int, lastRewardBlock []*big.Int) (*RCCStakeUpdatePoolIterator, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var lastRewardBlockRule []interface{}
	for _, lastRewardBlockItem := range lastRewardBlock {
		lastRewardBlockRule = append(lastRewardBlockRule, lastRewardBlockItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "UpdatePool", poolIdRule, lastRewardBlockRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeUpdatePoolIterator{contract: _RCCStake.contract, event: "UpdatePool", logs: logs, sub: sub}, nil
}

// WatchUpdatePool is a free log subscription operation binding the contract event 0xf5d2d72d9b25d6853afd7d0554a113b705234b6a68bb36b7f143662994632411.
//
// Solidity: event UpdatePool(uint256 indexed poolId, uint256 indexed lastRewardBlock, uint256 totalRCC)
func (_RCCStake *RCCStakeFilterer) WatchUpdatePool(opts *bind.WatchOpts, sink chan<- *RCCStakeUpdatePool, poolId []*big.Int, lastRewardBlock []*big.Int) (event.Subscription, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var lastRewardBlockRule []interface{}
	for _, lastRewardBlockItem := range lastRewardBlock {
		lastRewardBlockRule = append(lastRewardBlockRule, lastRewardBlockItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "UpdatePool", poolIdRule, lastRewardBlockRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeUpdatePool)
				if err := _RCCStake.contract.UnpackLog(event, "UpdatePool", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpdatePool is a log parse operation binding the contract event 0xf5d2d72d9b25d6853afd7d0554a113b705234b6a68bb36b7f143662994632411.
//
// Solidity: event UpdatePool(uint256 indexed poolId, uint256 indexed lastRewardBlock, uint256 totalRCC)
func (_RCCStake *RCCStakeFilterer) ParseUpdatePool(log types.Log) (*RCCStakeUpdatePool, error) {
	event := new(RCCStakeUpdatePool)
	if err := _RCCStake.contract.UnpackLog(event, "UpdatePool", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeUpdatePoolInfoIterator is returned from FilterUpdatePoolInfo and is used to iterate over the raw logs and unpacked data for UpdatePoolInfo events raised by the RCCStake contract.
type RCCStakeUpdatePoolInfoIterator struct {
	Event *RCCStakeUpdatePoolInfo // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeUpdatePoolInfoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeUpdatePoolInfo)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeUpdatePoolInfo)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeUpdatePoolInfoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeUpdatePoolInfoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeUpdatePoolInfo represents a UpdatePoolInfo event raised by the RCCStake contract.
type RCCStakeUpdatePoolInfo struct {
	PoolId              *big.Int
	MinDepositAmount    *big.Int
	UnstakeLockedBlocks *big.Int
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterUpdatePoolInfo is a free log retrieval operation binding the contract event 0x30dffdedaa3e3b4849298233f7cd71d229956e875ab09270498c96b7cf9181fd.
//
// Solidity: event UpdatePoolInfo(uint256 indexed poolId, uint256 indexed minDepositAmount, uint256 indexed unstakeLockedBlocks)
func (_RCCStake *RCCStakeFilterer) FilterUpdatePoolInfo(opts *bind.FilterOpts, poolId []*big.Int, minDepositAmount []*big.Int, unstakeLockedBlocks []*big.Int) (*RCCStakeUpdatePoolInfoIterator, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var minDepositAmountRule []interface{}
	for _, minDepositAmountItem := range minDepositAmount {
		minDepositAmountRule = append(minDepositAmountRule, minDepositAmountItem)
	}
	var unstakeLockedBlocksRule []interface{}
	for _, unstakeLockedBlocksItem := range unstakeLockedBlocks {
		unstakeLockedBlocksRule = append(unstakeLockedBlocksRule, unstakeLockedBlocksItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "UpdatePoolInfo", poolIdRule, minDepositAmountRule, unstakeLockedBlocksRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeUpdatePoolInfoIterator{contract: _RCCStake.contract, event: "UpdatePoolInfo", logs: logs, sub: sub}, nil
}

// WatchUpdatePoolInfo is a free log subscription operation binding the contract event 0x30dffdedaa3e3b4849298233f7cd71d229956e875ab09270498c96b7cf9181fd.
//
// Solidity: event UpdatePoolInfo(uint256 indexed poolId, uint256 indexed minDepositAmount, uint256 indexed unstakeLockedBlocks)
func (_RCCStake *RCCStakeFilterer) WatchUpdatePoolInfo(opts *bind.WatchOpts, sink chan<- *RCCStakeUpdatePoolInfo, poolId []*big.Int, minDepositAmount []*big.Int, unstakeLockedBlocks []*big.Int) (event.Subscription, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var minDepositAmountRule []interface{}
	for _, minDepositAmountItem := range minDepositAmount {
		minDepositAmountRule = append(minDepositAmountRule, minDepositAmountItem)
	}
	var unstakeLockedBlocksRule []interface{}
	for _, unstakeLockedBlocksItem := range unstakeLockedBlocks {
		unstakeLockedBlocksRule = append(unstakeLockedBlocksRule, unstakeLockedBlocksItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "UpdatePoolInfo", poolIdRule, minDepositAmountRule, unstakeLockedBlocksRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeUpdatePoolInfo)
				if err := _RCCStake.contract.UnpackLog(event, "UpdatePoolInfo", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpdatePoolInfo is a log parse operation binding the contract event 0x30dffdedaa3e3b4849298233f7cd71d229956e875ab09270498c96b7cf9181fd.
//
// Solidity: event UpdatePoolInfo(uint256 indexed poolId, uint256 indexed minDepositAmount, uint256 indexed unstakeLockedBlocks)
func (_RCCStake *RCCStakeFilterer) ParseUpdatePoolInfo(log types.Log) (*RCCStakeUpdatePoolInfo, error) {
	event := new(RCCStakeUpdatePoolInfo)
	if err := _RCCStake.contract.UnpackLog(event, "UpdatePoolInfo", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the RCCStake contract.
type RCCStakeUpgradedIterator struct {
	Event *RCCStakeUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeUpgraded represents a Upgraded event raised by the RCCStake contract.
type RCCStakeUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RCCStake *RCCStakeFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*RCCStakeUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeUpgradedIterator{contract: _RCCStake.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RCCStake *RCCStakeFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *RCCStakeUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeUpgraded)
				if err := _RCCStake.contract.UnpackLog(event, "Upgraded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RCCStake *RCCStakeFilterer) ParseUpgraded(log types.Log) (*RCCStakeUpgraded, error) {
	event := new(RCCStakeUpgraded)
	if err := _RCCStake.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RCCStakeWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the RCCStake contract.
type RCCStakeWithdrawIterator struct {
	Event *RCCStakeWithdraw // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RCCStakeWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RCCStakeWithdraw)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RCCStakeWithdraw)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RCCStakeWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RCCStakeWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RCCStakeWithdraw represents a Withdraw event raised by the RCCStake contract.
type RCCStakeWithdraw struct {
	User        common.Address
	PoolId      *big.Int
	Amount      *big.Int
	BlockNumber *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0x02f25270a4d87bea75db541cdfe559334a275b4a233520ed6c0a2429667cca94.
//
// Solidity: event Withdraw(address indexed user, uint256 indexed poolId, uint256 amount, uint256 indexed blockNumber)
func (_RCCStake *RCCStakeFilterer) FilterWithdraw(opts *bind.FilterOpts, user []common.Address, poolId []*big.Int, blockNumber []*big.Int) (*RCCStakeWithdrawIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	var blockNumberRule []interface{}
	for _, blockNumberItem := range blockNumber {
		blockNumberRule = append(blockNumberRule, blockNumberItem)
	}

	logs, sub, err := _RCCStake.contract.FilterLogs(opts, "Withdraw", userRule, poolIdRule, blockNumberRule)
	if err != nil {
		return nil, err
	}
	return &RCCStakeWithdrawIterator{contract: _RCCStake.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0x02f25270a4d87bea75db541cdfe559334a275b4a233520ed6c0a2429667cca94.
//
// Solidity: event Withdraw(address indexed user, uint256 indexed poolId, uint256 amount, uint256 indexed blockNumber)
func (_RCCStake *RCCStakeFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *RCCStakeWithdraw, user []common.Address, poolId []*big.Int, blockNumber []*big.Int) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	var blockNumberRule []interface{}
	for _, blockNumberItem := range blockNumber {
		blockNumberRule = append(blockNumberRule, blockNumberItem)
	}

	logs, sub, err := _RCCStake.contract.WatchLogs(opts, "Withdraw", userRule, poolIdRule, blockNumberRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RCCStakeWithdraw)
				if err := _RCCStake.contract.UnpackLog(event, "Withdraw", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdraw is a log parse operation binding the contract event 0x02f25270a4d87bea75db541cdfe559334a275b4a233520ed6c0a2429667cca94.
//
// Solidity: event Withdraw(address indexed user, uint256 indexed poolId, uint256 amount, uint256 indexed blockNumber)
func (_RCCStake *RCCStakeFilterer) ParseWithdraw(log types.Log) (*RCCStakeWithdraw, error) {
	event := new(RCCStakeWithdraw)
	if err := _RCCStake.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
