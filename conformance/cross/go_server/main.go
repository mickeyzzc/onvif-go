// Cross-library ONVIF server (P2): the real Go server on a fixed port with
// the shared conformance credentials, for foreign client halves.
//
//	go run ./conformance/cross/go_server <port>
package main

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/mickeyzzc/onvif-go/v2/server"
)

func main() {
	port := 18444
	if len(os.Args) > 1 {
		p, err := strconv.Atoi(os.Args[1])
		if err != nil {
			log.Fatal(err)
		}
		port = p
	}
	cfg := server.DefaultConfig()
	cfg.Host = "127.0.0.1"
	cfg.Port = port
	cfg.Username = "admin"
	cfg.Password = "conformance-password"
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("READY http://127.0.0.1:%d/onvif/device_service", port)
	if err := srv.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
}
