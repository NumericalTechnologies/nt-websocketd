package websocketd

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/NumericalTechnologies/nt-websocketd/ntlog"
	"github.com/rs/zerolog"
)

type RunMode int8

const (
	// Concurrent Network Daemon Mode
	ConcurrentMode RunMode = iota
	// Multithreaded Mode
	MultithreadedMode
	// Run Once Mode
	RunOnceMode
)

type HostConfig struct {
	Address        string
	ProcessConfigs []ProcessConfig
	Port           int
	LogLevel       zerolog.Level
	RunMode        RunMode
}

type ProcessConfig struct {
	UriPattern    string
	Command       string
	Args          []string
	ExtraArgs     []ExtraConfigValue
	Env           []string
	InitialInputs []interface{}
	CloseInputs   []interface{}
	CloseMs       uint
	Binary        bool
	CaptureStdErr bool
	StdErrJson    bool
}

type ExtraConfigValue struct {
	Initial string
	Repeat  string
	Values  []string
}

type GeneratedProcessConfig struct {
	UriPattern    string
	Command       string
	Args          []string
	Env           []string
	InitialInputs []string
	CloseInputs   []string
	CloseMs       uint
	Binary        bool
	CaptureStdErr bool
	StdErrJson    bool
}

func (pc *ProcessConfig) GenerateProcessConfig(currentMatchInput string) (*GeneratedProcessConfig, error) {
	pattern := "^" + pc.UriPattern + "\\?sid=(?P<sid>\\d+)$"
	if regexpc, err := regexp.Compile(pattern); err != nil {
		return nil, fmt.Errorf("failed to compile regex")
	} else if regexpc.MatchString(currentMatchInput) {
		command := regexpc.ReplaceAllString(currentMatchInput, pc.Command)
		envs := make([]string, 0)
		for _, env := range pc.Env {
			envs = append(envs, regexpc.ReplaceAllString(currentMatchInput, env))
		}
		args := make([]string, 0)
		for _, arg := range pc.Args {
			args = append(args, regexpc.ReplaceAllString(currentMatchInput, arg))
		}
		for _, extraArg := range pc.ExtraArgs {
			var index int
			// If initial can be converted to a number, use it as the initial value
			// If initial is a string, try regex replace, if it is still not a number, fail
			if initialInt, err := strconv.Atoi(extraArg.Initial); err == nil {
				index = initialInt
			} else {
				index = 0
				if initialStr := regexpc.ReplaceAllString(currentMatchInput, extraArg.Initial); initialStr != "" {
					if index, err = strconv.Atoi(initialStr); err != nil {
						return nil, fmt.Errorf("failed to convert initial value to int")
					}
				} else {
					return nil, fmt.Errorf("failed to convert initial value to int")
				}
			}
			var repeat int
			if repeatInt, err := strconv.Atoi(extraArg.Repeat); err == nil {
				repeat = repeatInt
			} else {
				if repeatStr := regexpc.ReplaceAllString(currentMatchInput, extraArg.Repeat); repeatStr != "" {
					if repeat, err = strconv.Atoi(repeatStr); err != nil {
						return nil, fmt.Errorf("failed to convert repeat value to int")
					}
				} else {
					return nil, fmt.Errorf("failed to convert repeat value to int")
				}
			}

			for i := 0; i < repeat; i, index = i+1, index+1 {
				// Replace $_ with loop index + initial value
				for _, value := range extraArg.Values {
					generatedValue := strings.ReplaceAll(value, "$_", strconv.Itoa(index))
					generatedValue = regexpc.ReplaceAllString(currentMatchInput, generatedValue)
					args = append(args, generatedValue)
				}
			}
		}

		initialInputs := make([]string, 0)
		if pc.InitialInputs != nil {
			for _, originalInitialInput := range pc.InitialInputs {
				// if originalInitialInput is not a string, convert it to a json string
				var input string
				switch originalInitialInput := originalInitialInput.(type) {
				case string:
					input = originalInitialInput
				default:
					bytes, _ := json.Marshal(originalInitialInput)
					input = string(bytes)
				}
        ntlog.LogInfof("initial input %s", input)
				initialInputs = append(initialInputs, regexpc.ReplaceAllString(currentMatchInput, input))
			}
		}

		closeInputs := make([]string, 0)
		if pc.CloseInputs != nil {
			for _, originalCloseInput := range pc.CloseInputs {
				// if originalCloseInput is not a string, convert it to a json string
				var input string
				switch originalCloseInput := originalCloseInput.(type) {
				case string:
					input = originalCloseInput
				default:
					bytes, _ := json.Marshal(originalCloseInput)
					input = string(bytes)
				}
        ntlog.LogInfof("close input %s", input)
				closeInputs = append(closeInputs, regexpc.ReplaceAllString(currentMatchInput, input))
			}
		}

		return &GeneratedProcessConfig{
			UriPattern:    pc.UriPattern,
			Command:       command,
			Args:          args,
			Env:           envs,
			InitialInputs: initialInputs,
			CloseInputs:   closeInputs,
			CloseMs:       pc.CloseMs,
			Binary:        pc.Binary,
			CaptureStdErr: pc.CaptureStdErr,
			StdErrJson:    pc.StdErrJson,
		}, nil
	} else {
		return nil, nil
	}
}
