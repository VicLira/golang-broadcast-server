package main

import "os"

func main() {
	if len(os.Args) < 2 {
		println("Use: broadcast-server start | broadcast-server connect")
		return
	}

	switch os.Args[1] {
	case "start":
		startServer()  // função definida em server.go
	case "connect":
		connectClient() // função definida em client.go
	default:
		println("Use: broadcast-server start | broadcast-server connect")
	}
}
