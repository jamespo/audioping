# Project: audioping

## General Instructions

- Write in golang, designed to run on Linux
- The tool is a replacement for command line ping but with optional audio feedback
- Optionally it can take an audio file to be played when it gets a ping response
- It can also optionally take an audio file to be played when it does not get a response

## Libraries to use

- The tool should use https://github.com/prometheus-community/pro-bing for ping functionality
- Avoid CGO dependencies
- The tool can be based upon https://github.com/prometheus-community/pro-bing/blob/main/cmd/ping/ping.go

## Audio Details

- Ideally use pulseaudio for audio output
- The tool should be able to use mp3, ogg or wav samples

## Ping details
- By default it should ping indefinitely and give a summary when exiting
- The summary should look like '10 packets transmitted, 0 received, 100% packet loss, time 9116ms' where the time is the total of the ping times
