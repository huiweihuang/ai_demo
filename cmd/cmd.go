package cmd

import (
	"fmt"

	scaffold "github.com/huiweihuang/go-scaffold-hw"
	scaffoldcmd "github.com/huiweihuang/go-scaffold-hw/cmd"
	"github.com/huiweihuang/ai_demo/config"
	"github.com/spf13/cobra"
)

func init() {
	registerHTTPCMD()
}

func RegisterCMD(cmd *cobra.Command) {
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if err := scaffold.ConfigRun(config.Conf, config.GroupID, config.DataID); err != nil {
			return fmt.Errorf("config run: %w", err)
		}
		config.ApplyEnvOverrides(config.Conf)
		return nil
	}
	scaffoldcmd.Register(cmd)
}
