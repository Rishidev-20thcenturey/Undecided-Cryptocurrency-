package app

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"slices"
	"strings"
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
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	"github.com/cosmos/cosmos-sdk/server"
	"github.com/cosmos/cosmos-sdk/testutil/mock"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	querytypes "github.com/cosmos/cosmos-sdk/types/query"
	txsigning "github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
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

func TestConsensusKeyRotationFeeIsBurnedThroughSignedDelivery(t *testing.T) {
	fixture := newTransactionLifecycleFixture(t)
	const (
		initialSenderBalance    int64 = 10_000_000
		initialRecipientBalance int64 = 100
		keyRotationFee          int64 = 1_000_000
	)
	initialCtx := fixture.app.NewContextLegacy(false, cmtproto.Header{
		ChainID: fixture.chainID,
		Height:  1,
		Time:    time.Unix(2, 0),
	})
	beforeSupply := fixture.app.BankKeeper.GetSupply(initialCtx, TestBondDenom)
	initialValidator, err := fixture.app.StakingKeeper.GetValidator(initialCtx, fixture.validatorAddress)
	if err != nil {
		t.Fatalf("load validator before signed key rotation: %v", err)
	}
	oldConsensusPubKey, err := initialValidator.ConsPubKey()
	if err != nil {
		t.Fatalf("decode original validator consensus key: %v", err)
	}

	newConsensusPubKey := ed25519.GenPrivKeyFromSecret([]byte("orbit-key-rotation-signed-delivery-new-consensus-key")).PubKey()
	newPubKeyAny, err := codectypes.NewAnyWithValue(newConsensusPubKey)
	if err != nil {
		t.Fatalf("encode replacement validator consensus key: %v", err)
	}
	msg := &stakingtypes.MsgRotateConsPubKey{
		ValidatorAddress: fixture.validatorAddress.String(),
		NewPubkey:        newPubKeyAny,
	}
	txBytes := fixture.signedMessages(t, []sdk.Msg{msg}, 0, fixture.chainID, fixture.accountNumber, 0, false)
	assertTransactionResult(t, fixture.deliver(t, txBytes), true)

	fixture.assertBalancesAndSequence(
		t,
		1,
		initialSenderBalance-keyRotationFee,
		initialRecipientBalance,
		0,
	)
	ctx, err := fixture.app.CreateQueryContext(1, false)
	if err != nil {
		t.Fatalf("create committed key-rotation query context: %v", err)
	}
	pendingRotations, err := fixture.app.StakingKeeper.PendingConsKeyRotations(ctx)
	if err != nil {
		t.Fatalf("load pending consensus key rotations: %v", err)
	}
	pendingRotation, ok := pendingRotations[string(fixture.validatorAddress)]
	if !ok {
		t.Fatal("signed key rotation was not recorded in the pending rotation queue")
	}
	if pendingRotation.NewPubKey == nil || !pendingRotation.NewPubKey.Equals(newConsensusPubKey) {
		t.Fatalf("pending consensus key is %v, want %v", pendingRotation.NewPubKey, newConsensusPubKey)
	}
	if want := int64(1) + stakingtypes.ConsensusUpdateDelay; pendingRotation.ApplyHeight != want {
		t.Fatalf("pending key rotation applies at height %d, want %d", pendingRotation.ApplyHeight, want)
	}
	validatorBeforeApply, err := fixture.app.StakingKeeper.GetValidator(ctx, fixture.validatorAddress)
	if err != nil {
		t.Fatalf("load validator before key rotation apply height: %v", err)
	}
	keyBeforeApply, err := validatorBeforeApply.ConsPubKey()
	if err != nil {
		t.Fatalf("decode validator key before apply height: %v", err)
	}
	if !keyBeforeApply.Equals(oldConsensusPubKey) {
		t.Fatalf("validator key changed before apply height: got %v, want original %v", keyBeforeApply, oldConsensusPubKey)
	}
	afterSupply := fixture.app.BankKeeper.GetSupply(ctx, TestBondDenom)
	if want := beforeSupply.Amount.Sub(sdkmath.NewInt(keyRotationFee)); !afterSupply.Amount.Equal(want) {
		t.Fatalf("supply after signed key rotation is %s, want %s%s", afterSupply, want, TestBondDenom)
	}
	rotationFeePool := fixture.app.AccountKeeper.GetModuleAddress(stakingtypes.KeyRotationFeePoolName)
	if balance := fixture.app.BankKeeper.GetBalance(ctx, rotationFeePool, TestBondDenom); !balance.Amount.IsZero() {
		t.Fatalf("signed key-rotation fee pool retained %s after the fee was charged", balance)
	}

	for fixture.nextHeight < pendingRotation.ApplyHeight {
		height := fixture.nextHeight
		if _, err := fixture.app.FinalizeBlock(&abci.RequestFinalizeBlock{
			Height:             height,
			Time:               time.Unix(height+1, 0),
			NextValidatorsHash: fixture.validatorSet.Hash(),
		}); err != nil {
			t.Fatalf("finalize pre-rotation block at height %d: %v", height, err)
		}
		if _, err := fixture.app.Commit(); err != nil {
			t.Fatalf("commit pre-rotation block at height %d: %v", height, err)
		}
		fixture.nextHeight++
	}

	preApplyHeight := pendingRotation.ApplyHeight - 1
	preApplyCtx, err := fixture.app.CreateQueryContext(preApplyHeight, false)
	if err != nil {
		t.Fatalf("query state immediately before rotation apply height %d: %v", pendingRotation.ApplyHeight, err)
	}
	validatorBeforeApply, err = fixture.app.StakingKeeper.GetValidator(preApplyCtx, fixture.validatorAddress)
	if err != nil {
		t.Fatalf("load validator immediately before rotation apply height: %v", err)
	}
	keyBeforeApply, err = validatorBeforeApply.ConsPubKey()
	if err != nil {
		t.Fatalf("decode validator key immediately before apply height: %v", err)
	}
	if !keyBeforeApply.Equals(oldConsensusPubKey) {
		t.Fatalf("validator key changed before scheduled apply height %d: got %v, want %v", pendingRotation.ApplyHeight, keyBeforeApply, oldConsensusPubKey)
	}

	height := fixture.nextHeight
	if height != pendingRotation.ApplyHeight {
		t.Fatalf("next block height is %d, want key-rotation apply height %d", height, pendingRotation.ApplyHeight)
	}
	if _, err := fixture.app.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height:             height,
		Time:               time.Unix(height+1, 0),
		NextValidatorsHash: fixture.validatorSet.Hash(),
	}); err != nil {
		t.Fatalf("finalize key-rotation apply block at height %d: %v", height, err)
	}
	if _, err := fixture.app.Commit(); err != nil {
		t.Fatalf("commit key-rotation apply block at height %d: %v", height, err)
	}
	fixture.nextHeight++

	appliedCtx, err := fixture.app.CreateQueryContext(pendingRotation.ApplyHeight, false)
	if err != nil {
		t.Fatalf("query state at key-rotation apply height %d: %v", pendingRotation.ApplyHeight, err)
	}
	validatorAfterApply, err := fixture.app.StakingKeeper.GetValidator(appliedCtx, fixture.validatorAddress)
	if err != nil {
		t.Fatalf("load validator at key-rotation apply height: %v", err)
	}
	keyAfterApply, err := validatorAfterApply.ConsPubKey()
	if err != nil {
		t.Fatalf("decode validator key at apply height: %v", err)
	}
	if !keyAfterApply.Equals(newConsensusPubKey) {
		t.Fatalf("validator key at apply height %d is %v, want %v", pendingRotation.ApplyHeight, keyAfterApply, newConsensusPubKey)
	}
	pendingRotations, err = fixture.app.StakingKeeper.PendingConsKeyRotations(appliedCtx)
	if err != nil {
		t.Fatalf("check pending rotations after apply height: %v", err)
	}
	if _, ok := pendingRotations[string(fixture.validatorAddress)]; ok {
		t.Fatalf("key rotation is still pending after its scheduled apply height %d", pendingRotation.ApplyHeight)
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
	dbDir := t.TempDir()
	db, err := dbm.NewDB("application", dbm.PebbleDBBackend, dbDir)
	if err != nil {
		t.Fatalf("open persistent application database: %v", err)
	}
	defer func() {
		if db != nil {
			if err := db.Close(); err != nil {
				t.Errorf("close persistent application database: %v", err)
			}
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
	expectedFixtureAddresses := make(map[string]struct{}, queryAccountCount+1)
	addExpectedAddress := func(address sdk.AccAddress) {
		t.Helper()
		addressString := address.String()
		if _, exists := expectedFixtureAddresses[addressString]; exists {
			t.Fatalf("duplicate expected fixture address %s", addressString)
		}
		expectedFixtureAddresses[addressString] = struct{}{}
	}
	addExpectedAddress(account.GetAddress())
	for index := 0; index < queryAccountCount; index++ {
		addressBytes := make([]byte, 20)
		binary.BigEndian.PutUint64(addressBytes[len(addressBytes)-8:], uint64(index+1))
		generatedAddress := sdk.AccAddress(addressBytes)
		addExpectedAddress(generatedAddress)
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
	accountsQuery := chainApp.GRPCQueryRouter().Route("/cosmos.auth.v1beta1.Query/Accounts")
	if accountsQuery == nil {
		t.Fatal("auth accounts gRPC query route is not registered")
	}

	const queryPageLimit uint64 = 64
	returnedAddresses := make(map[string]struct{}, len(expectedFixtureAddresses))
	seenNextKeys := make(map[string]struct{})
	var (
		nextKey      []byte
		pageCount    int
		pageContexts []sdk.Context
	)
	for page := 1; ; page++ {
		queryBytes, err := chainApp.AppCodec().Marshal(&authtypes.QueryAccountsRequest{
			Pagination: &querytypes.PageRequest{Key: nextKey, Limit: queryPageLimit},
		})
		if err != nil {
			t.Fatalf("marshal accounts query page %d: %v", page, err)
		}
		queryContext, err := chainApp.CreateQueryContext(queryHeight, false)
		if err != nil {
			t.Fatalf("create query context for page %d at height %d: %v", page, queryHeight, err)
		}
		if got, want := queryContext.GasMeter().Limit(), DefaultRPCQueryGasLimit; got != want {
			t.Fatalf("accounts query page %d has gas limit %d, want configured limit %d", page, got, want)
		}

		accountsResponse, err := accountsQuery(queryContext, &abci.RequestQuery{
			Height: queryHeight,
			Data:   queryBytes,
		})
		if err != nil {
			t.Fatalf("query accounts page %d at height %d: %v", page, queryHeight, err)
		}
		if accountsResponse == nil || accountsResponse.Code != 0 || len(accountsResponse.Value) == 0 {
			if accountsResponse == nil {
				t.Fatalf("accounts query page %d returned a nil response", page)
			}
			t.Fatalf("accounts query page %d at height %d failed: code=%d log=%q", page, queryHeight, accountsResponse.Code, accountsResponse.Log)
		}
		var decodedAccounts authtypes.QueryAccountsResponse
		if err := chainApp.AppCodec().Unmarshal(accountsResponse.Value, &decodedAccounts); err != nil {
			t.Fatalf("decode accounts query page %d: %v", page, err)
		}
		if decodedAccounts.Pagination == nil {
			t.Fatalf("accounts query page %d omitted its pagination response", page)
		}
		if len(decodedAccounts.Accounts) == 0 {
			t.Fatalf("accounts query page %d returned no accounts", page)
		}

		for index, packedAccount := range decodedAccounts.Accounts {
			if packedAccount == nil {
				t.Fatalf("accounts query page %d returned a nil account at index %d", page, index)
			}
			var returnedAccount sdk.AccountI
			if err := chainApp.InterfaceRegistry().UnpackAny(packedAccount, &returnedAccount); err != nil {
				t.Fatalf("unpack account %d from query page %d: %v", index, page, err)
			}
			if returnedAccount == nil || len(returnedAccount.GetAddress()) == 0 {
				t.Fatalf("accounts query page %d returned account %d with no address", page, index)
			}
			address := returnedAccount.GetAddress().String()
			if _, exists := returnedAddresses[address]; exists {
				t.Fatalf("accounts query returned duplicate address %s on page %d", address, page)
			}
			returnedAddresses[address] = struct{}{}
		}

		pageContexts = append(pageContexts, queryContext)
		pageCount++

		nextKey = decodedAccounts.Pagination.NextKey
		if page == 1 && len(nextKey) == 0 {
			t.Fatal("accounts query did not return NextKey for the first page; pagination was not exercised")
		}
		if len(nextKey) == 0 {
			break
		}
		cursor := string(nextKey)
		if _, exists := seenNextKeys[cursor]; exists {
			t.Fatalf("accounts query repeated pagination NextKey %q on page %d", cursor, page)
		}
		seenNextKeys[cursor] = struct{}{}
		nextKey = append([]byte(nil), nextKey...)
	}
	if pageCount < 2 {
		t.Fatalf("accounts query completed in %d page(s), want NextKey pagination across multiple pages", pageCount)
	}
	for expectedAddress := range expectedFixtureAddresses {
		if _, ok := returnedAddresses[expectedAddress]; !ok {
			t.Fatalf("complete accounts query omitted fixture account %s", expectedAddress)
		}
	}
	queryGasLimit := DefaultRPCQueryGasLimit
	var totalQueryGas uint64
	for pageIndex, pageContext := range pageContexts {
		pageGasLimit := pageContext.GasMeter().Limit()
		pageGas := pageContext.GasMeter().GasConsumed()
		page := pageIndex + 1
		if pageGasLimit == 0 || pageGasLimit != queryGasLimit {
			t.Fatalf("complete accounts query page %d has invalid gas limit %d, want %d", page, pageGasLimit, queryGasLimit)
		}
		if pageGas == 0 {
			t.Fatalf("successful complete accounts query page %d consumed no gas", page)
		}
		if pageGas > pageGasLimit {
			t.Fatalf("accounts query page %d consumed %d gas, above its configured limit %d", page, pageGas, pageGasLimit)
		}
		if pageGas > ^uint64(0)-totalQueryGas {
			t.Fatalf("accounts query gas total overflowed while adding page %d (%d gas)", page, pageGas)
		}
		totalQueryGas += pageGas
	}
	if queryGasLimit == 0 || totalQueryGas == 0 {
		t.Fatalf("complete accounts query has an invalid gas measurement: gas=%d limit=%d", totalQueryGas, queryGasLimit)
	}
	const queryGasHeadroomFactor = uint64(20)
	maxGasForHeadroom := queryGasLimit / queryGasHeadroomFactor
	if totalQueryGas > maxGasForHeadroom {
		t.Fatalf(
			"complete accounts query consumed %d gas across %d pages; configured per-query limit %d allows at most %d aggregate gas for %dx headroom",
			totalQueryGas, pageCount, queryGasLimit, maxGasForHeadroom, queryGasHeadroomFactor,
		)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close application database before restart: %v", err)
	}
	db = nil
	db, err = dbm.NewDB("application", dbm.PebbleDBBackend, dbDir)
	if err != nil {
		t.Fatalf("reopen application database after simulated restart: %v", err)
	}
	restartedApp := NewApp(log.NewNopLogger(), db, true, appOptions, baseAppOptions...)
	if got := restartedApp.LastBlockHeight(); got != queryHeight {
		t.Fatalf("restarted app last block height is %d, want %d", got, queryHeight)
	}
	for _, height := range []int64{1, queryHeight} {
		restartedCtx, err := restartedApp.CreateQueryContext(height, false)
		if err != nil {
			t.Fatalf("query restarted app at height %d: %v", height, err)
		}
		if balance := restartedApp.BankKeeper.GetBalance(restartedCtx, account.GetAddress(), TestBondDenom); !balance.Amount.Equal(sdkmath.NewInt(100000000000000)) {
			t.Fatalf("restarted app balance at height %d is %s, want 100000000000000utest", height, balance)
		}
	}

	t.Logf(
		"paginated auth Accounts query over %d expected fixture addresses completed %d pages and returned %d unique accounts; aggregate gas %d, finite per-query limit %d (at least %dx headroom)",
		len(expectedFixtureAddresses), pageCount, len(returnedAddresses), totalQueryGas, queryGasLimit, queryGasHeadroomFactor,
	)
}

func TestGenesisInitializesValidatorStakingAndModuleAccounts(t *testing.T) {
	fixture := newTransactionLifecycleFixture(t)
	if fixture.initResponse == nil {
		t.Fatal("InitChain returned a nil response")
	}
	if got := len(fixture.initResponse.Validators); got != 1 {
		t.Fatalf("InitChain returned %d validator updates, want 1", got)
	}
	if power := fixture.initResponse.Validators[0].Power; power <= 0 {
		t.Fatalf("InitChain returned validator power %d, want a positive power", power)
	}

	ctx := fixture.app.NewContextLegacy(false, cmtproto.Header{
		ChainID: fixture.chainID,
		Height:  1,
		Time:    time.Unix(2, 0),
	})
	validator, err := fixture.app.StakingKeeper.GetValidator(ctx, fixture.validatorAddress)
	if err != nil {
		t.Fatalf("load validator initialized from genesis: %v", err)
	}
	if !validator.IsBonded() {
		t.Fatalf("genesis validator status is %s, want bonded", validator.GetStatus())
	}
	if !validator.GetTokens().Equal(sdk.DefaultPowerReduction) {
		t.Fatalf("genesis validator has %s tokens, want power reduction %s", validator.GetTokens(), sdk.DefaultPowerReduction)
	}
	delegation, err := fixture.app.StakingKeeper.GetDelegation(ctx, fixture.sender, fixture.validatorAddress)
	if err != nil {
		t.Fatalf("load genesis validator self-delegation: %v", err)
	}
	if !delegation.Shares.Equal(sdkmath.LegacyOneDec()) {
		t.Fatalf("genesis validator delegation has %s shares, want 1", delegation.Shares)
	}
	bondedPool := fixture.app.AccountKeeper.GetModuleAddress(stakingtypes.BondedPoolName)
	if balance := fixture.app.BankKeeper.GetBalance(ctx, bondedPool, TestBondDenom); !balance.Amount.Equal(sdk.DefaultPowerReduction) {
		t.Fatalf("bonded pool has %s at genesis, want %s%s", balance, sdk.DefaultPowerReduction, TestBondDenom)
	}

	wantPermissions := map[string][]string{
		authtypes.FeeCollectorName:          nil,
		stakingtypes.BondedPoolName:         {authtypes.Burner, authtypes.Staking},
		stakingtypes.NotBondedPoolName:      {authtypes.Burner, authtypes.Staking},
		stakingtypes.KeyRotationFeePoolName: {authtypes.Burner},
	}
	for moduleName, expectedPermissions := range wantPermissions {
		moduleAddress, gotPermissions := fixture.app.AccountKeeper.GetModuleAddressAndPermissions(moduleName)
		if len(moduleAddress) == 0 {
			t.Fatalf("module %q has no registered account address", moduleName)
		}
		if !slices.Equal(gotPermissions, expectedPermissions) {
			t.Fatalf("module %q permissions are %v, want %v", moduleName, gotPermissions, expectedPermissions)
		}
		if !fixture.app.BankKeeper.BlockedAddr(moduleAddress) {
			t.Fatalf("module account %q is not blocked from ordinary bank sends", moduleName)
		}
		account := fixture.app.AccountKeeper.GetAccount(ctx, moduleAddress)
		if _, ok := account.(sdk.ModuleAccountI); !ok {
			t.Fatalf("genesis account for module %q has type %T, want sdk.ModuleAccountI", moduleName, account)
		}
	}
	if fixture.app.BankKeeper.BlockedAddr(fixture.sender) || fixture.app.BankKeeper.BlockedAddr(fixture.recipient) {
		t.Fatal("ordinary user account was unexpectedly added to the bank block list")
	}
	feeCollector := fixture.app.AccountKeeper.GetModuleAddress(authtypes.FeeCollectorName)
	if balance := fixture.app.BankKeeper.GetBalance(ctx, feeCollector, TestBondDenom); !balance.Amount.IsZero() {
		t.Fatalf("fee collector has unexpected genesis balance %s", balance)
	}
}

func TestNormalHeightExportCanBeReimported(t *testing.T) {
	fixture := newTransactionLifecycleFixture(t)
	const transferAmount int64 = 8
	txBytes := fixture.signedSend(t, fixture.recipient, transferAmount, 0, fixture.chainID, fixture.accountNumber, 0, false)
	assertTransactionResult(t, fixture.deliver(t, txBytes), true)

	exported, err := fixture.app.ExportAppStateAndValidators(false, nil, nil)
	if err != nil {
		t.Fatalf("export normal-height application state: %v", err)
	}
	if want := fixture.app.LastBlockHeight() + 1; exported.Height != want {
		t.Fatalf("normal-height export reports height %d, want next height %d", exported.Height, want)
	}
	if len(exported.Validators) != 1 {
		t.Fatalf("normal-height export includes %d validators, want one", len(exported.Validators))
	}

	reimportAppOptions := viper.New()
	reimportAppOptions.Set(flags.FlagHome, t.TempDir())
	reimportAppOptions.Set(flags.FlagChainID, fixture.chainID)
	reimportAppOptions.Set(server.FlagInterBlockCache, false)
	reimportAppOptions.Set(server.FlagPruning, "default")
	reimportAppOptions.Set(server.FlagMinGasPrices, "0"+TestBondDenom)
	reimportAppOptions.Set(server.FlagQueryGasLimit, DefaultRPCQueryGasLimit)
	reimportAppOptions.Set(server.FlagIAVLCacheSize, 781250)
	reimportBaseAppOptions := server.DefaultBaseappOptions(reimportAppOptions)
	reimportedApp := NewApp(log.NewNopLogger(), dbm.NewMemDB(), true, reimportAppOptions, reimportBaseAppOptions...)
	initResponse, err := reimportedApp.InitChain(&abci.RequestInitChain{
		ChainId:         fixture.chainID,
		InitialHeight:   exported.Height,
		Time:            time.Unix(100, 0),
		ConsensusParams: &exported.ConsensusParams,
		AppStateBytes:   exported.AppState,
	})
	if err != nil {
		t.Fatalf("re-import normal-height application export: %v", err)
	}
	if initResponse == nil || len(initResponse.Validators) != 1 {
		if initResponse == nil {
			t.Fatal("re-import InitChain returned a nil response")
		}
		t.Fatalf("re-import InitChain returned %d validator updates, want one", len(initResponse.Validators))
	}

	ctx := reimportedApp.NewContextLegacy(false, cmtproto.Header{
		ChainID: fixture.chainID,
		Height:  exported.Height,
		Time:    time.Unix(100, 0),
	})
	account := reimportedApp.AccountKeeper.GetAccount(ctx, fixture.sender)
	if account == nil || account.GetSequence() != 1 {
		t.Fatalf("re-imported sender account is %+v, want sequence 1", account)
	}
	if got := reimportedApp.BankKeeper.GetBalance(ctx, fixture.sender, TestBondDenom).Amount; !got.Equal(sdkmath.NewInt(10_000_000 - transferAmount)) {
		t.Fatalf("re-imported sender balance is %s, want %dutest", got, 10_000_000-transferAmount)
	}
	if got := reimportedApp.BankKeeper.GetBalance(ctx, fixture.recipient, TestBondDenom).Amount; !got.Equal(sdkmath.NewInt(100 + transferAmount)) {
		t.Fatalf("re-imported recipient balance is %s, want %dutest", got, 100+transferAmount)
	}
}

func TestZeroHeightExportIsExplicitlyUnsupported(t *testing.T) {
	chainApp := NewApp(log.NewNopLogger(), dbm.NewMemDB(), false, viper.New())
	_, err := chainApp.ExportAppStateAndValidators(true, nil, nil)
	const wantError = "zero-height export is not supported by this development scaffold"
	if err == nil || err.Error() != wantError {
		t.Fatalf("zero-height export error is %v, want %q", err, wantError)
	}
}

func TestInitChainRejectsStructurallyValidInvalidModuleGenesis(t *testing.T) {
	testCases := []struct {
		name      string
		wantError string
		mutate    func(t *testing.T, chainApp *App, genesis GenesisState)
	}{
		{
			name:      "bank supply does not match balances",
			wantError: "genesis supply is incorrect",
			mutate: func(t *testing.T, chainApp *App, genesis GenesisState) {
				var bankGenesis banktypes.GenesisState
				if err := chainApp.AppCodec().UnmarshalJSON(genesis[banktypes.ModuleName], &bankGenesis); err != nil {
					t.Fatalf("decode bank genesis: %v", err)
				}
				bankGenesis.Balances = []banktypes.Balance{{
					Address: sdk.AccAddress(make([]byte, 20)).String(),
					Coins:   sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, 1)),
				}}
				bankGenesis.Supply = sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, 2))
				raw, err := chainApp.AppCodec().MarshalJSON(&bankGenesis)
				if err != nil {
					t.Fatalf("marshal invalid bank genesis: %v", err)
				}
				genesis[banktypes.ModuleName] = raw
			},
		},
		{
			name:      "nonpositive staking unbonding time",
			wantError: "unbonding time must be positive",
			mutate: func(t *testing.T, chainApp *App, genesis GenesisState) {
				var stakingGenesis stakingtypes.GenesisState
				if err := chainApp.AppCodec().UnmarshalJSON(genesis[stakingtypes.ModuleName], &stakingGenesis); err != nil {
					t.Fatalf("decode staking genesis: %v", err)
				}
				stakingGenesis.Params.UnbondingTime = 0
				raw, err := chainApp.AppCodec().MarshalJSON(&stakingGenesis)
				if err != nil {
					t.Fatalf("marshal invalid staking genesis: %v", err)
				}
				genesis[stakingtypes.ModuleName] = raw
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			const chainID = "orbit-invalid-module-genesis-test"
			appOptions := viper.New()
			appOptions.Set(flags.FlagHome, t.TempDir())
			appOptions.Set(flags.FlagChainID, chainID)
			appOptions.Set(server.FlagInterBlockCache, false)
			appOptions.Set(server.FlagPruning, "default")
			appOptions.Set(server.FlagMinGasPrices, "0"+TestBondDenom)
			appOptions.Set(server.FlagQueryGasLimit, DefaultRPCQueryGasLimit)
			appOptions.Set(server.FlagIAVLCacheSize, 781250)
			baseAppOptions := server.DefaultBaseappOptions(appOptions)
			chainApp := NewApp(log.NewNopLogger(), dbm.NewMemDB(), true, appOptions, baseAppOptions...)
			genesis := chainApp.DefaultGenesis()
			testCase.mutate(t, chainApp, genesis)
			appState, err := json.Marshal(genesis)
			if err != nil {
				t.Fatalf("marshal application genesis: %v", err)
			}
			_, err = chainApp.InitChain(&abci.RequestInitChain{
				ChainId:         chainID,
				InitialHeight:   1,
				Time:            time.Unix(1, 0),
				ConsensusParams: simtestutil.DefaultConsensusParams,
				AppStateBytes:   appState,
			})
			if err == nil {
				t.Fatal("InitChain accepted structurally valid but invalid module genesis")
			}
			if !strings.Contains(err.Error(), testCase.wantError) {
				t.Fatalf("InitChain returned %v, want error containing %q", err, testCase.wantError)
			}
		})
	}
}

