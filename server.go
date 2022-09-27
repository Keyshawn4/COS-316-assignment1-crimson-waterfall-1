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
			writer := bufio.NewWriter(os.Stdout)
			reader := bufio.NewReader(conn)

			if connErr != nil {
				// handle error
			}

			for {
				msgBytes := make([]byte, RECV_BUFFER_SIZE)
				byteNum, msgErr := reader.Read(msgBytes)
				msg := string(msgBytes[:byteNum])
				if msgErr != nil {
					if byteNum > 0 {
						writer.WriteString(msg)
						writer.Flush()
						break
					} else if (msgErr == io.EOF || msgErr != io.ErrUnexpectedEOF) {
						writer.WriteString(msg)
						writer.Flush()
						break
					} else {
						fmt.Fprintln(os.Stderr, msgErr)
						break
					}
				} else {
					writer.WriteString(msg)
					writer.Flush()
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
