package cmd

import (
	"fmt"

	scaffold "github.com/huiweihuang/go-scaffold-hw"
	"github.com/huiweihuang/ai_demo/app"
	"github.com/huiweihuang/ai_demo/config"
	"github.com/spf13/cobra"
)

func registerHTTPCMD() {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "start ai_demo server",
		Run: func(cmd *cobra.Command, args []string) {
			if err := scaffold.Start(config.Conf.Server, app.Application{}); err != nil {
				fmt.Printf("start server: %v\n", err)
			}
		},
	}
	RegisterCMD(cmd)
}