func TestInitChainRejectsMalformedApplicationGenesis(t *testing.T) {
	const chainID = "orbit-invalid-genesis-test"
	appOptions := viper.New()
	appOptions.Set(flags.FlagHome, t.TempDir())
	appOptions.Set(flags.FlagChainID, chainID)
	appOptions.Set(server.FlagInterBlockCache, false)
	appOptions.Set(server.FlagPruning, "default")
	appOptions.Set(server.FlagMinGasPrices, "0"+TestBondDenom)
	appOptions.Set(server.FlagQueryGasLimit, DefaultRPCQueryGasLimit)
	appOptions.Set(server.FlagIAVLCacheSize, 781250)
	baseAppOptions := server.DefaultBaseappOptions(appOptions)
	chainApp := NewApp(log.NewNopLogger(), dbm.NewMemDB(), true, appOptions, baseAppOptions...)
	_, err := chainApp.InitChain(&abci.RequestInitChain{
		ChainId:         chainID,
		InitialHeight:   1,
		Time:            time.Unix(1, 0),
		ConsensusParams: simtestutil.DefaultConsensusParams,
		AppStateBytes:   []byte("{"),
	})
	if err == nil {
		t.Fatal("InitChain accepted malformed application-genesis JSON")
	}
}

func TestTransactionAnteAndExecutionFailuresHaveDifferentStateEffects(t *testing.T) {
	fixture := newTransactionLifecycleFixture(t)
	const (
		initialSenderBalance    int64 = 10_000_000
		initialRecipientBalance int64 = 100
	)
	fixture.assertBalancesAndSequence(t, 0, initialSenderBalance, initialRecipientBalance, 0)

	// The scaffold uses the SDK ante handler. This nonzero fee demonstrates
	// its current fee_collector behavior; it is not approval of ordinary fee policy D-05.
	firstTx := fixture.signedSend(t, fixture.recipient, 5, 7, fixture.chainID, fixture.accountNumber, 0, false)
	assertTransactionResult(t, fixture.deliver(t, firstTx), true)
	fixture.assertBalancesAndSequence(t, 1, initialSenderBalance-12, initialRecipientBalance+5, 7)

	invalidSignatureTx := fixture.signedSend(t, fixture.recipient, 1, 11, fixture.chainID, fixture.accountNumber, 1, true)
	assertTransactionResult(t, fixture.deliver(t, invalidSignatureTx), false)
	fixture.assertBalancesAndSequence(t, 1, initialSenderBalance-12, initialRecipientBalance+5, 7)

	wrongChainTx := fixture.signedSend(t, fixture.recipient, 1, 11, "orbit-wrong-chain", fixture.accountNumber, 1, false)
	assertTransactionResult(t, fixture.deliver(t, wrongChainTx), false)
	fixture.assertBalancesAndSequence(t, 1, initialSenderBalance-12, initialRecipientBalance+5, 7)

	wrongAccountNumberTx := fixture.signedSend(t, fixture.recipient, 1, 11, fixture.chainID, fixture.accountNumber+1, 1, false)
	assertTransactionResult(t, fixture.deliver(t, wrongAccountNumberTx), false)
	fixture.assertBalancesAndSequence(t, 1, initialSenderBalance-12, initialRecipientBalance+5, 7)

	// A fee larger than the sender's remaining balance fails in ante; it must
	// not consume sequence or partially debit the account/fee collector.
	insufficientFeeBalanceTx := fixture.signedSend(
		t, fixture.recipient, 1, initialSenderBalance, fixture.chainID, fixture.accountNumber, 1, false,
	)
	assertTransactionResult(t, fixture.deliver(t, insufficientFeeBalanceTx), false)
	fixture.assertBalancesAndSequence(t, 1, initialSenderBalance-12, initialRecipientBalance+5, 7)

	// Replaying the first accepted transaction and skipping the current sequence
	// both fail in ante; neither failure commits its temporary fee deduction.
	assertTransactionResult(t, fixture.deliver(t, firstTx), false)
	fixture.assertBalancesAndSequence(t, 1, initialSenderBalance-12, initialRecipientBalance+5, 7)
	skippedSequenceTx := fixture.signedSend(t, fixture.recipient, 1, 11, fixture.chainID, fixture.accountNumber, 2, false)
	assertTransactionResult(t, fixture.deliver(t, skippedSequenceTx), false)
	fixture.assertBalancesAndSequence(t, 1, initialSenderBalance-12, initialRecipientBalance+5, 7)

	// Decode failure occurs before ante, so it cannot change the fee or sequence.
	assertTransactionResult(t, fixture.deliver(t, []byte{0xff}), false)
	fixture.assertBalancesAndSequence(t, 1, initialSenderBalance-12, initialRecipientBalance+5, 7)

	// Once ante succeeds, its fee and sequence are committed separately from
	// message execution. This output equals the remaining balance before fees,
	// so outputs plus fee exceed the available balance; only the fee is committed.
	insufficientOutputsPlusFeeTx := fixture.signedSend(
		t, fixture.recipient, initialSenderBalance-12, 13, fixture.chainID, fixture.accountNumber, 1, false,
	)
	assertTransactionResult(t, fixture.deliver(t, insufficientOutputsPlusFeeTx), false)
	fixture.assertBalancesAndSequence(t, 2, initialSenderBalance-25, initialRecipientBalance+5, 20)

	feeCollector := fixture.app.AccountKeeper.GetModuleAddress(authtypes.FeeCollectorName)
	if !fixture.app.BankKeeper.BlockedAddr(feeCollector) {
		t.Fatal("fee collector module address is not blocked as an ordinary MsgSend recipient")
	}
	blockedRecipientTx := fixture.signedSend(t, feeCollector, 5, 17, fixture.chainID, fixture.accountNumber, 2, false)
	assertTransactionResult(t, fixture.deliver(t, blockedRecipientTx), false)
	fixture.assertBalancesAndSequence(t, 3, initialSenderBalance-42, initialRecipientBalance+5, 37)

	// The first message would transfer successfully, but the second fails. The
	// transaction-level cache must discard the first message's balance changes
	// while retaining the fee and sequence effects already committed by ante.
	multiMessageFailureTx := fixture.signedMessages(t, []sdk.Msg{
		&banktypes.MsgSend{
			FromAddress: fixture.sender.String(),
			ToAddress:   fixture.recipient.String(),
			Amount:      sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, 4)),
		},
		&banktypes.MsgSend{
			FromAddress: fixture.sender.String(),
			ToAddress:   fixture.recipient.String(),
			Amount:      sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, initialSenderBalance+1)),
		},
	}, 23, fixture.chainID, fixture.accountNumber, 3, false)
	assertTransactionResult(t, fixture.deliver(t, multiMessageFailureTx), false)
	fixture.assertBalancesAndSequence(t, 4, initialSenderBalance-65, initialRecipientBalance+5, 60)

	// A later valid transaction proves that the account remains usable at the
	// sequence persisted after message-level failures.
	finalTx := fixture.signedSend(t, fixture.recipient, 2, 19, fixture.chainID, fixture.accountNumber, 4, false)
	assertTransactionResult(t, fixture.deliver(t, finalTx), true)
	fixture.assertBalancesAndSequence(t, 5, initialSenderBalance-86, initialRecipientBalance+7, 79)
}

