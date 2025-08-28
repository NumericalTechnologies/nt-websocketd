# nt-websocketd

Inpired by [websocketd](https://github.com/joewalnes/websocketd), `nt-websocketd` offers a straightforward solution for redirecting IO from standard input and output to a websocket, facilitating real-time communication between a command-line application and a web-based interface. It is suitable for creating web-based terminals, interactive command-line tools, and other similar use cases.
Different from websocketd, nt-websocketd supports multiple commands and redirects `STDERR` from target command-line application to STDOUT logs.

## Details

Upon startup, `nt-websocketd` will start a socket server on a specified port, and listen for connections.

Upon a connection, it will fork a websocket handler process and upgrade the connection to Websocket.

The websocket handler then will check the Uri Pattern and fork the appropriate process, and disconnect the process when the WebSocket connection closes (and vice-versa).

Any message sent from the WebSocket client will be piped to the process's `STDIN` stream, followed by a `\n` newline.

Any text printed by the process to `STDOUT` shall be sent as a WebSocket message whenever a `\n` newline is encountered.

### Invalid UTF-8 Handling

If the process prints invalid UTF-8 text, it will be replaced with the Unicode replacement character `U+FFFD`.

## Environment Variables

- `LOG_FORMAT`: Log format, default is `text`, support `text`, `text_nocolor` and `json`

## Configurations

Upon startup, `nt-websocketd` will look for config file, default is `./config.yml`, or you can specify config file path in the argument --config.

### Example config.yml

```yaml
---
LogLevel: 0 # panic:5, fatal:4, error:3, warn:2, info:1, debug:0, trace:-1
RunMode: 0 # 0: Concurrent Network Daemon Mode, 1: Multithread Mode, 2: Run Once Mode
Address: 0.0.0.0 # Host Address
Port: 18888 # Host Port
ProcessConfigs: # List of Process Configuration
  - UriPattern: '\/' # Uri Pattern in Regex Pattern, nt-websocketd will append \?sid=(?P<sid>\\d+) at the back
    Command: "examples/bash/count.sh" # Target command to execute
    Args: # Arguments list
      - 10
      - 0.5
    Binary: false # true: WS Binary Mode, false: WS Text Mode
    CaptureStdErr: false # true: Capture STDERR from target process and redirect to nt-websocketd STDOUT logs
    StdErrJson: false # true: Capture STDERR as RAW JSON string, false: Capture STDERR as text
  - UriPattern: '\/count\/(\d*)\/((\d*)(\.5)?)' # This Uri Pattern will match to /count/100/10
    Command: "examples/bash/count.sh"
    Args:
      - $1 # Support Regex Match
      - $2
    Binary: false
    CaptureStdErr: false
  - UriPattern: '\/args\/(\d*)\/(\d*)\/(.*)'
    Command: "examples/bash/print-args.sh"
    Args:
      - $1
      - $2
      - $3
    ExtraArgs: # ExtraArgs will be appended to Args
      - Initial: 1 # Initial Value
        Repeat: 10 # Repeat Times
        Values:
        - "$_" # Incremental Value
      - Initial: "$1" # Support Regex Match
        Repeat: "$2" # Support Regex Match
        Values:
        - "${3}" # Support Regex Match
        - "${2}_$_" # Support Regex Match and Incremental Value
    Env: # Environment Variables
      - "ENV_$1=$3" # Support Regex Match
    InitialInputs: # Initial inputs to send to process, support regex match
      - INITIAL_$1 # String will be sent to process
      - INITIAL_$2
      - Key: KEY_$1 # Object will be mapped to JSON
        Val: VAL_$2
    CloseInputs: # Inputs to send to process before closing, support regex match
      - CLOSE_$2 # String will be sent to process
      - CLOSE_$3
      - Key: KEY_$2 # Object will be mapped to JSON
        Val: VAL_$3
    Binary: false
    CaptureStdErr: false
  - UriPattern: '\/send' # This Uri Pattern will match to /send
    Command: "examples/bash/send-receive.sh"
    Args:
      - -s
      - ${sid} # nt-websocketd will pass sid as an argument
    Binary: false
    CaptureStdErr: false
  - UriPattern: '\/echo'
    Command: "examples/bash/echo.sh"
    Args:
    Binary: false
    CaptureStdErr: true
    StdErrJson: false
    InitialInputs: # Initial inputs to send to process, support regex match
      - key: value # Object will be mapped to JSON
        key2: value_${sid}
        parent:
          key: value
          key2: value_${sid}
          key3:
            - key: value
              key2: value2
            - key: value
      - "Test_${sid}"
      - "Test_1"
    CloseInputs: # Inputs to send to process before closing, support regex match
      - key: value # Object will be mapped to JSON
        key2: value_${sid}
        parent:
          key: value
          key2: value_${sid}
          key3:
            - key: value
              key2: value2
            - key: value
      - "Test_${sid}"
      - "Test_2"
  - UriPattern: '\/random\/(\d+)\/(\d+)'
    Command: "examples/bash/print-random.sh"
    Args:
      - $1
      - $2
    Binary: true
    CaptureStdErr: false
```


## Startup

To start nt-websocketd as a listener

```sh
$ nt-websocketd listen
```
