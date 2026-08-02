package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"slices"
	"strings"
	"hermes/data"
)

func Commands() (*cobra.Command, error) {

	var ideName string
	var lowerIdeName string

	jData, err := data.ReadData()
	if(err != nil) {
		fmt.Println(err.Error())
		return nil, err
	}

	ideNames := data.GetIdeNames(jData)

	//Criando Comandos
	var cmd = &cobra.Command{
		Use: "ide",
		Short: "Returns all IDE shortcuts",
		Run: func(cmd *cobra.Command, args []string) {
			if ideName == "" {
				fmt.Println("You must supply a IDE Name.")
				return
			}

			lowerIdeName = strings.ToLower(ideName)

			if !slices.Contains(ideNames, lowerIdeName) {
				fmt.Println("This IDE name does not exist. Please choose between this options " + strings.Join(ideNames, ", "))
				return
			}

			shortcuts := data.GetIdeShortcuts(lowerIdeName, jData)

			if shortcuts == nil {
				fmt.Println("No Shortcuts found for this IDE")
				return
			}

			for key, value := range shortcuts {
				fmt.Printf("%s: %s\n", key, value)
			}

		},
	}

	//Criando flags --
	cmd.Flags().StringVarP(&ideName, "name", "n", "", "Name of the IDE")

	return cmd, nil
}