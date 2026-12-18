package app

import (
	"encoding/json"
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/viper"
	"google.golang.org/protobuf/types/known/timestamppb"

	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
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
	chainApp := NewApp(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		true,
		viper.New(),
		baseapp.SetChainID(chainID),
	)
	appState, err := json.Marshal(chainApp.DefaultGenesis())
	if err != nil {
		t.Fatalf("marshal default genesis: %v", err)
	}

	_, err = chainApp.InitChain(&abci.RequestInitChain{
		ChainId:       chainID,
		InitialHeight: 1,
		Time:          timestamppb.New(time.Unix(1, 0)),
		AppStateBytes: appState,
	})
	if err != nil {
		t.Fatalf("initialize chain: %v", err)
	}

	for height := int64(1); height <= 10; height++ {
		_, err = chainApp.FinalizeBlock(&abci.RequestFinalizeBlock{
			Height: height,
			Time:   timestamppb.New(time.Unix(height+1, 0)),
		})
		if err != nil {
			t.Fatalf("finalize block at height %d: %v", height, err)
		}
		if _, err = chainApp.Commit(); err != nil {
			t.Fatalf("commit block at height %d: %v", height, err)
		}
		if _, err = chainApp.CommitMultiStore().CacheMultiStoreWithVersion(height); err != nil {
			t.Fatalf("query committed store version %d: %v", height, err)
		}
	}
}
