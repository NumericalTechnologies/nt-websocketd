// Inspired by https://github.com/joewalnes/websocketd

package websocketd

import (
	"bufio"
	"encoding/json"
	"io"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/NumericalTechnologies/nt-websocketd/ntlog"
	"github.com/rs/zerolog"
)

type ProcessEndPoint struct {
	process         *LaunchedProcess
	output          chan []byte
	terminatesignal chan struct{}
	closeInput      []string
	closetime       time.Duration
	isbinary        bool
	capturestderr   bool
	stderrjson      bool
}

var newlineChar byte = '\n'

func NewProcessEndPoint(process *LaunchedProcess, isBinary, capturestderr, stderrjson bool, closeInputs []string) *ProcessEndPoint {
	return &ProcessEndPoint{
		process:         process,
		output:          make(chan []byte),
		isbinary:        isBinary,
		capturestderr:   capturestderr,
		stderrjson:      stderrjson,
		terminatesignal: make(chan struct{}),
		closeInput:      closeInputs,
	}
}

func (pe *ProcessEndPoint) StartReading() {
	if pe.capturestderr {
		go pe.logStderr()
	}

	if pe.isbinary {
		go pe.processBinOut()
	} else {
		go pe.processTxtOut()
	}
}

func (pe *ProcessEndPoint) Terminate() {
	for _, input := range pe.closeInput {
		pe.Send([]byte(input))
	}
	terminated := make(chan struct{})
	go func() {
		err := pe.process.cmd.Wait()
		if err != nil {
			ntlog.LogDebugf("Process %d terminated with error: %s", pe.process.cmd.Process.Pid, err)
		}
		terminated <- struct{}{}
	}()

	pe.process.stdin.Close()

	select {
	case <-terminated:
		ntlog.LogDebugf("Process %d terminated after stdin was closed", pe.process.cmd.Process.Pid)
		return
	case <-time.After(100*time.Millisecond + pe.closetime):
	}

	err := pe.process.cmd.Process.Signal(syscall.SIGINT)
	if err != nil {
		ntlog.LogDebugf("SIGINT unsuccessful to %d: %s", pe.process.cmd.Process.Pid, err)
	}

	select {
	case <-terminated:
		ntlog.LogDebugf("Process %d terminated after SIGINT", pe.process.cmd.Process.Pid)
		return
	case <-time.After(250*time.Millisecond + pe.closetime):
	}

	err = pe.process.cmd.Process.Signal(syscall.SIGTERM)
	if err != nil {
		ntlog.LogDebugf("SIGTERM unsuccessful to %d: %s", pe.process.cmd.Process.Pid, err)
	}

	select {
	case <-terminated:
		ntlog.LogDebugf("Process %d terminated after SIGTERM", pe.process.cmd.Process.Pid)
		return
	case <-time.After(500*time.Millisecond + pe.closetime):
	}

	err = pe.process.cmd.Process.Kill()
	if err != nil {
		ntlog.LogDebugf("SIGKILL unsuccessful to %d: %s", pe.process.cmd.Process.Pid, err)
	}

	select {
	case <-terminated:
		ntlog.LogDebugf("Process %d terminated after SIGKILL", pe.process.cmd.Process.Pid)
		return
	case <-time.After(1000*time.Millisecond + pe.closetime):
	}

	ntlog.LogErrorf("Process %d failed to terminate", pe.process.cmd.Process.Pid)
}

func (pe *ProcessEndPoint) Output() <-chan []byte {
	return pe.output
}

func (pe *ProcessEndPoint) Send(data []byte) bool {
	ntlog.LogTracef("Sending process: %s", data)
	_, err := pe.process.stdin.Write(data)
	return err == nil
}

func (pe *ProcessEndPoint) TerminateSignal() <-chan struct{} {
	return pe.terminatesignal
}

func (pe *ProcessEndPoint) logStderr() {
	bufstderr := bufio.NewReader(pe.process.stderr)
	for {
		str, err := bufstderr.ReadString(newlineChar)
		if err != nil {
			if err != io.EOF {
				ntlog.LogError("Unexpected error while reading STDERR from process", err)
			} else {
				ntlog.LogDebug("STDERR from process closed")
			}
			break
		}
		// If empty string, skip
		if str == "" {
			continue
		} else if pe.stderrjson && json.Valid([]byte(str)) {
			ntlog.LogJson(zerolog.InfoLevel, TrimEOL(str))
		} else {
			ntlog.LogInfof("%s", TrimEOL(str))
		}
	}
}

func replaceInvalidUTF8(input string) string {
	var buf []rune
	for i, r := range input {
		if r == utf8.RuneError {
			_, size := utf8.DecodeRuneInString(input[i:])
			if size == 1 {
				buf = append(buf, utf8.RuneError) // append the replacement character
				continue
			}
		}
		buf = append(buf, r)
	}
	return string(buf)
}

func (pe *ProcessEndPoint) processTxtOut() {
	bufin := bufio.NewReader(pe.process.stdout)
	for {
		str, err := bufin.ReadString(newlineChar)
		str = replaceInvalidUTF8(str)
		if err != nil {
			if err != io.EOF {
				ntlog.LogError("Unexpected error while reading STDOUT from process", err)
			} else {
				ntlog.LogDebug("STDOUT from process closed")
			}
			break
		}
		pe.output <- TrimEOL(str)
	}
	close(pe.output)
	pe.terminatesignal <- struct{}{}
}

func (pe *ProcessEndPoint) processBinOut() {
	buf := make([]byte, 10*1024*1024)
	for {
		n, err := pe.process.stdout.Read(buf)
		if err != nil {
			if err != io.EOF {
				ntlog.LogError("Unexpected error while reading STDOUT from process", err)
			} else {
				ntlog.LogDebug("STDOUT from process closed")
			}
			break
		}
		pe.output <- append([]byte{}, buf[:n]...) // cloned buffer
	}
	close(pe.output)
	pe.terminatesignal <- struct{}{}
}
