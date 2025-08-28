// Inspired by https://github.com/joewalnes/websocketd

package websocketd

import "github.com/NumericalTechnologies/nt-websocketd/ntlog"

type Endpoint interface {
	StartReading()
	Terminate()
	Output() <-chan []byte
	Send([]byte) bool
	TerminateSignal() <-chan struct{}
}

func PipeEndpoints(e1, e2 Endpoint) {
	e1.StartReading()
	e2.StartReading()

	defer e1.Terminate()
	defer e2.Terminate()
	for {
		select {
		case data := <-e1.Output():
			if data == nil {
				continue
			}
			ntlog.LogTracef("Piping data from e1: %s", data)
			if !e2.Send(data) {
				return
			}
		case data := <-e2.Output():
			if data == nil {
				continue
			}
			ntlog.LogTracef("Piping data from e2: %s", data)
			if !e1.Send(data) {
				return
			}
		case <-e1.TerminateSignal():
			ntlog.LogDebugf("Terminating e1")
			return
		case <-e2.TerminateSignal():
			ntlog.LogDebugf("Terminating e2")
			return
		}
	}
}
