package cmd

import (
	"context"
	"net"
	"os"
	"os/signal"
	"sync"

	"github.com/NumericalTechnologies/nt-websocketd/ntlog"
)

var sid int

func discardSignals(sig ...os.Signal) {
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, sig...)
	go func() {
		for {
			<-sc
		}
	}()
}

func servSessionHandler(sc chan os.Signal) {
	ntlog.LogInfof("Start serving")

	ctx, cancel := context.WithCancel(context.Background())

	// obtain connection
	if conn, err := net.FileConn(os.NewFile(3, "connection")); err != nil {
		ntlog.LogFatalf("Failed to obtain connection")
		cancel()
		return
	} else {
		defer conn.Close()
		ntlog.LogInfof("Connection obtained")

		// chan-close
		ec := make(chan error)

		wg := sync.WaitGroup{}
		ntlog.LogTrace("wg.Add(1)")
		wg.Add(1)

		go HandleRequest(ctx, &wg, conn, ec, sid)

		select {
		// wait for close or signal
		case s := <-sc:
			ntlog.LogInfof("Received signal %s", s.String())
		case err := <-ec:
			if err == nil {
				ntlog.LogInfof("Connection closed")
			} else {
				ntlog.LogError("Connection closed unexpectedly", err)
			}
			// don't expect any new error
			close(ec)
		}

		cancel()

		wg.Wait()
		ntlog.LogInfof("Child process terminating")

		return
	}
}
