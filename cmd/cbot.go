/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/cobra"
	tele "gopkg.in/telebot.v4"
)

var teleToken = os.Getenv("TOKEN")

// cbotCmd represents the cbot command
var cbotCmd = &cobra.Command{
	Use:     "cbot",
	Aliases: []string{"start"},
	Short:   "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {

		fmt.Println("Cinema bot is up&running.", appVersion)

		cinemaBot, err := tele.NewBot(tele.Settings{
			URL:    "",
			Token:  teleToken,
			Poller: &tele.LongPoller{Timeout: 10 * time.Second},
		})

		if err != nil {
			log.Fatal("Please check TOKEN env variable. %s", err)
			return
		}

		cinemaBot.Handle(tele.OnText, func(m tele.Context) error {
			log.Print(m.Message().Payload, m.Text())
			payload := m.Message().Payload

			switch payload {
			case "hello":
				err = m.Send(fmt.Sprintf("Welcome to the CinemaBot, version %s\nWhat would you like to watch today?", appVersion))
			case "drama":
				err = m.Send("Well, you could watch my commit history..")
			}
			return err
		})

		cinemaBot.Start()
	},
}

func init() {
	rootCmd.AddCommand(cbotCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// cbotCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// cbotCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
