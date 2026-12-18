package app

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	cmttypes "github.com/cometbft/cometbft/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/viper"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/cosmos/cosmos-sdk/server"
	iavlstore "github.com/cosmos/cosmos-sdk/store/v2/iavl"
	"github.com/cosmos/cosmos-sdk/testutil/mock"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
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
}

func TestCommittedStoreVersionsRemainQueryable(t *testing.T) {
	const chainID = "orbit-store-version-test"
	appOptions := viper.New()
	appOptions.Set(flags.FlagHome, t.TempDir())
	appOptions.Set(flags.FlagChainID, chainID)
	appOptions.Set(server.FlagInterBlockCache, false)
	appOptions.Set("app-db-backend", string(dbm.PebbleDBBackend))
	appOptions.Set(server.FlagPruning, "default")
	appOptions.Set(server.FlagMinGasPrices, "0"+TestBondDenom)
	appOptions.Set(server.FlagIAVLCacheSize, 781250)
	baseAppOptions := server.DefaultBaseappOptions(appOptions)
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
	evidenceDB := dbm.NewPrefixDB(db, []byte("s/k:evidence/"))
	evidenceRootKeyForHeight := func(height int64) []byte {
		key := make([]byte, 13)
		key[0] = 's'
		binary.BigEndian.PutUint64(key[1:9], uint64(height))
		binary.BigEndian.PutUint32(key[9:], 1)
		return key
	}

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
	genesis, err := simtestutil.GenesisStateWithValSet(
		chainApp.AppCodec(),
		chainApp.DefaultGenesis(),
		validatorSet,
		[]authtypes.GenesisAccount{account},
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
		if height == 1 {
			for _, key := range chainApp.GetStoreKeys() {
				if key.Name() == "evidence" {
					store := chainApp.CommitMultiStore().GetStore(key).(*iavlstore.Store)
					t.Logf("before height 1 commit: evidence last commit=%d", store.LastCommitID().Version)
				}
			}
		}
		if _, err = chainApp.Commit(); err != nil {
			t.Fatalf("commit block at height %d: %v", height, err)
		}
		if _, err = chainApp.CommitMultiStore().CacheMultiStoreWithVersion(height); err != nil {
			t.Logf("multistore latest version: %d", chainApp.CommitMultiStore().LatestVersion())
			for _, key := range chainApp.GetStoreKeys() {
				if store, ok := chainApp.CommitMultiStore().GetStore(key).(*iavlstore.Store); ok {
					_, immutableErr := store.GetImmutable(height)
					t.Logf(
						"store %s: last commit=%d, version exists=%t, available versions=%v, immutable error=%v",
						key.Name(), store.LastCommitID().Version, store.VersionExists(height), store.GetAllVersions(), immutableErr,
					)
				}
			}
			evidenceRootKey := evidenceRootKeyForHeight(height)
			evidenceRoot, rootErr := evidenceDB.Get(evidenceRootKey)
			evidenceRootExists, hasErr := evidenceDB.Has(evidenceRootKey)
			t.Logf(
				"evidence raw root: exists=%t has error=%v get error=%v value nil=%t value bytes=%x",
				evidenceRootExists, hasErr, rootErr, evidenceRoot == nil, evidenceRoot,
			)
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
}
