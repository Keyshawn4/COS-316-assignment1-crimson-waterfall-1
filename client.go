/*****************************************************************************
 * client.go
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

const SEND_BUFFER_SIZE = 2048

/* TODO: client()
 * Open socket and send message from stdin.
 */
func client(server_ip string, server_port string) {
	for {
		conn, connErr := net.Dial("tcp", (server_ip + ":" + server_port))
		if connErr != nil {
			fmt.Fprintln(os.Stderr, connErr)
			break
		}
		for {
			reader := bufio.NewReader(os.Stdin)
			buf := make([]byte, 0, SEND_BUFFER_SIZE)
			// CITATION: Lines 36 to 49 were inpired by 
			// https://stackoverflow.com/questions/52696921/reading-bytes-into-go-buffer-with-a-fixed-stride-size
			for {
				byteNum, readErr := io.ReadFull(reader, buf[:cap(buf)])
				buf = buf[:byteNum]
				if readErr != nil {
					//fmt.Println(readErr)
					if len(buf) != 0 {
						fmt.Println("1")
						conn.Write(buf)
						break
					} else if (readErr == io.EOF || readErr != io.ErrUnexpectedEOF) {
						fmt.Println("2")
						conn.Write(buf)
						break
					} else {
						fmt.Println("3")
						fmt.Println(os.Stderr, readErr)
						break
					}
				} else { // send the message to server
					fmt.Println("4")
					conn.Write(buf)
				}
			}
			conn.Close()
			os.Exit(0)
		}
	}
}

// Main parses command-line arguments and calls client function
func main() {
	if len(os.Args) != 3 {
		log.Fatal("Usage: ./client [server IP] [server port] < [message file]")
	}
	server_ip := os.Args[1]
	server_port := os.Args[2]
	client(server_ip, server_port)
}
