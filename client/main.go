package main

import (
	"bufio"
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/gorilla/websocket"
)

type Message struct {
	MessageType int
	Data        []byte
}

func main() {
	u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/stock"}
	println("Connecting to", u.String())
	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		println("Dial error:", err.Error())
		return
	}
	defer c.Close()

	// channels for handling messages

	send := make(chan Message)
	done := make(chan struct{})

	//goroutines for reading messages
	go func() {
		defer close(done)
		for {
			_, Message, err := c.ReadMessage()
			if err != nil {
				fmt.Println("read:", err)
			}
			fmt.Printf(" %s\n", Message)

		}
	}()

	go func() {
		for {
			select {
			case msg := <-send:
				///write to th websocket
				err := c.WriteMessage(msg.MessageType, msg.Data)
				if err != nil {
					fmt.Println("write:", err)
					return
				}
			case <-done:
				return

			}

		}
	}()
	//read the input from the terminal and sent it to the websocket
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("type something...")
	for scanner.Scan() {
		text := scanner.Text()
		send <- Message{websocket.TextMessage, []byte(text)}
	}

	if err := scanner.Err(); err != nil {
		log.Println("scanner err:", err)
	}

	// w, _, err := websocket.DefaultDialer.Dial("wss://ws.finnhub.io?token=d4h4nh1r01qgvvc633pgd4h4nh1r01qgvvc633q0", nil)
	// if err != nil {
	// 	panic(err)
	// }
	// defer w.Close()

	// symbols := []string{"AAPL", "AMZN", "BINANCE:BTCUSDT", "IC MARKETS:1"}
	// for _, s := range symbols {
	// 	msg, _ := json.Marshal(map[string]interface{}{"type": "subscribe", "symbol": s})
	// 	w.WriteMessage(websocket.TextMessage, msg)
	// }

	// var msg interface{}
	// for {
	// 	err := w.ReadJSON(&msg)
	// 	if err != nil {
	// 		panic(err)
	// 	}
	// 	fmt.Println("Message from server ", msg)
	// }

}
