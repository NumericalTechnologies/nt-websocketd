package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"sync"

	"github.com/NumericalTechnologies/nt-websocketd/ntlog"
	"github.com/NumericalTechnologies/nt-websocketd/websocketd"
	"github.com/gobwas/ws"
)

func HandleRequest(ctx context.Context, wg *sync.WaitGroup, conn net.Conn, ec chan<- error, sid int) {
	ntlog.LogTrace("HandleRequest()")
	defer conn.Close()
	defer func() {
		ntlog.LogTrace("wg.Done()")
		wg.Done()
	}()
	ntlog.LogDebugf("Start serving " + conn.RemoteAddr().String())

	var currentUri, currentMatchInput string
	u := ws.Upgrader{
		OnHost: func(host []byte) (err error) {
			ntlog.LogDebugf("host: %q", host)
			return
		},
		OnHeader: func(key, value []byte) (err error) {
			ntlog.LogDebugf("non-websocket header: %q=%q", key, value)
			return
		},
		OnRequest: func(uri []byte) (err error) {
			ntlog.LogDebugf("request uri: %q", uri)
			currentUri = string(uri)
			currentMatchInput = string(uri) + "?sid=" + strconv.Itoa(sid)
			return
		},
	}

	if _, err := u.Upgrade(conn); err != nil {
		errMsg := fmt.Sprintf("Failed to upgrade connection: %v", err)
		ec <- errors.New(errMsg)
		return
	}
	ntlog.LogTracef("currentMatchInput: %s", currentMatchInput)

	// foreach Process in config.ProcessConfigs, check if currentUri matches one of the UriPattern
	var targetProcessConfig *websocketd.GeneratedProcessConfig

	for _, pConfig := range config.ProcessConfigs {
		ntlog.LogTracef("Try pattern: %s", pConfig.UriPattern)
		if generatedProcessConfig, err := pConfig.GenerateProcessConfig(currentMatchInput); err != nil {
			ntlog.LogError("Failed to generate process config", err)
		} else if generatedProcessConfig != nil {
			targetProcessConfig = generatedProcessConfig
			break
		}
	}

	if targetProcessConfig == nil {
		errMsg := fmt.Sprintf("No process config found for uri %s", currentUri)
		ec <- errors.New(errMsg)
		return
	}
	ntlog.LogDebugf("Process config found %v", *targetProcessConfig)

	launched, err := websocketd.LaunchCmd(targetProcessConfig.Command, targetProcessConfig.Args, targetProcessConfig.Env)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to launch process %s %v (%v)", targetProcessConfig.Command, targetProcessConfig.Args, err)
		ec <- errors.New(errMsg)
		return
	}
	ntlog.LogDebugf("Launched process %s %v", targetProcessConfig.Command, targetProcessConfig.Args)

	processEndpoint := websocketd.NewProcessEndPoint(
		launched,
		targetProcessConfig.Binary,
		targetProcessConfig.CaptureStdErr,
		targetProcessConfig.StdErrJson,
		targetProcessConfig.CloseInputs,
	)

	if targetProcessConfig.InitialInputs != nil {
		for _, input := range targetProcessConfig.InitialInputs {
			processEndpoint.Send([]byte(input))
		}
	}

	wsEndpoint := websocketd.NewWebsocketEndpoint(&conn, targetProcessConfig.Binary)
	websocketd.PipeEndpoints(processEndpoint, wsEndpoint)
	ec <- nil
	ntlog.LogTrace("Returning from HandleRequest()")
}
