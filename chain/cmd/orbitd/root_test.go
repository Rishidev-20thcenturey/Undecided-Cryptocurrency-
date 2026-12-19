package main

import (
	"testing"

	orbitapp "github.com/Rishidev-20thcenturey/Undecided-Cryptocurrency-/chain/app"
	serverconfig "github.com/cosmos/cosmos-sdk/server/config"
)

func TestNodeConfigUsesFiniteQueryGasLimit(t *testing.T) {
	_, rawConfig := initAppConfig()
	cfg, ok := rawConfig.(*serverconfig.Config)
	if !ok {
		t.Fatalf("initAppConfig returned %T, want *serverconfig.Config", rawConfig)
	}
	if cfg.QueryGasLimit == 0 {
		t.Fatal("default node config leaves SDK queries unbounded")
	}
	if cfg.QueryGasLimit != orbitapp.DefaultRPCQueryGasLimit {
		t.Fatalf("default node query gas limit is %d, want calibrated limit %d", cfg.QueryGasLimit, orbitapp.DefaultRPCQueryGasLimit)
	}
}

func TestStartRejectsUnboundedQueryGasLimit(t *testing.T) {
	if err := validateQueryGasLimit(0); err == nil {
		t.Fatal("node startup accepted the SDK's unbounded query-gas limit")
	}
	if err := validateQueryGasLimit(1); err != nil {
		t.Fatalf("node startup rejected a finite query-gas limit: %v", err)
	}
}
