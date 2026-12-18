package main

import (
	"fmt"
	"os"

	clientv2helpers "cosmossdk.io/client/v2/helpers"
	"github.com/cosmos/cosmos-sdk/server/cmd"

	orbitapp "github.com/Rishidev-20thcenturey/Undecided-Cryptocurrency-/chain/app"
)

func main() {
	rootCmd := NewRootCmd()
	if err := cmd.Execute(rootCmd, clientv2helpers.EnvPrefix, orbitapp.DefaultNodeHome); err != nil {
		fmt.Fprintln(rootCmd.OutOrStderr(), err)
		os.Exit(1)
	}
}