type transactionLifecycleFixture struct {
	app              *App
	chainID          string
	senderKey        cryptotypes.PrivKey
	sender           sdk.AccAddress
	recipient        sdk.AccAddress
	accountNumber    uint64
	validatorAddress sdk.ValAddress
	validatorSet     *cmttypes.ValidatorSet
	initResponse     *abci.ResponseInitChain
	nextHeight       int64
}

func newTransactionLifecycleFixture(t *testing.T) *transactionLifecycleFixture {
	t.Helper()

	const chainID = "orbit-transaction-lifecycle-test"
	appOptions := viper.New()
	appOptions.Set(flags.FlagHome, t.TempDir())
	appOptions.Set(flags.FlagChainID, chainID)
	appOptions.Set(server.FlagInterBlockCache, false)
	appOptions.Set(server.FlagPruning, "default")
	appOptions.Set(server.FlagMinGasPrices, "0"+TestBondDenom)
	appOptions.Set(server.FlagQueryGasLimit, DefaultRPCQueryGasLimit)
	appOptions.Set(server.FlagIAVLCacheSize, 781250)
	baseAppOptions := server.DefaultBaseappOptions(appOptions)
	db, err := dbm.NewDB("application", dbm.PebbleDBBackend, t.TempDir())
	if err != nil {
		t.Fatalf("open transaction test database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close transaction test database: %v", err)
		}
	})
	chainApp := NewApp(log.NewNopLogger(), db, true, appOptions, baseAppOptions...)

	senderKey := secp256k1.GenPrivKeyFromSecret([]byte("orbit-transaction-lifecycle-sender"))
	recipientKey := secp256k1.GenPrivKeyFromSecret([]byte("orbit-transaction-lifecycle-recipient"))
	sender := sdk.AccAddress(senderKey.PubKey().Address().Bytes())
	recipient := sdk.AccAddress(recipientKey.PubKey().Address().Bytes())
	senderAccount := authtypes.NewBaseAccount(sender, nil, 0, 0)
	recipientAccount := authtypes.NewBaseAccount(recipient, nil, 0, 0)

	privVal := mock.NewPV()
	consensusPubKey, err := privVal.GetPubKey()
	if err != nil {
		t.Fatalf("get transaction test validator public key: %v", err)
	}
	validatorSet := cmttypes.NewValidatorSet([]*cmttypes.Validator{
		cmttypes.NewValidator(consensusPubKey, 1),
	})
	validatorAddress := sdk.ValAddress(sender.Bytes())

	genesis, err := simtestutil.GenesisStateWithValSet(
		chainApp.AppCodec(),
		chainApp.DefaultGenesis(),
		validatorSet,
		[]authtypes.GenesisAccount{senderAccount, recipientAccount},
		banktypes.Balance{
			Address: sender.String(),
			Coins:   sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, 10_000_000)),
		},
		banktypes.Balance{
			Address: recipient.String(),
			Coins:   sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, 100)),
		},
	)
	if err != nil {
		t.Fatalf("build transaction test genesis: %v", err)
	}
	var stakingGenesis stakingtypes.GenesisState
	if err := chainApp.AppCodec().UnmarshalJSON(genesis[stakingtypes.ModuleName], &stakingGenesis); err != nil {
		t.Fatalf("decode transaction test staking genesis: %v", err)
	}
	if len(stakingGenesis.Validators) != 1 || len(stakingGenesis.Delegations) != 1 {
		t.Fatalf("transaction test genesis has %d validators and %d delegations, want one each", len(stakingGenesis.Validators), len(stakingGenesis.Delegations))
	}
	stakingGenesis.Validators[0].OperatorAddress = validatorAddress.String()
	stakingGenesis.Delegations[0].ValidatorAddress = validatorAddress.String()
	genesis[stakingtypes.ModuleName], err = chainApp.AppCodec().MarshalJSON(&stakingGenesis)
	if err != nil {
		t.Fatalf("marshal transaction test staking genesis: %v", err)
	}
	appState, err := json.Marshal(genesis)
	if err != nil {
		t.Fatalf("marshal transaction test genesis: %v", err)
	}
	initResponse, err := chainApp.InitChain(&abci.RequestInitChain{
		ChainId:         chainID,
		InitialHeight:   1,
		Time:            time.Unix(1, 0),
		ConsensusParams: simtestutil.DefaultConsensusParams,
		AppStateBytes:   appState,
	})
	if err != nil {
		t.Fatalf("initialize transaction test chain: %v", err)
	}

	ctx := chainApp.NewContextLegacy(false, cmtproto.Header{
		ChainID: chainID,
		Height:  1,
		Time:    time.Unix(2, 0),
	})
	account := chainApp.AccountKeeper.GetAccount(ctx, sender)
	if account == nil {
		t.Fatal("sender account is missing after InitChain")
	}
	if account.GetSequence() != 0 {
		t.Fatalf("sender sequence after InitChain is %d, want zero", account.GetSequence())
	}

	return &transactionLifecycleFixture{
		app:              chainApp,
		chainID:          chainID,
		senderKey:        senderKey,
		sender:           sender,
		recipient:        recipient,
		accountNumber:    account.GetAccountNumber(),
		validatorAddress: validatorAddress,
		validatorSet:     validatorSet,
		initResponse:     initResponse,
		nextHeight:       1,
	}
}

