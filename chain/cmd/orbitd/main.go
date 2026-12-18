package main

import (
	"fmt"
	"os"

	clientv2helpers "cosmossdk.io/client/v2/helpers"
	"github.com/cosmos/cosmos-sdk/server/cmd"

	orbitapp "github.com/Rishidev-20thcenturey/Undecided-Cryptocurrency-/chain/app"
	rootcmd "github.com/Rishidev-20thcenturey/Undecided-Cryptocurrency-/chain/cmd/orbitd"
)

func main() {
	rootCmd := rootcmd.NewRootCmd()
	if err := cmd.Execute(rootCmd, clientv2helpers.EnvPrefix, orbitapp.DefaultNodeHome); err != nil {
		fmt.Fprintln(rootCmd.OutOrStderr(), err)
		os.Exit(1)
	}
}
