package main

import (
	"github.com/isthiscoding/monitormix/internal/mixer"
	"github.com/isthiscoding/monitormix/internal/osc"
)

func main() {
	addr := "127.0.0.1:10023"
	client, _ := mixer.NewClient(addr)
	client.Conn.Write([]byte(osc.XinfoMsg))
}
