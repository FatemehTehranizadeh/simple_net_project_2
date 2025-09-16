package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync"
)

func main() {
	ch1 := make(chan []byte)
	wg := sync.WaitGroup{}
	wg.Add(6)

	connection, err := net.Dial("tcp", "localhost:8070")
	if err != nil {
		log.Fatal("Error while connecting:", err)
	}

	go sendingMessage(connection, "First message\n", &wg)
	go receivingMessage(connection, ch1, &wg)
	fmt.Println("first data: ", string(<-ch1))
	// time.Sleep(time.Second)
	go sendingMessage(connection, "Second message\n", &wg)
	fmt.Println("second data: ", string(<-ch1))
	// time.Sleep(time.Second)
	go sendingMessage(connection, "Third message\n", &wg)
	fmt.Println("third data: ", string(<-ch1))
	// time.Sleep(time.Second)
	go sendingMessage(connection, "\n", &wg)

	go func() {
		wg.Wait()
		connection.Close()
	}()

}

func sendingMessage(conn net.Conn, msg string, wg *sync.WaitGroup) {
	defer wg.Done()
	_, err := conn.Write([]byte(msg))
	if err != nil {
		log.Fatal("Error while writing:", err)
	}
	// fmt.Println("Message has been sent successfully!")
}

func receivingMessage(conn net.Conn, ch chan []byte, wg *sync.WaitGroup) {
	defer wg.Done()
	allData := make([]byte, 4096)
	buff := make([]byte, 4096)
	for {
		_, err := conn.Read(buff)
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal("Error while reading data in client side:", err)
		}
		ch <- buff
		allData = append(allData, buff...)
		// fmt.Println("Received messages: ", string(allData))
	}
}
