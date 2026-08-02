package main

import (
	"github.com/spf13/cobra"
	"hermes/cmd"
	"fmt"
)

func main()  {
	var rootCommand = &cobra.Command{}

	ideCmd, err := cmd.Commands()
	if(err != nil) {
		fmt.Println(err.Error())
	}
	
	rootCommand.AddCommand(ideCmd)
	rootCommand.Execute()
}