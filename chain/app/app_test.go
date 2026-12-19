package app

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmttypes "github.com/cometbft/cometbft/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/viper"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/client/flags"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/cosmos/cosmos-sdk/server"
	"github.com/cosmos/cosmos-sdk/testutil/mock"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	querytypes "github.com/cosmos/cosmos-sdk/types/query"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

func TestDefaultGenesisKeepsDevelopmentScopeNarrow(t *testing.T) {
	chainApp := NewApp(log.NewNopLogger(), dbm.NewMemDB(), false, viper.New())
	genesis := chainApp.DefaultGenesis()

	for _, required := range []string{"auth", "bank", "staking", "slashing", "evidence", "consensus", "genutil"} {
		if _, ok := genesis[required]; !ok {
			t.Errorf("default genesis is missing required module %q", required)
		}
	}
	for _, forbidden := range []string{"mint", "distribution", "gov", "feegrant", "authz"} {
		if _, ok := genesis[forbidden]; ok {
			t.Errorf("development scaffold unexpectedly enables %q", forbidden)
		}
	}
	if sdk.DefaultBondDenom != TestBondDenom {
		t.Fatalf("development bond denomination is %q, want %q", sdk.DefaultBondDenom, TestBondDenom)
	}

	var stakingGenesis stakingtypes.GenesisState
	if err := chainApp.AppCodec().UnmarshalJSON(genesis[stakingtypes.ModuleName], &stakingGenesis); err != nil {
		t.Fatalf("decode staking genesis: %v", err)
	}
	wantRotationFee := sdk.NewInt64Coin(TestBondDenom, 1_000_000)
	gotRotationFee := stakingGenesis.Params.KeyRotationFee
	if gotRotationFee.Denom != wantRotationFee.Denom || !gotRotationFee.Amount.Equal(wantRotationFee.Amount) {
		t.Fatalf("default validator key-rotation fee is %s, want %s", gotRotationFee, wantRotationFee)
	}
}

