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

	var shortcutName string

	var commandName string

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


			if shortcutName != "" {
				for key, value := range shortcuts {
					if(key == strings.ToLower(shortcutName)){
						fmt.Printf("%s: %s\n", key, value)
						return
					}
				}

				fmt.Println("No shortcut with this name exists.")
				return
			}

			if commandName != "" {
				for key, value := range shortcuts {
					if(value == strings.ToLower(commandName)){
						fmt.Printf("%s: %s\n", key, value)
						return
					}
				}

				fmt.Println("No commands with this pattern were found.")
				return
			}

			for key, value := range shortcuts {
				fmt.Printf("%s: %s\n", key, value)
			}

			return

		},
	}

	//Criando flags --
	cmd.Flags().StringVarP(&ideName, "name", "n", "", "Name of the IDE")
	cmd.Flags().StringVarP(&shortcutName, "shortcut", "s", "", "Name of the Shortcut")
	cmd.Flags().StringVarP(&commandName, "command", "c", "", "Name of the Command")

	return cmd, nil
}