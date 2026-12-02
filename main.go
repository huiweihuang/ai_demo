package main

import (
	"fmt"

	scaffoldcmd "github.com/huiweihuang/go-scaffold-hw/cmd"
	_ "github.com/huiweihuang/ai_demo/cmd"
)

func main() {
	if err := scaffoldcmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