func TestConsensusKeyRotationFeeIsBurnedSeparatelyFromTransactionFees(t *testing.T) {
	const chainID = "orbit-key-rotation-fee-test"
	appOptions := viper.New()
	appOptions.Set(flags.FlagHome, t.TempDir())
	appOptions.Set(flags.FlagChainID, chainID)
	appOptions.Set(server.FlagInterBlockCache, false)
	appOptions.Set(server.FlagPruning, "default")
	appOptions.Set(server.FlagMinGasPrices, "0"+TestBondDenom)
	appOptions.Set(server.FlagIAVLCacheSize, 781250)
	baseAppOptions := server.DefaultBaseappOptions(appOptions)
	db, err := dbm.NewDB("application", dbm.PebbleDBBackend, t.TempDir())
	if err != nil {
		t.Fatalf("open application database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close application database: %v", err)
		}
	}()
	chainApp := NewApp(log.NewNopLogger(), db, true, appOptions, baseAppOptions...)

	privVal := mock.NewPV()
	consensusPubKey, err := privVal.GetPubKey()
	if err != nil {
		t.Fatalf("get test validator public key: %v", err)
	}
	validatorAddress := sdk.ValAddress(consensusPubKey.Address())
	validatorAccount := sdk.AccAddress(consensusPubKey.Address())
	validatorAccountGenesis := authtypes.NewBaseAccount(validatorAccount, nil, 0, 0)
	validatorBalance := banktypes.Balance{
		Address: validatorAccount.String(),
		Coins:   sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, 2_000_000)),
	}
	validatorSet := cmttypes.NewValidatorSet([]*cmttypes.Validator{
		cmttypes.NewValidator(consensusPubKey, 1),
	})
	genesis, err := simtestutil.GenesisStateWithValSet(
		chainApp.AppCodec(),
		chainApp.DefaultGenesis(),
		validatorSet,
		[]authtypes.GenesisAccount{validatorAccountGenesis},
		validatorBalance,
	)
	if err != nil {
		t.Fatalf("build validator genesis: %v", err)
	}
	appState, err := json.Marshal(genesis)
	if err != nil {
		t.Fatalf("marshal genesis: %v", err)
	}
	_, err = chainApp.InitChain(&abci.RequestInitChain{
		ChainId:         chainID,
		InitialHeight:   1,
		Time:            time.Unix(1, 0),
		ConsensusParams: simtestutil.DefaultConsensusParams,
		AppStateBytes:   appState,
	})
	if err != nil {
		t.Fatalf("initialize chain: %v", err)
	}

	ctx := chainApp.NewContextLegacy(false, cmtproto.Header{
		ChainID: chainID,
		Height:  1,
		Time:    time.Unix(2, 0),
	}).WithConsensusParams(*simtestutil.DefaultConsensusParams)
	params, err := chainApp.StakingKeeper.GetParams(ctx)
	if err != nil {
		t.Fatalf("get staking parameters: %v", err)
	}
	wantFee := sdk.NewInt64Coin(TestBondDenom, 1_000_000)
	if params.KeyRotationFee.Denom != wantFee.Denom || !params.KeyRotationFee.Amount.Equal(wantFee.Amount) {
		t.Fatalf("staking key-rotation fee is %s, want %s", params.KeyRotationFee, wantFee)
	}

	beforeBalance := chainApp.BankKeeper.GetBalance(ctx, validatorAccount, TestBondDenom)
	beforeSupply := chainApp.BankKeeper.GetSupply(ctx, TestBondDenom)
	newPubKeyAny, err := codectypes.NewAnyWithValue(ed25519.GenPrivKey().PubKey())
	if err != nil {
		t.Fatalf("encode new validator consensus public key: %v", err)
	}
	msgServer := stakingkeeper.NewMsgServerImpl(chainApp.StakingKeeper)
	if _, err := msgServer.RotateConsPubKey(ctx, &stakingtypes.MsgRotateConsPubKey{
		ValidatorAddress: validatorAddress.String(),
		NewPubkey:        newPubKeyAny,
	}); err != nil {
		t.Fatalf("submit validator consensus key rotation: %v", err)
	}

	afterBalance := chainApp.BankKeeper.GetBalance(ctx, validatorAccount, TestBondDenom)
	afterSupply := chainApp.BankKeeper.GetSupply(ctx, TestBondDenom)
	wantBalance := beforeBalance.Amount.Sub(wantFee.Amount)
	if !afterBalance.Amount.Equal(wantBalance) {
		t.Fatalf("validator balance after rotation is %s, want %s", afterBalance, sdk.NewCoin(TestBondDenom, wantBalance))
	}
	wantSupply := beforeSupply.Amount.Sub(wantFee.Amount)
	if !afterSupply.Amount.Equal(wantSupply) {
		t.Fatalf("supply after rotation is %s, want %s", afterSupply, sdk.NewCoin(TestBondDenom, wantSupply))
	}

	rotationFeePool := authtypes.NewModuleAddress(stakingtypes.KeyRotationFeePoolName)
	if balance := chainApp.BankKeeper.GetBalance(ctx, rotationFeePool, TestBondDenom); !balance.Amount.IsZero() {
		t.Fatalf("key-rotation fee pool retained %s after the fee was charged", balance)
	}
	feeCollector := authtypes.NewModuleAddress(authtypes.FeeCollectorName)
	if balance := chainApp.BankKeeper.GetBalance(ctx, feeCollector, TestBondDenom); !balance.Amount.IsZero() {
		t.Fatalf("key-rotation fee was routed to ordinary transaction fee collector: %s", balance)
	}
}

