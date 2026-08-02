package data

import (
	"encoding/json"
	"fmt"
	_ "embed"
)

//go:embed shortcuts.json
var content []byte

type JSONData struct {
	//"ide" : "vscode"
	IDE string `json:"ide"`
	//"search" : "Ctrl + Shift + F"
	Shortcuts []map[string]string `json:"shortcuts"`
}


func ReadData () ([]JSONData, error) {
	var j []JSONData
	err := json.Unmarshal(content, &j)
	
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	return j, nil
}

func GetIdeNames(data []JSONData) []string {
	names := make([]string, len(data))

	for i := range data {
		names[i] = data[i].IDE
	}

	return names
}

func GetIdeShortcuts(name string, data []JSONData) map[string]string {

	for i := range data {
		if name == data[i].IDE {
			for _, shortcuts := range data[i].Shortcuts {
				return shortcuts
			}
		}
	}

	return nil
	
}