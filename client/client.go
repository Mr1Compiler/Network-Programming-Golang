package main

import (
	"fmt"
	"net"
	"os"
)

const (
    HOST = "localhost"
    PORT = "6000"
    TYPE = "tcp"
)

func main() {
	conn, err := net.Dial(TYPE, HOST+":"+PORT)
	if err != nil {
		fmt.Println("Error connecting:", err.Error())
		os.Exit(1)
	}

	defer conn.Close()
	message := "Hello from where u are!"
	_ , err = conn.Write([]byte(message))
	if err != nil {
		fmt.Println("Error sending:", err.Error())
		return
	}

	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading response:", err.Error())
		return
	}

	fmt.Printf("Server Response: %s\n", string(buffer[:n]))
}
