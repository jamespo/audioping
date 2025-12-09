package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"
	"github.com/gopxl/beep/vorbis"
	"github.com/gopxl/beep/wav"
	"github.com/prometheus-community/pro-bing"
)

var (
	successSoundFile = flag.String("success", "", "Audio file to play on successful ping")
	failSoundFile    = flag.String("fail", "", "Audio file to play on failed ping")
)

func main() {
	fmt.Printf("OTO_DRIVER: %s\n", os.Getenv("OTO_DRIVER"))
	flag.Parse()


	hosts := flag.Args()
	if len(hosts) == 0 {
		fmt.Println("Usage: audioping [-success <success_sound>] [-fail <fail_sound>] <host> [host] [host] ...")
		return
	}

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)

	go func() {
		<-c
		// Stop the pinger and exit
		os.Exit(0)
	}()

	for _, host := range hosts {
		fmt.Printf("Pinging %s\n", host)
		pinger, err := probing.NewPinger(host)
		if err != nil {
			log.Fatalf("ERROR: %s\n", err.Error())
		}

		pinger.OnRecv = func(pkt *probing.Packet) {
			fmt.Printf("%d bytes from %s: icmp_seq=%d time=%v\n",
				pkt.Nbytes, pkt.IPAddr, pkt.Seq, pkt.Rtt)
			playSound(*successSoundFile)
		}

		pinger.OnFinish = func(stats *probing.Statistics) {
			fmt.Printf("\n--- %s ping statistics ---\n", stats.Addr)
			fmt.Printf("%d packets transmitted, %d packets received, %v%% packet loss\n",
				stats.PacketsSent, stats.PacketsRecv, stats.PacketLoss)
			fmt.Printf("round-trip min/avg/max = %v/%v/%v\n",
				stats.MinRtt, stats.AvgRtt, stats.MaxRtt)
			if stats.PacketsRecv < stats.PacketsSent {
				playSound(*failSoundFile)
			}
		}

		pinger.Count = 5
		pinger.SetPrivileged(true)
		err = pinger.Run()
		if err != nil {
			log.Fatalf("ERROR: %s\n", err.Error())
		}
	}
}

func playSound(filename string) {
	if filename == "" {
		return
	}

	f, err := os.Open(filename)
	if err != nil {
		log.Printf("Error opening audio file: %v", err)
		return
	}

	var streamer beep.StreamSeekCloser
	var format beep.Format

	ext := filepath.Ext(filename)
	switch ext {
	case ".wav":
		streamer, format, err = wav.Decode(f)
	case ".mp3":
		streamer, format, err = mp3.Decode(f)
	case ".ogg":
		streamer, format, err = vorbis.Decode(f)
	default:
		log.Printf("Unsupported audio format: %s", ext)
		return
	}

	if err != nil {
		log.Printf("Error decoding audio file: %v", err)
		return
	}
	defer streamer.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	done := make(chan bool)
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		done <- true
	}))) 

	<-done
}