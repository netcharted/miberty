//go:build ignore

// Test-only AXIS responder for the isolated Compose network.
package main

import (
	"log"
	"net"

	"github.com/gosnmp/gosnmp"
)

func main() {
	conn, err := net.ListenPacket("udp4", ":161")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	buf := make([]byte, 4096)
	codec := &gosnmp.GoSNMP{Version: gosnmp.Version2c, Community: "fixture-only"}
	log.Print("fixture ready")
	for {
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			log.Fatal(err)
		}
		p, err := codec.SnmpDecodePacket(buf[:n])
		if err != nil || p.PDUType != gosnmp.GetRequest || p.Community != codec.Community || len(p.Variables) != 6 {
			continue
		}
		p.PDUType = gosnmp.GetResponse
		for i, v := range []int{1, 1, 1, 35, 20, 43} {
			p.Variables[i].Type = gosnmp.Integer
			p.Variables[i].Value = v
		}
		raw, err := p.MarshalMsg()
		if err != nil {
			log.Fatal(err)
		}
		if _, err = conn.WriteTo(raw, addr); err != nil {
			log.Fatal(err)
		}
	}
}
