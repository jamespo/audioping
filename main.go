package main

import (
	"errors"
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
	probing "github.com/prometheus-community/pro-bing"
)

var (
	successSoundFile = flag.String("success", "", "Audio file to play on successful ping")
	failSoundFile    = flag.String("fail", "", "Audio file to play on failed ping")
)

func main() {
	flag.Parse()

	const sampleRate = beep.SampleRate(44100)
	speaker.Init(sampleRate, sampleRate.N(time.Second/10))

	hosts := flag.Args()
	if len(hosts) != 1 {
		fmt.Println("Usage: audioping [-success <success_sound>] [-fail <fail_sound>] <host>")
		return
	}

	host := flag.Args()[0]

	pinger, err := probing.NewPinger(host)
	if err != nil {
		log.Fatalf("ERROR: %s\n", err.Error())
	}

	// Listen for Ctrl-C.
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		for range c {
			pinger.Stop()
		}
	}()

	pinger.OnRecv = func(pkt *probing.Packet) {
		fmt.Printf("%d bytes from %s: icmp_seq=%d time=%v\n",
			pkt.Nbytes, pkt.IPAddr, pkt.Seq, pkt.Rtt)
		playSound(*successSoundFile, sampleRate)
	}

	pinger.OnFinish = func(stats *probing.Statistics) {
		var totalRtt time.Duration
		for _, rtt := range stats.Rtts {
			totalRtt += rtt
		}
		fmt.Printf("%d packets transmitted, %d received, %v%% packet loss, time %v\n",
			stats.PacketsSent, stats.PacketsRecv, stats.PacketLoss, totalRtt)
		if stats.PacketsRecv < stats.PacketsSent {
			playSound(*failSoundFile, sampleRate)
		}
	}

	fmt.Printf("Pinging %s\n", pinger.Addr())
	err = pinger.Run()
	if err != nil {
		log.Fatalf("ERROR: %s\n", err.Error())
	}
}

func loadSound(filename string) (beep.StreamSeekCloser, beep.Format, error) {
	if filename == "" {
		return nil, beep.Format{}, errors.New("no filename provided")
	}

	f, err := os.Open(filename)
	if err != nil {
		return nil, beep.Format{}, fmt.Errorf("failed to open audio file %q: %w", filename, err)
	}

	var streamer beep.StreamSeekCloser
	var format beep.Format
	var decodeErr error

	switch ext := filepath.Ext(filename); ext {
	case ".wav":
		streamer, format, decodeErr = wav.Decode(f)
	case ".mp3":
		streamer, format, decodeErr = mp3.Decode(f)
	case ".ogg":
		streamer, format, decodeErr = vorbis.Decode(f)
	default:
		f.Close()
		return nil, beep.Format{}, fmt.Errorf("unsupported audio format: %s", ext)
	}

	if decodeErr != nil {
		return nil, beep.Format{}, fmt.Errorf("failed to decode audio file %q: %w", filename, decodeErr)
	}

	return streamer, format, nil
}

func playSound(filename string, sampleRate beep.SampleRate) {
	if filename == "" {
		return
	}

	streamer, format, err := loadSound(filename)
	if err != nil {
		log.Printf("Error handling audio file: %v", err)
		return
	}
	defer streamer.Close()

	var player beep.Streamer = streamer
	if format.SampleRate != sampleRate {
		player = beep.Resample(4, format.SampleRate, sampleRate, streamer)
	}

	done := make(chan bool)
	speaker.Play(beep.Seq(player, beep.Callback(func() {
		done <- true
	})))

	<-done
}
