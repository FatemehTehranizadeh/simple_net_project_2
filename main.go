package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func main() {

	listener, err := net.Listen("tcp", "localhost:8070")
	if err != nil {
		log.Fatal("Error while listening:", err)
	}
	for {
		connection, err := listener.Accept()
		if err != nil {
			log.Fatal("Error while connecting:", err)
		}
		fmt.Println("Connection is accepted.")
		go handleConnection(connection)
		defer connection.Close()
		defer listener.Close()
	}

}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	buff := make([]byte, 4096)
	allData := make([]byte, 4096)
	for {
		_, err := conn.Read(buff)
		fmt.Println("Received data from client is: ", string(buff))
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal("Error while reading in server side:", err)
		}
		fmt.Println("Received data from client is: ", string(buff))
		allData = append(allData, buff...)
		conn.Write(buff)
		// fmt.Println("All messages transferred in the connection: ", string(allData))

	}

}
