package cmd

import (
	"fmt"
	"strings"

	"github.com/shunya001/infra-doc/internal/generator"
	"github.com/spf13/cobra"
)

var inventoryCmd = &cobra.Command{
	Use: "inventory",


	Run: func(cmd *cobra.Command, args []string) {
		files, err := generator.FindJSONFiles(
			"output",
		)

		if err != nil {
			panic(err)
		}

		var rows strings.Builder

		for _, file := range files {
			data, err := generator.ReadJSON(
				file,
			)

			if err != nil {
				continue
			}

			rows.WriteString(
    			fmt.Sprintf(
        			"| %s | %s | %s | %s | %s | %s |\n",
        				data.Hostname,
        				data.OS,
        				data.CPU,
        				data.Memory,
        				data.Disk,
        				data.IPAddress,
    				),
				)
		}

		inventoryData := generator.InventoryData{
			Rows: rows.String(),
		}

		err = generator.GenerateFile(
			"internal/template/server_inventory.tmpl",
			"output/server_inventory.md",
			inventoryData,
		)
		
		if err != nil {
			panic(err)
		}

		fmt.Println(
			"server_inventory.md generated",
		)
	},
}

func init() {
	rootCmd.AddCommand(inventoryCmd)
}