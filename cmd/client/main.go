package main

import (
	"fmt"
	"os"
	"os/signal"

	"github.com/bootdotdev/learn-pub-sub-starter/internal/gamelogic"
	"github.com/bootdotdev/learn-pub-sub-starter/internal/pubsub"
	"github.com/bootdotdev/learn-pub-sub-starter/internal/routing"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	fmt.Println("Starting Peril client...")
	connStr := "amqp://guest:guest@localhost:5672/"
	conn, err := amqp.Dial(connStr)
	if err != nil {
		fmt.Println("Failed to connect to RabbitMQ:", err)
		return
	}
	defer conn.Close()
	username, err := gamelogic.ClientWelcome()
	if err != nil {
		fmt.Println("Error during client welcome:", err)
		return
	}
	pauseUsername := routing.PauseKey + "." + username
	ch, _, err := pubsub.DeclareAndBind(conn, routing.ExchangePerilDirect, pauseUsername, routing.PauseKey, "transient")
	if err != nil {
		fmt.Println("Failed to declare and bind queue:", err)
		return
	}
	defer ch.Close()
	gameState := gamelogic.NewGameState(username)
OuterLoop:
	for {
		input := gamelogic.GetInput()
		if len(input) == 0 {
			continue
		}

		switch input[0] {
		case "spawn":
			gameState.CommandSpawn(input)
		case "move":
			_, err := gameState.CommandMove(input)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Move commend executed successfully.")
		case "status":
			gameState.CommandStatus()
		case "help":
			gamelogic.PrintClientHelp()
		case "spam":
			fmt.Println("Spamming not allowed yet!")
		case "quit":
			gamelogic.PrintQuit()
			break OuterLoop
		default:
			fmt.Println("Unknown command. Type 'spawn', 'move', 'status', 'help', or 'quit'.")
			continue
		}
	}

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt)
	<-signalCh
	fmt.Println("Interrupt signal received. Shutting down...")
}
