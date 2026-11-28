// Misbehave is a plugin that breaks the protocol on purpose, as the env
// var MISBEHAVE says: crash, hang, garbage, oversized, push.
package main

import (
	"encoding/binary"
	"os"
	"time"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

func main() {
	mode := os.Getenv("MISBEHAVE")
	for {
		var req protocol.Request
		if err := protocol.ReadFrame(os.Stdin, &req); err != nil {
			return
		}
		resp := protocol.Response{Sequence: req.Sequence}
		if _, ok := req.Message.(protocol.Handshake); !ok {
			switch mode {
			case "crash":
				os.Exit(3)
			case "hang":
				time.Sleep(time.Hour)
			case "garbage":
				_, _ = os.Stdout.Write([]byte("this is not a frame at all"))
				time.Sleep(time.Hour)
			case "oversized":
				var size [4]byte
				binary.LittleEndian.PutUint32(size[:], protocol.MaxFrameBytes+1)
				_, _ = os.Stdout.Write(size[:])
				time.Sleep(time.Hour)
			case "push":
				_ = protocol.WriteFrame(os.Stdout, protocol.Response{Sequence: 0})
			}
		}
		if err := protocol.WriteFrame(os.Stdout, resp); err != nil {
			return
		}
	}
}
