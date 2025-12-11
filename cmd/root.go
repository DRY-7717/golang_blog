package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configFile string

var rootCmd = &cobra.Command{
	Use:   "core-api",
	Short: "this api for compro",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Run(startCmd, nil)
	},
}



func Execute(){
	cobra.CheckErr(rootCmd.Execute())
}


func init() {
	cobra.OnInitialize(InitConfig)

	// ini itu bikin flag kaya di terminal gitu biasanya kaya golang --help nanti ada optionnya, nah ini script dibawah itu optionnya ketika ketik myapp --config nanti muncul penjelasan dari flag --config ini.

	// disini &cfgFile itu adalah variable yang akan diisi oleh flag --config, jadi ketika kita ketik core-api --config prod.env nanti cfgFile akan berisi prod.env

	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "config file is default (.env)")

	// flag ini hanya berlaku di core-api saja, jadi ketika kita ketik core-api --toggle itu akan muncul help message untuk toggle
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func InitConfig() {
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		viper.SetConfigFile(".env")
	}

	viper.AutomaticEnv()

	err := viper.ReadInConfig()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
