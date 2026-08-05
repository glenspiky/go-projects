package main

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Upgrade htttp tp ws
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clients = make(map[*websocket.Conn]bool) //connected clients
var broadcast = make(chan []byte)            // breadcast channel
var mutex = &sync.Mutex{}                    //protect client map

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)

	if err != nil {
		fmt.Println("Error upgrading:", err)
		return
	}
	defer conn.Close()

	mutex.Lock()
	clients[conn] = true
	mutex.Unlock()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			mutex.Lock()
			delete(clients, conn)
			mutex.Unlock()
			break
		}
		broadcast <- message
	}
	go handleConnection(conn)

}

func handleMessages() {
	for {
		// Grab the next message from the broadcast channel
		message := <-broadcast

		// send the message to all connected clients
		mutex.Lock()
		for client := range clients {
			err := client.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				client.Close()
				delete(clients, client)
			}
		}
		mutex.Unlock()
	}
}

func handleConnection(conn *websocket.Conn) {
	// listen for incoming messages
	for {
		// Read messcage from client
		_, message, err := conn.ReadMessage()

		if err != nil {
			fmt.Println("error reading the nmessage", err)
			break
		}
		fmt.Printf("Recived: %s\n", message)

		// Echo the message back to the user
		if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
			fmt.Println("Error writting messages", err)
			break
		}

	}

}

func main() {
	http.HandleFunc("/ws", wsHandler)
	http.HandleFunc("/", homeHandler)

	go handleMessages()

	fmt.Println("Websocket server started on :8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Error starting server: ", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}
