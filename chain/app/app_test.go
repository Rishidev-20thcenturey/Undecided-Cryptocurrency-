package app

import (
	"testing"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/viper"

	"cosmossdk.io/log/v2"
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
