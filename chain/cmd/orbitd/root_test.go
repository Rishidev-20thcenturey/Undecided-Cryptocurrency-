package main

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	orbitapp "github.com/Rishidev-20thcenturey/Undecided-Cryptocurrency-/chain/app"
	"github.com/cosmos/cosmos-sdk/server"
	serverconfig "github.com/cosmos/cosmos-sdk/server/config"
	"github.com/spf13/cobra"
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

func TestStartCommandRejectsUnboundedQueryGasLimitFlag(t *testing.T) {
	home := t.TempDir()
	rootCmd, _, startReached := newTestStartCommand(t)
	rootCmd.SetArgs([]string{"start", "--home", home, "--query-gas-limit=0"})

	err := rootCmd.Execute()
	assertQueryGasLimitRejected(t, err)
	if *startReached {
		t.Fatal("start command ran even though --query-gas-limit=0 should be rejected")
	}
}

func TestStartCommandAllowsFiniteQueryGasLimit(t *testing.T) {
	rootCmd, startCmd, startReached := newTestStartCommand(t)
	rootCmd.SetArgs([]string{"start", "--home", t.TempDir(), "--query-gas-limit=123456"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("start command rejected a finite query-gas limit: %v", err)
	}
	if !*startReached {
		t.Fatal("start command did not reach its test handler with a finite query-gas limit")
	}
	if got := server.GetServerContextFromCmd(startCmd).Viper.GetUint64(server.FlagQueryGasLimit); got != 123456 {
		t.Fatalf("effective query-gas limit is %d, want CLI value 123456", got)
	}
}

func TestUnrelatedCommandIsNotBlockedByZeroQueryGasLimit(t *testing.T) {
	home := t.TempDir()
	configDir := filepath.Join(home, "config")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatalf("create node config directory: %v", err)
	}
	appConfigPath := filepath.Join(configDir, "app.toml")
	if err := os.WriteFile(appConfigPath, []byte("query-gas-limit = 0\n"), 0o600); err != nil {
		t.Fatalf("write node app config: %v", err)
	}

	rootCmd := NewRootCmd()
	initCmd, _, err := rootCmd.Find([]string{"init"})
	if err != nil {
		t.Fatalf("find unrelated init command: %v", err)
	}
	initReached := false
	initCmd.RunE = func(*cobra.Command, []string) error {
		initReached = true
		return nil
	}
	rootCmd.SilenceUsage = true
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	rootCmd.SetArgs([]string{"init", "local-test", "--chain-id", "orbit-unrelated-command-test", "--home", home})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("unrelated init command was blocked by query-gas-limit=0: %v", err)
	}
	if !initReached {
		t.Fatal("init command did not reach its test handler")
	}
}

func TestStartCommandRejectsZeroQueryGasLimitFromAppConfig(t *testing.T) {
	home := t.TempDir()
	configDir := filepath.Join(home, "config")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatalf("create node config directory: %v", err)
	}
	appConfigPath := filepath.Join(configDir, "app.toml")
	if err := os.WriteFile(appConfigPath, []byte("query-gas-limit = 0\n"), 0o600); err != nil {
		t.Fatalf("write node app config: %v", err)
	}

	rootCmd, startCmd, startReached := newTestStartCommand(t)
	queryGasFlag := startCmd.Flags().Lookup(server.FlagQueryGasLimit)
	if queryGasFlag == nil {
		t.Fatalf("start command does not expose --%s", server.FlagQueryGasLimit)
	}
	// Give the unchanged CLI flag a finite fallback so this test proves that
	// the zero value is read from app.toml rather than from the SDK's flag default.
	finiteFallback := strconv.FormatUint(orbitapp.DefaultRPCQueryGasLimit, 10)
	if err := queryGasFlag.Value.Set(finiteFallback); err != nil {
		t.Fatalf("set finite query-gas flag fallback: %v", err)
	}
	queryGasFlag.DefValue = finiteFallback
	if queryGasFlag.Changed {
		t.Fatal("query-gas-limit test fallback must remain an unchanged flag default")
	}

	rootCmd.SetArgs([]string{"start", "--home", home})
	err := rootCmd.Execute()
	assertQueryGasLimitRejected(t, err)
	if got := server.GetServerContextFromCmd(startCmd).Viper.GetUint64(server.FlagQueryGasLimit); got != 0 {
		t.Fatalf("effective query-gas limit is %d, want zero from app.toml", got)
	}
	if *startReached {
		t.Fatal("start command ran even though app.toml sets query-gas-limit to zero")
	}
}

func newTestStartCommand(t *testing.T) (*cobra.Command, *cobra.Command, *bool) {
	t.Helper()
	rootCmd := NewRootCmd()
	startCmd, _, err := rootCmd.Find([]string{"start"})
	if err != nil {
		t.Fatalf("find SDK start command: %v", err)
	}
	startReached := false
	startCmd.RunE = func(*cobra.Command, []string) error {
		startReached = true
		return nil
	}
	rootCmd.SilenceUsage = true
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	startCmd.SetOut(io.Discard)
	startCmd.SetErr(io.Discard)
	return rootCmd, startCmd, &startReached
}

func assertQueryGasLimitRejected(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("start command accepted an unbounded query-gas limit")
	}
	if !strings.Contains(err.Error(), "query-gas-limit must be greater than zero") {
		t.Fatalf("start command failed for the wrong reason: %v", err)
	}
}
