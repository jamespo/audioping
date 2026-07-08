# audioping

A command-line `ping` utility with audio feedback on the success or failure of pings.

This tool is written in Go and uses the [pro-bing](https://github.com/prometheus-community/pro-bing) library for ICMP pinging and [beep](https://github.com/gopxl/beep) for audio playback.

## Features

- ICMP pinging to a specified host.
- Optional audio notification for successful pings.
- Optional audio notification for packet loss on exit.
- Supports `.wav`, `.mp3`, and `.ogg` audio files.
- Audio samples are loaded into memory at startup for efficient playback.

## Usage

```sh
audioping [flags] <host>
```

### Arguments

-   `<host>`: The hostname or IP address to ping. (Required)

### Flags

-   `-success <file>`: Path to an audio file to play on each successful ping response.
-   `-fail <file>`: Path to an audio file to play at the end if packets were lost.

### Example

Ping `google.com` and play `success.mp3` on each reply and `fail.ogg` if there is packet loss.

```sh
./audioping -success /path/to/success.mp3 -fail /path/to/fail.ogg google.com
```

## Configuration File

`audioping` reads optional defaults from `~/.config/audioping.conf` in INI format. Command-line flags always take precedence over config file values.

```ini
[audio]
success = /path/to/success.mp3
fail = /path/to/fail.ogg
```

Both keys are optional. Supported audio formats are `.wav`, `.mp3`, and `.ogg`.

## Build

### Prerequisites

-   A recent version of the Go compiler.

### Building

To build the executable, run the following command in the project root directory:

```sh
go build
```

This will create an `audioping` executable in the current directory.
