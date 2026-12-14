// Create a socket node for the rootless Docker fixtures without starting a listener.
package main

import (
	"log"
	"os"
	"syscall"
)

func main() {
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		log.Fatal(err)
	}
	defer syscall.Close(fd)
	if err := syscall.Bind(fd, &syscall.SockaddrUnix{Name: os.Args[1]}); err != nil {
		log.Fatal(err)
	}
}
