package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	cmtcfg "github.com/cometbft/cometbft/config"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"cosmossdk.io/log/v2"

	orbitapp "github.com/Rishidev-20thcenturey/Undecided-Cryptocurrency-/chain/app"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/config"
	"github.com/cosmos/cosmos-sdk/client/debug"
	"github.com/cosmos/cosmos-sdk/client/flags"
	nodeservice "github.com/cosmos/cosmos-sdk/client/grpc/node"
	"github.com/cosmos/cosmos-sdk/client/keys"
	"github.com/cosmos/cosmos-sdk/client/pruning"
	"github.com/cosmos/cosmos-sdk/client/rpc"
	"github.com/cosmos/cosmos-sdk/client/snapshot"
	"github.com/cosmos/cosmos-sdk/server"
	serverconfig "github.com/cosmos/cosmos-sdk/server/config"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	authcmd "github.com/cosmos/cosmos-sdk/x/auth/client/cli"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	genutilcli "github.com/cosmos/cosmos-sdk/x/genutil/client/cli"
)

// NewRootCmd constructs the orbitd command tree.
func NewRootCmd() *cobra.Command {
	appOptions := viper.New()
	appOptions.Set(flags.FlagHome, orbitapp.DefaultNodeHome)
	tempApp := orbitapp.NewApp(log.NewNopLogger(), dbm.NewMemDB(), true, appOptions)

	initClientCtx := client.Context{}.
		WithCodec(tempApp.AppCodec()).
		WithInterfaceRegistry(tempApp.InterfaceRegistry()).
		WithTxConfig(tempApp.TxConfig()).
		WithLegacyAmino(tempApp.LegacyAmino()).
		WithInput(os.Stdin).
		WithAccountRetriever(authtypes.AccountRetriever{}).
		WithHomeDir(orbitapp.DefaultNodeHome).
		WithViper("")

	rootCmd := &cobra.Command{
		Use:           "orbitd",
		Short:         "ORBIT disposable local development node",
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SetOut(cmd.OutOrStdout())
			cmd.SetErr(cmd.ErrOrStderr())

			initClientCtx = initClientCtx.WithCmdContext(cmd.Context())
			var err error
			initClientCtx, err = client.ReadPersistentCommandFlags(initClientCtx, cmd.Flags())
			if err != nil {
				return err
			}
			initClientCtx, err = config.ReadFromClientConfig(initClientCtx)
			if err != nil {
				return err
			}
			if err := client.SetCmdClientContextHandler(initClientCtx, cmd); err != nil {
				return err
			}

			appTemplate, appConfig := initAppConfig()
			if err := server.InterceptConfigsPreRunHandler(cmd, appTemplate, appConfig, initCometBFTConfig()); err != nil {
				return err
			}
			if cmd.Name() == "start" {
				queryGasLimit := server.GetServerContextFromCmd(cmd).Viper.GetUint64(server.FlagQueryGasLimit)
				return validateQueryGasLimit(queryGasLimit)
			}
			return nil
		},
	}
	// Install the SDK server context before child commands execute so the
	// pre-run config interceptor can populate the context consumed by start.
	rootCmd.SetContext(context.WithValue(context.Background(), server.ServerContextKey, server.NewDefaultContext()))

	initRootCmd(rootCmd, tempApp.TxConfig(), tempApp.BasicModuleManager)

	autoCLIOptions := tempApp.AutoCliOpts()
	autoCLIOptions.ClientCtx = initClientCtx
	nodeCommands := nodeservice.NewNodeCommands()
	autoCLIOptions.ModuleOptions[nodeCommands.Name()] = nodeCommands.AutoCLIOptions()
	if err := autoCLIOptions.EnhanceRootCommand(rootCmd); err != nil {
		panic(err)
	}

	return rootCmd
}

func initCometBFTConfig() *cmtcfg.Config {
	return cmtcfg.DefaultConfig()
}

