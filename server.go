/*****************************************************************************
 * server.go
 * Name: Mutemwa Masheke, Zohra Boumhaout, Keyshawn Felton
 * NetId: mmasheke, zb1949, kefelton
 *****************************************************************************/

package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

const RECV_BUFFER_SIZE = 2048

/* TODO: server()
 * Open socket and wait for client to connect
 * Print received message to stdout
 */
func server(server_port string) {
	socket, socketErr := net.Listen("tcp", ("127.0.0.1" + ":" + server_port))
	
	if socketErr != nil {
		// handle error
	}
	
	for {
		for {
			conn, connErr := socket.Accept()
			f := bufio.NewWriter(os.Stdout)

			if connErr != nil {
				// handle error
			}

			for {
				msgBytes := make([]byte, RECV_BUFFER_SIZE)
				byteNum, msgErr := bufio.NewReader(conn).Read(msgBytes)
				msg := string(msgBytes[:byteNum])
				// fmt.Println(msg)
				if msgErr != nil {
					if len(msgBytes) != 0 {
						f.WriteString(msg)
						f.Flush()
						break
					} else if (msgErr == io.EOF || msgErr != io.ErrUnexpectedEOF) {
						fmt.Fprintln(os.Stderr, msgErr)
						break
					} else {
						fmt.Fprintln(os.Stderr, msgErr)
						break
					}
				} else {
					f.WriteString(msg)
					f.Flush()
				}
			}
			conn.Close()
		}
		socket.Close()
	}
}


// Main parses command-line arguments and calls server function
func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: ./server [server port]")
	}
	server_port := os.Args[1]
	server(server_port)
}
