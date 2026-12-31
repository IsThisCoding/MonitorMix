package mixer

import (
	"fmt"
	"net"
)

type Client struct {
	Conn  *net.UDPConn
	Mixer *net.UDPAddr
}

// initializes a connection to a mixer
// addr should be in the format <url>:<port>
func NewClient(addr string) (*Client, error) {
	mixer, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("error resolving")
	}
	conn, err := net.DialUDP("udp", nil, mixer)
	if err != nil {
		return nil, fmt.Errorf("error dialing")
	}
	return &Client{Conn: conn, Mixer: mixer}, nil
}