func TestCommittedStoreVersionsRemainQueryable(t *testing.T) {
	const (
		chainID           = "orbit-store-version-test"
		queryAccountCount = 512
	)
	appOptions := viper.New()
	appOptions.Set(flags.FlagHome, t.TempDir())
	appOptions.Set(flags.FlagChainID, chainID)
	appOptions.Set(server.FlagInterBlockCache, false)
	appOptions.Set(server.FlagPruning, "default")
	appOptions.Set(server.FlagMinGasPrices, "0"+TestBondDenom)
	appOptions.Set(server.FlagQueryGasLimit, DefaultRPCQueryGasLimit)
	appOptions.Set(server.FlagIAVLCacheSize, 781250)
	baseAppOptions := server.DefaultBaseappOptions(appOptions)
	// Match the devnet backend, which preserves empty IAVL roots for untouched module stores.
	db, err := dbm.NewDB("application", dbm.PebbleDBBackend, t.TempDir())
	if err != nil {
		t.Fatalf("open persistent application database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close persistent application database: %v", err)
		}
	}()
	chainApp := NewApp(log.NewNopLogger(), db, true, appOptions, baseAppOptions...)

	privVal := mock.NewPV()
	consensusPubKey, err := privVal.GetPubKey()
	if err != nil {
		t.Fatalf("get test validator public key: %v", err)
	}
	validatorSet := cmttypes.NewValidatorSet([]*cmttypes.Validator{
		cmttypes.NewValidator(consensusPubKey, 1),
	})
	accountKey := secp256k1.GenPrivKey()
	account := authtypes.NewBaseAccount(
		accountKey.PubKey().Address().Bytes(),
		accountKey.PubKey(),
		0,
		0,
	)
	balance := banktypes.Balance{
		Address: account.GetAddress().String(),
		Coins:   sdk.NewCoins(sdk.NewCoin(TestBondDenom, sdkmath.NewInt(100000000000000))),
	}
	queryAccounts := make([]authtypes.GenesisAccount, 0, queryAccountCount+1)
	queryAccounts = append(queryAccounts, account)
	expectedGeneratedAddresses := make(map[string]struct{}, queryAccountCount)
	for index := 0; index < queryAccountCount; index++ {
		addressBytes := make([]byte, 20)
		binary.BigEndian.PutUint64(addressBytes[len(addressBytes)-8:], uint64(index+1))
		generatedAddress := sdk.AccAddress(addressBytes)
		expectedGeneratedAddresses[generatedAddress.String()] = struct{}{}
		queryAccounts = append(queryAccounts, authtypes.NewBaseAccount(generatedAddress, nil, 0, 0))
	}
	genesis, err := simtestutil.GenesisStateWithValSet(
		chainApp.AppCodec(),
		chainApp.DefaultGenesis(),
		validatorSet,
		queryAccounts,
		balance,
	)
	if err != nil {
		t.Fatalf("build validator genesis: %v", err)
	}
	appState, err := json.Marshal(genesis)
	if err != nil {
		t.Fatalf("marshal genesis: %v", err)
	}

	_, err = chainApp.InitChain(&abci.RequestInitChain{
		ChainId:         chainID,
		InitialHeight:   1,
		Time:            time.Unix(1, 0),
		ConsensusParams: simtestutil.DefaultConsensusParams,
		AppStateBytes:   appState,
	})
	if err != nil {
		t.Fatalf("initialize chain: %v", err)
	}

	for height := int64(1); height <= 30; height++ {
		_, err = chainApp.FinalizeBlock(&abci.RequestFinalizeBlock{
			Height:             height,
			Time:               time.Unix(height+1, 0),
			NextValidatorsHash: validatorSet.Hash(),
		})
		if err != nil {
			t.Fatalf("finalize block at height %d: %v", height, err)
		}
		if _, err = chainApp.Commit(); err != nil {
			t.Fatalf("commit block at height %d: %v", height, err)
		}
		if _, err = chainApp.CommitMultiStore().CacheMultiStoreWithVersion(height); err != nil {
			t.Fatalf("load committed store version %d: %v", height, err)
		}

		queryBytes, err := chainApp.AppCodec().Marshal(&banktypes.QueryBalanceRequest{
			Address: account.GetAddress().String(),
			Denom:   TestBondDenom,
		})
		if err != nil {
			t.Fatalf("marshal balance query at height %d: %v", height, err)
		}
		response, err := chainApp.Query(context.Background(), &abci.RequestQuery{
			Path:   "/cosmos.bank.v1beta1.Query/Balance",
			Data:   queryBytes,
			Height: height,
		})
		if err != nil {
			t.Fatalf("query bank balance at height %d: %v", height, err)
		}
		if response.Code != 0 {
			t.Fatalf("bank balance query at height %d returned code %d: %s", height, response.Code, response.Log)
		}
		var balanceResponse banktypes.QueryBalanceResponse
		if err := chainApp.AppCodec().Unmarshal(response.Value, &balanceResponse); err != nil {
			t.Fatalf("unmarshal balance query at height %d: %v", height, err)
		}
		if balanceResponse.Balance == nil || balanceResponse.Balance.Amount.String() != "100000000000000" {
			t.Fatalf("balance query at height %d returned %+v", height, balanceResponse.Balance)
		}
	}

	queryHeight := int64(30)
	queryContext, err := chainApp.CreateQueryContext(queryHeight, false)
	if err != nil {
		t.Fatalf("create query context at height %d: %v", queryHeight, err)
	}
	if got, want := queryContext.GasMeter().Limit(), DefaultRPCQueryGasLimit; got != want {
		t.Fatalf("query context gas limit is %d, want configured limit %d", got, want)
	}
	accountsQueryBytes, err := chainApp.AppCodec().Marshal(&authtypes.QueryAccountsRequest{
		Pagination: &querytypes.PageRequest{Limit: queryAccountCount + 16},
	})
	if err != nil {
		t.Fatalf("marshal paginated accounts query: %v", err)
	}
	accountsQuery := chainApp.GRPCQueryRouter().Route("/cosmos.auth.v1beta1.Query/Accounts")
	if accountsQuery == nil {
		t.Fatal("auth accounts gRPC query route is not registered")
	}
	accountsResponse, err := accountsQuery(queryContext, &abci.RequestQuery{
		Height: queryHeight,
		Data:   accountsQueryBytes,
	})
	if err != nil {
		t.Fatalf("query accounts at height %d: %v", queryHeight, err)
	}
	if accountsResponse.Code != 0 || len(accountsResponse.Value) == 0 {
		t.Fatalf("accounts query at height %d failed: code=%d log=%q", queryHeight, accountsResponse.Code, accountsResponse.Log)
	}
	var decodedAccounts authtypes.QueryAccountsResponse
	if err := chainApp.AppCodec().Unmarshal(accountsResponse.Value, &decodedAccounts); err != nil {
		t.Fatalf("decode accounts query response: %v", err)
	}
	if len(decodedAccounts.Accounts) < queryAccountCount {
		t.Fatalf("accounts query returned %d accounts, want at least %d", len(decodedAccounts.Accounts), queryAccountCount)
	}
	returnedAddresses := make(map[string]struct{}, len(decodedAccounts.Accounts))
	for index, packedAccount := range decodedAccounts.Accounts {
		var returnedAccount sdk.AccountI
		if err := chainApp.InterfaceRegistry().UnpackAny(packedAccount, &returnedAccount); err != nil {
			t.Fatalf("unpack account %d from query response: %v", index, err)
		}
		returnedAddresses[returnedAccount.GetAddress().String()] = struct{}{}
	}
	for expectedAddress := range expectedGeneratedAddresses {
		if _, ok := returnedAddresses[expectedAddress]; !ok {
			t.Fatalf("accounts query omitted generated fixture account %s", expectedAddress)
		}
	}
	accountsQueryGas := queryContext.GasMeter().GasConsumed()
	if accountsQueryGas == 0 {
		t.Fatal("paginated accounts query consumed no gas")
	}
	const queryGasHeadroomFactor = uint64(20)
	if accountsQueryGas > DefaultRPCQueryGasLimit/queryGasHeadroomFactor {
		t.Fatalf(
			"paginated accounts query consumed %d gas; the configured limit %d must provide at least %dx headroom",
			accountsQueryGas, DefaultRPCQueryGasLimit, queryGasHeadroomFactor,
		)
	}
	t.Logf(
		"paginated auth Accounts query over %d generated accounts used %d gas; configured finite limit %d provides at least %dx headroom",
		queryAccountCount, accountsQueryGas, DefaultRPCQueryGasLimit, queryGasHeadroomFactor,
	)
}