func (fixture *transactionLifecycleFixture) signedSend(
	t *testing.T,
	recipient sdk.AccAddress,
	amount int64,
	fee int64,
	signChainID string,
	accountNumber uint64,
	sequence uint64,
	corruptSignature bool,
) []byte {
	t.Helper()
	msg := &banktypes.MsgSend{
		FromAddress: fixture.sender.String(),
		ToAddress:   recipient.String(),
		Amount:      sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, amount)),
	}
	return fixture.signedMessages(t, []sdk.Msg{msg}, fee, signChainID, accountNumber, sequence, corruptSignature)
}

func (fixture *transactionLifecycleFixture) signedMessages(
	t *testing.T,
	msgs []sdk.Msg,
	fee int64,
	signChainID string,
	accountNumber uint64,
	sequence uint64,
	corruptSignature bool,
) []byte {
	t.Helper()
	txConfig := fixture.app.TxConfig()
	txBuilder := txConfig.NewTxBuilder()
	if err := txBuilder.SetMsgs(msgs...); err != nil {
		t.Fatalf("set transaction messages: %v", err)
	}
	feeCoins := sdk.NewCoins()
	if fee != 0 {
		feeCoins = sdk.NewCoins(sdk.NewInt64Coin(TestBondDenom, fee))
	}
	txBuilder.SetFeeAmount(feeCoins)
	txBuilder.SetGasLimit(200_000)

	signMode, err := authsigning.APISignModeToInternal(txConfig.SignModeHandler().DefaultMode())
	if err != nil {
		t.Fatalf("convert default signing mode: %v", err)
	}
	signatures := []txsigning.SignatureV2{{
		PubKey: fixture.senderKey.PubKey(),
		Data: &txsigning.SingleSignatureData{
			SignMode: signMode,
		},
		Sequence: sequence,
	}}
	if err := txBuilder.SetSignatures(signatures...); err != nil {
		t.Fatalf("set initial signer info: %v", err)
	}
	signerData := authsigning.SignerData{
		Address:       fixture.sender.String(),
		ChainID:       signChainID,
		AccountNumber: accountNumber,
		Sequence:      sequence,
		PubKey:        fixture.senderKey.PubKey(),
	}
	signBytes, err := authsigning.GetSignBytesAdapter(
		context.Background(), txConfig.SignModeHandler(), signMode, signerData, txBuilder.GetTx(),
	)
	if err != nil {
		t.Fatalf("build transaction sign bytes: %v", err)
	}
	signature, err := fixture.senderKey.Sign(signBytes)
	if err != nil {
		t.Fatalf("sign bank transaction: %v", err)
	}
	if corruptSignature {
		signature = append([]byte(nil), signature...)
		signature[0] ^= 0xff
	}
	signatureData, ok := signatures[0].Data.(*txsigning.SingleSignatureData)
	if !ok {
		t.Fatal("transaction signature data is not single-signature data")
	}
	signatureData.Signature = signature
	if err := txBuilder.SetSignatures(signatures...); err != nil {
		t.Fatalf("set final transaction signature: %v", err)
	}
	txBytes, err := txConfig.TxEncoder()(txBuilder.GetTx())
	if err != nil {
		t.Fatalf("encode signed bank transaction: %v", err)
	}
	return txBytes
}

