package main

import (
	"log"

	"github.com/Moksh-10/distributed-file-storage/p2p"
)

func main () {
	tcpOpts := p2p.TCPTransportOpts{
		ListenAddr: ":3000",
		Decoder: p2p.DefaultDeocder{},
		HandshakeFunc: p2p.NoOpHandshakeFunc,
	}
	tr := p2p.NewTCPTransport(tcpOpts)

	if err := tr.ListenAndAccept(); err != nil {
		log.Fatal(err)
	}

	select {}
}