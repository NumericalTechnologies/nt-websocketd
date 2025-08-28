// Inspired by https://github.com/joewalnes/websocketd

package websocketd

import (
	"net"

	"github.com/NumericalTechnologies/nt-websocketd/ntlog"
	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

type WebsocketEndpoint struct {
	conn            *net.Conn
	output          chan []byte
	terminatesignal chan struct{}
	opcode          ws.OpCode
}

func NewWebsocketEndpoint(conn *net.Conn, isBinary bool) *WebsocketEndpoint {
	var opCode ws.OpCode
	if isBinary {
		opCode = ws.OpBinary
	} else {
		opCode = ws.OpText
	}
	return &WebsocketEndpoint{
		conn:            conn,
		output:          make(chan []byte),
		opcode:          opCode,
		terminatesignal: make(chan struct{}),
	}
}

func (we *WebsocketEndpoint) StartReading() {
	go we.readFrames()
}

func (we *WebsocketEndpoint) Terminate() {
	ntlog.LogDebugf("Closing websocket connection")
}

func (we *WebsocketEndpoint) Output() <-chan []byte {
	return we.output
}

func (we *WebsocketEndpoint) Send(msg []byte) bool {
	ntlog.LogTracef("Sending ws: %s", msg)
	err := wsutil.WriteServerMessage(*we.conn, we.opcode, msg)
	if err != nil {
		ntlog.LogError("Error writing websocket message", err)
		return false
	}
	return true
}

func (we *WebsocketEndpoint) TerminateSignal() <-chan struct{} {
	return we.terminatesignal
}

func (we *WebsocketEndpoint) readFrames() {
	for {
		buf, op, err := wsutil.ReadClientData(*we.conn)
		if err != nil {
			// handle error
			ntlog.LogError("Error reading websocket frame", err)
			break
		}
		if op != we.opcode {
			ntlog.LogDebug("Received message of unexpected type.")
		}
		switch op {
		case ws.OpText:
			we.output <- append(buf, '\n')
		case ws.OpBinary:
			we.output <- buf
		default:
			ntlog.LogDebugf("Received message of unexpected type: %v", op)
		}
	}
	we.terminatesignal <- struct{}{}
}