func (fixture *transactionLifecycleFixture) deliver(t *testing.T, txBytes []byte) *abci.ExecTxResult {
	t.Helper()
	response, err := fixture.app.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height:             fixture.nextHeight,
		Time:               time.Unix(fixture.nextHeight+1, 0),
		NextValidatorsHash: fixture.validatorSet.Hash(),
		Txs:                [][]byte{txBytes},
	})
	if err != nil {
		t.Fatalf("finalize transaction block at height %d: %v", fixture.nextHeight, err)
	}
	if response == nil || len(response.TxResults) != 1 {
		if response == nil {
			t.Fatal("FinalizeBlock returned a nil response")
		}
		t.Fatalf("FinalizeBlock returned %d transaction results, want 1", len(response.TxResults))
	}
	result := response.TxResults[0]
	if result == nil {
		t.Fatal("FinalizeBlock returned a nil transaction result")
	}
	if _, err := fixture.app.Commit(); err != nil {
		t.Fatalf("commit transaction block at height %d: %v", fixture.nextHeight, err)
	}
	fixture.nextHeight++
	return result
}

func (fixture *transactionLifecycleFixture) assertBalancesAndSequence(
	t *testing.T,
	sequence uint64,
	senderBalance int64,
	recipientBalance int64,
	feeCollectorBalance int64,
) {
	t.Helper()
	var ctx sdk.Context
	if fixture.nextHeight == 1 {
		ctx = fixture.app.NewContextLegacy(false, cmtproto.Header{
			ChainID: fixture.chainID,
			Height:  fixture.nextHeight,
			Time:    time.Unix(fixture.nextHeight+1, 0),
		})
	} else {
		var err error
		ctx, err = fixture.app.CreateQueryContext(fixture.nextHeight-1, false)
		if err != nil {
			t.Fatalf("create committed-state query context at height %d: %v", fixture.nextHeight-1, err)
		}
	}
	senderAccount := fixture.app.AccountKeeper.GetAccount(ctx, fixture.sender)
	if senderAccount == nil {
		t.Fatal("sender account disappeared from committed state")
	}
	if got := senderAccount.GetSequence(); got != sequence {
		t.Fatalf("sender sequence is %d, want %d", got, sequence)
	}
	feeCollector := fixture.app.AccountKeeper.GetModuleAddress(authtypes.FeeCollectorName)
	balances := []struct {
		name    string
		address sdk.AccAddress
		want    int64
	}{
		{name: "sender", address: fixture.sender, want: senderBalance},
		{name: "recipient", address: fixture.recipient, want: recipientBalance},
		{name: "fee collector", address: feeCollector, want: feeCollectorBalance},
	}
	for _, check := range balances {
		got := fixture.app.BankKeeper.GetBalance(ctx, check.address, TestBondDenom)
		if !got.Amount.Equal(sdkmath.NewInt(check.want)) {
			t.Errorf("%s balance is %s, want %dutest", check.name, got, check.want)
		}
	}
}

func assertTransactionResult(t *testing.T, result *abci.ExecTxResult, wantSuccess bool) {
	t.Helper()
	if result == nil {
		t.Fatal("transaction result is nil")
	}
	if wantSuccess && result.Code != 0 {
		t.Fatalf("valid transaction failed with code %d: %s", result.Code, result.Log)
	}
	if !wantSuccess && result.Code == 0 {
		t.Fatal("invalid transaction unexpectedly succeeded")
	}
}