func initAppConfig() (string, interface{}) {
	cfg := serverconfig.DefaultConfig()
	// Zero-fee acceptance is only for disposable local devnets. It must not be
	// treated as a public-network fee policy.
	cfg.MinGasPrices = "0" + orbitapp.TestBondDenom
	cfg.QueryGasLimit = orbitapp.DefaultRPCQueryGasLimit
	return serverconfig.DefaultConfigTemplate, cfg
}

func validateQueryGasLimit(queryGasLimit uint64) error {
	if queryGasLimit == 0 {
		return errors.New("query-gas-limit must be greater than zero before starting a node; zero leaves SDK queries unbounded")
	}
	return nil
}

func initRootCmd(rootCmd *cobra.Command, txConfig client.TxConfig, basicManager module.BasicManager) {
	sdk.GetConfig().Seal()

	rootCmd.AddCommand(
		genutilcli.InitCmd(basicManager, orbitapp.DefaultNodeHome),
		debug.Cmd(),
		pruning.Cmd(newApp, orbitapp.DefaultNodeHome),
		snapshot.Cmd(newApp),
	)

	server.AddCommandsWithStartCmdOptions(rootCmd, orbitapp.DefaultNodeHome, newApp, appExport, server.StartCmdOptions{
		AddFlags: func(*cobra.Command) {},
	})

	rootCmd.AddCommand(
		server.StatusCommand(),
		genesisCommand(txConfig, basicManager),
		queryCommand(),
		txCommand(),
		keys.Commands(),
	)
}

func genesisCommand(txConfig client.TxConfig, basicManager module.BasicManager) *cobra.Command {
	return genutilcli.Commands(txConfig, basicManager, orbitapp.DefaultNodeHome)
}

func queryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        "query",
		Aliases:                    []string{"q"},
		Short:                      "Querying subcommands",
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(
		rpc.WaitTxCmd(),
		server.QueryBlockCmd(),
		authcmd.QueryTxsByEventsCmd(),
		server.QueryBlocksCmd(),
		authcmd.QueryTxCmd(),
		server.QueryBlockResultsCmd(),
	)
	return cmd
}

func txCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        "tx",
		Short:                      "Transactions subcommands",
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(
		authcmd.GetSignCommand(),
		authcmd.GetSignBatchCommand(),
		authcmd.GetMultiSignCommand(),
		authcmd.GetMultiSignBatchCmd(),
		authcmd.GetValidateSignaturesCommand(),
		authcmd.GetBroadcastCommand(),
		authcmd.GetEncodeCommand(),
		authcmd.GetDecodeCommand(),
		authcmd.GetSimulateCmd(),
	)
	return cmd
}

func newApp(logger log.Logger, db dbm.DB, appOptions servertypes.AppOptions) servertypes.Application {
	baseAppOptions := server.DefaultBaseappOptions(appOptions)
	return orbitapp.NewApp(logger, db, true, appOptions, baseAppOptions...)
}

func appExport(
	logger log.Logger,
	db dbm.DB,
	height int64,
	forZeroHeight bool,
	_ []string,
	appOptions servertypes.AppOptions,
	modulesToExport []string,
) (servertypes.ExportedApp, error) {
	viperAppOptions, ok := appOptions.(*viper.Viper)
	if !ok {
		return servertypes.ExportedApp{}, errors.New("app options are not backed by Viper")
	}
	viperAppOptions.Set(server.FlagInvCheckPeriod, 1)

	var chainApp *orbitapp.App
	if height != -1 {
		chainApp = orbitapp.NewApp(logger, db, false, appOptions)
		if err := chainApp.LoadHeight(height); err != nil {
			return servertypes.ExportedApp{}, fmt.Errorf("load application height %d: %w", height, err)
		}
	} else {
		chainApp = orbitapp.NewApp(logger, db, true, appOptions)
	}
	return chainApp.ExportAppStateAndValidators(forZeroHeight, nil, modulesToExport)
}
