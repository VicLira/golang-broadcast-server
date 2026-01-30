package main

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Servidor
// Armazena
// - lista de clientes conectados
// - mutex para proteger lista
// - canal de broadcast para enviar mensagens para todos
type Server struct {
	clients 	map[*Client]bool
	broadcast 	chan Message
	mutex		sync.Mutex
}

// Adicionar cliente
// Remove quando desconectar
func (s *Server) addClient(c *Client) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.clients[c] = true
}

// Remover cliente
func (s *Server) removeClient(c *Client) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if _, ok := s.clients[c]; ok {
		delete(s.clients, c)
		close(c.send)
	}
}

// Enviar mensagem para todos os clientes
func (s *Server) broadcastMessage(msg Message) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for client := range s.clients {
		select {
			case client.send <- fmt.Sprintf("%s: %s", msg.sender, msg.content):
				default:
					// Cliente bloqueado, remove
					delete(s.clients, client)
					close(client.send)
		}
	}
}

// start -> inicializa o servicor
func startServer() {
	// - Criar servidor
	// - Escutar porta
	// - Aceitar conexões
	// - Para cada conexão: criar Client, iniciar goroutines de read/write
	// - Loop de broadcast

	server := &Server{
		clients:	make(map[*Client]bool),
		broadcast:	make(chan Message),
	}

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true},
	}

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			fmt.Println("Erro ao conectar:", err)
			return
		}

		// Pergunta nome do client
		_, nameMsg, _ := conn.ReadMessage()
		client := &Client{
			conn: conn,
			send: make(chan string),
			name: string(nameMsg),
		}

		server.addClient(client)
		go client.writeOutput()
		go client.readInput(server)

		fmt.Println(client.name, "conectou")
	})

	// Goroutine para enviar broadcast
	go func() {
		for {
			msg := <-server.broadcast
			server.broadcastMessage(msg)
		}
	}()

	fmt.Println("Servidor WebSocket iniciado na porta 8080")
	http.ListenAndServe(":8080", nil)
}