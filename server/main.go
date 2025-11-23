package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func handler(w http.ResponseWriter, r *http.Request) {
	///upgrade the incomming request to a websocket connection
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Could not upgrade connection", http.StatusInternalServerError)
		return
	}
	defer conn.Close()
	//want to keep reading connection
	for {
		messagetype, message, err := conn.ReadMessage()
		if err != nil {
			http.Error(w, "Error reading message", http.StatusInternalServerError)
			return
		}

		fmt.Printf("Received message: %s\n", message)
		//send a response back to the client
		res := fmt.Sprint("Received: ", string(message), time.Now().Format("15:04"))

		err = conn.WriteMessage(messagetype, []byte(res))
		if err != nil {
			fmt.Printf("Error writing message: %s\n", err.Error())
			return
		}
	}

}

func main() {

	http.HandleFunc("GET /stock", handler)

	fmt.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Error starting server: %s\n", err.Error())
	}

	//////////////-----------------> this is the new one

}
