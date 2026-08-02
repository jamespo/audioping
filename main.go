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
	probing "github.com/prometheus-community/pro-bing"
	"gopkg.in/ini.v1"
)

type config struct {
	SuccessFile string
	FailFile    string
}

func configPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "audioping.conf")
}

func loadConfig(path string) config {
	cfg, err := ini.Load(path)
	if err != nil {
		return config{}
	}
	section := cfg.Section("audio")
	return config{
		SuccessFile: section.Key("success").String(),
		FailFile:    section.Key("fail").String(),
	}
}

func main() {
	conf := loadConfig(configPath())

	successSoundFile := flag.String("success", conf.SuccessFile, "Audio file to play on successful ping")
	failSoundFile := flag.String("fail", conf.FailFile, "Audio file to play on failed ping")
	flag.Parse()

	const sampleRate = beep.SampleRate(44100)
	speaker.Init(sampleRate, sampleRate.N(time.Second/10))

	successBuffer, err := loadAndBufferSound(*successSoundFile, sampleRate)
	if err != nil {
		log.Fatalf("ERROR loading success sound: %v\n", err)
	}
	failBuffer, err := loadAndBufferSound(*failSoundFile, sampleRate)
	if err != nil {
		log.Fatalf("ERROR loading fail sound: %v\n", err)
	}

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
		playSound(successBuffer)
	}

	pinger.OnFinish = func(stats *probing.Statistics) {
		var totalRtt time.Duration
		for _, rtt := range stats.Rtts {
			totalRtt += rtt
		}
		fmt.Printf("%d packets transmitted, %d received, %.2f%% packet loss, time %v\n",
			stats.PacketsSent, stats.PacketsRecv, stats.PacketLoss, totalRtt)
		if stats.PacketsRecv < stats.PacketsSent {
			playSound(failBuffer)
		}
	}

	fmt.Printf("Pinging %s\n", pinger.Addr())
	err = pinger.Run()
	if err != nil {
		log.Fatalf("ERROR: %s\n", err.Error())
	}
}

func loadAndBufferSound(filename string, targetSampleRate beep.SampleRate) (*beep.Buffer, error) {
	if filename == "" {
		return nil, nil
	}

	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open audio file %q: %w", filename, err)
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
		return nil, fmt.Errorf("unsupported audio format: %s", ext)
	}

	if decodeErr != nil {
		return nil, fmt.Errorf("failed to decode audio file %q: %w", filename, decodeErr)
	}
	defer streamer.Close()

	bufferFormat := format
	bufferFormat.SampleRate = targetSampleRate
	buffer := beep.NewBuffer(bufferFormat)

	resampled := beep.Resample(4, format.SampleRate, targetSampleRate, streamer)

	buffer.Append(resampled)

	return buffer, nil
}

func playSound(buffer *beep.Buffer) {
	if buffer == nil {
		return
	}

	sound := buffer.Streamer(0, buffer.Len())

	done := make(chan bool)
	speaker.Play(beep.Seq(sound, beep.Callback(func() {
		done <- true
	})))

	<-done
}
