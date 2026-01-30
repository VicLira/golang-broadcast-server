package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/gorilla/websocket"
)

// Cliente conectado
// Deve armazenar:
// - conexão (WS)
// - nome de usuário
// - canal para enviar mensagens
type Client struct {
	conn 		*websocket.Conn
	send chan 	string
	name 		string
}

// Ler mensagens do cliente
func (c *Client) readInput(s *Server) {
	defer func() {
		s.removeClient(c)
		c.conn.Close()
	}()

	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		s.broadcast <- Message{sender: c.name, content: string(msg)}
	}
}

// Enviar mensagens para cliente
func (c *Client) writeOutput() {
	// Loop pegando mensagens do canal do cliente
	// Escreve na conexão
	for msg := range c.send {
		c.conn.WriteMessage(websocket.TextMessage, []byte(msg))
	}
}

// connect -> inicializa cliente
func connectClient() {
	// - Conectar ao servidor
	// - Perguntar nome
	// - Inciar goroutine para ler as mensagens do servidor e mostrar no terminal
	// - Loop para digitar mensagens e enviar ao servidor
	fmt.Print("Digite seu nome: ")
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	name = name[:len(name)-1]

	url := "ws://localhost:8080/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		fmt.Println("Erro ao conectar ao servidor:", err)
		return
	}

	// Envia o nome para o servidor
	conn.WriteMessage(websocket.TextMessage, []byte(name))

	// Goroutine para ler mensagens do servidor
	go func() {
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				fmt.Println("Servidor desconectado")
				os.Exit(0)
			}
			// Apaga a linha atual do usuário
			fmt.Print("\r")                		// volta para o começo da linha
			fmt.Print("                    ") 	// sobrescreve com espaços
			fmt.Print("\r")                		// volta de novo

			fmt.Println(string(msg))       		// mostra a mensagem recebida
			fmt.Print("[MENSAGEM]: ")     		// reimprime o prompt
		}
	}()

	// Loop para digitar mensagens
	for {
		fmt.Print("[MENSAGEM]: ")
		text, _ := reader.ReadString('\n')
		text = text[:len(text)-1]
		if text == "/quit" {
			conn.Close()
			break
		}
		conn.WriteMessage(websocket.TextMessage, []byte(text))
	}
}