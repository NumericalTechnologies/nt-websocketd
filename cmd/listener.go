package cmd

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"sync"
	"syscall"

	"github.com/NumericalTechnologies/nt-websocketd/ntlog"
	"github.com/NumericalTechnologies/nt-websocketd/websocketd"
)

const (
	uintSize = 32 << (^uint(0) >> 32 & 1) // 32 or 64
	maxInt   = 1<<(uintSize-1) - 1        // 1<<31 - 1 or 1<<63 - 1
)

var exePath string

func startListener() {
	ntlog.LogDebugf("Run Mode: %v", config.RunMode)
	ntlog.LogDebugf("Host Address: %v", config.Address)
	ntlog.LogDebugf("Host Port: %v", config.Port)

	for i, processConf := range config.ProcessConfigs {
		ntlog.LogDebugf("Process[%d]-UriPattern: %v", i, processConf.UriPattern)
		ntlog.LogDebugf("Process[%d]-Command: %v", i, processConf.Command)
		ntlog.LogDebugf("Process[%d]-Args: %v", i, processConf.Args)
		ntlog.LogDebugf("Process[%d]-ExtraArgs: %v", i, processConf.ExtraArgs)
		ntlog.LogDebugf("Process[%d]-Env: %v", i, processConf.Env)
		ntlog.LogDebugf("Process[%d]-BinaryMode: %v", i, processConf.Binary)
		ntlog.LogDebugf("Process[%d]-Handle StdErr: %v", i, processConf.CaptureStdErr)
		ntlog.LogDebugf("Process[%d]-Handle StdErr as JSON: %v", i, processConf.StdErrJson)
		ntlog.LogDebugf("Process[%d]-CloseMs: %v", i, processConf.CloseMs)
		ntlog.LogDebugf("Process[%d]-InitialInputs: %v", i, processConf.InitialInputs)
		ntlog.LogDebugf("Process[%d]-CloseInputs: %v", i, processConf.CloseInputs)
	}

	ntlog.LogInfof("Start listener")
	ctx, cancel := context.WithCancel(context.Background())

	// ignore SIGCHLD to prevent zombie process
	signal.Ignore(syscall.SIGCHLD)

	// start the listener
	if l, err := net.Listen("tcp", fmt.Sprintf("%s:%d", config.Address, config.Port)); err != nil {
		ntlog.LogFatal("Failed to start listener", err)
		cancel()
		return
	} else {
		ntlog.LogDebugf("Listener started %s:%d", config.Address, config.Port)
		defer l.Close()

		// chan-error
		ec := make(chan error)
		// chan-signal
		sc := make(chan os.Signal, 1)
		// chan-close
		cc := make(chan struct{})
		signal.Notify(sc, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)
		// start loop
		wg := sync.WaitGroup{}
		go servListener(ctx, &wg, l, ec, cc)

		select {
		// wait for close or signal
		case s := <-sc:
			ntlog.LogInfof("Signal caught %v", s)
		case err := <-ec:
			ntlog.LogFatal("Listener closed unexpectedly", err)
			close(ec)
			close(cc)
		case <-cc:
			ntlog.LogInfof("Finished processing single request")
			// close(ec)
			close(cc)
		}

		ntlog.LogDebugf("Stop listener")
		cancel()
		wg.Wait()
		return
	}
}

func servListener(ctx context.Context, wg *sync.WaitGroup, l net.Listener, ec chan<- error, cc chan struct{}) {
	sid := 1
	for {
		ntlog.LogDebugf("Waiting for new connection")
		// accept connection
		if conn, err := l.Accept(); err != nil {
			ntlog.LogFatal("Failed to accept connection", err)
			ec <- err
			break
		} else {
			ntlog.LogDebugf("New connection accepted")
			// handle connection
			switch config.RunMode {
			case websocketd.ConcurrentMode:
				forkChild(conn, sid)
				if sid < maxInt {
					sid++
				} else {
					sid = 1
				}
			case websocketd.MultithreadedMode:
				ntlog.LogTrace("wg.Add(1)")
				wg.Add(1)
				go func() {
					ec := make(chan error)
					go HandleRequest(ctx, wg, conn, ec, 0)
					// wait for close
					<-ec
					close(ec)
				}()
			case websocketd.RunOnceMode:
				ntlog.LogTrace("wg.Add(1)")
				wg.Add(1)
				ec := make(chan error)
				go HandleRequest(ctx, wg, conn, ec, 0)
				// wait for close
				<-ec
				close(ec)
				cc <- struct{}{}
				return
			}
		}
	}
}

func forkChild(conn net.Conn, sid int) {
	defer conn.Close()
	// obtain fd
	if f, err := conn.(*net.TCPConn).File(); err != nil {
		ntlog.LogFatal("Failed to obtain file descriptor", err)
		return
	} else {
		// fork a new process
		defer f.Close()

		var args []string
		args = append(args, "session", "-s", strconv.Itoa(sid))
		if cfgFile != "" {
			args = append(args, "--config", cfgFile)
		}

		ntlog.LogDebug("Forking child process")
		ntlog.LogTracef("%v %v", exePath, args)

		// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
		cmd := exec.Command(exePath, args...)

		cmd.Dir, _ = os.Getwd()
		cmd.Env = os.Environ()
		cmd.Stdout = ntlog.Writer
		cmd.Stderr = os.Stderr
		cmd.ExtraFiles = []*os.File{f}
		cmd.SysProcAttr = &syscall.SysProcAttr{
			Setpgid: true,
		}
		if err := cmd.Start(); err != nil {
			return
		}
		ntlog.LogDebugf("New session started sid=%d with pid=%d", sid, cmd.Process.Pid)
		return
	}
}
