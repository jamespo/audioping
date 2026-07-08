package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gopxl/beep"
)

// --- loadConfig tests ---

func TestLoadConfigMissing(t *testing.T) {
	cfg := loadConfig("/nonexistent/path/audioping.conf")
	if cfg.SuccessFile != "" || cfg.FailFile != "" {
		t.Errorf("expected empty config for missing file, got success=%q fail=%q", cfg.SuccessFile, cfg.FailFile)
	}
}

func TestLoadConfigEmpty(t *testing.T) {
	f, err := os.CreateTemp("", "audioping*.conf")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.Close()

	cfg := loadConfig(f.Name())
	if cfg.SuccessFile != "" || cfg.FailFile != "" {
		t.Errorf("expected empty config for empty file, got success=%q fail=%q", cfg.SuccessFile, cfg.FailFile)
	}
}

func TestLoadConfigSuccessOnly(t *testing.T) {
	f, err := os.CreateTemp("", "audioping*.conf")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.WriteString("[audio]\nsuccess = /tmp/ding.mp3\n")
	f.Close()

	cfg := loadConfig(f.Name())
	if cfg.SuccessFile != "/tmp/ding.mp3" {
		t.Errorf("expected /tmp/ding.mp3, got %q", cfg.SuccessFile)
	}
	if cfg.FailFile != "" {
		t.Errorf("expected empty fail, got %q", cfg.FailFile)
	}
}

func TestLoadConfigBoth(t *testing.T) {
	f, err := os.CreateTemp("", "audioping*.conf")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.WriteString("[audio]\nsuccess = /sounds/ok.wav\nfail = /sounds/err.ogg\n")
	f.Close()

	cfg := loadConfig(f.Name())
	if cfg.SuccessFile != "/sounds/ok.wav" {
		t.Errorf("expected /sounds/ok.wav, got %q", cfg.SuccessFile)
	}
	if cfg.FailFile != "/sounds/err.ogg" {
		t.Errorf("expected /sounds/err.ogg, got %q", cfg.FailFile)
	}
}

// --- configPath tests ---

func TestConfigPath(t *testing.T) {
	path := configPath()
	want := filepath.Join(".config", "audioping.conf")
	if !strings.HasSuffix(path, want) {
		t.Errorf("configPath() = %q, want suffix %q", path, want)
	}
	if !filepath.IsAbs(path) {
		t.Errorf("configPath() returned relative path: %q", path)
	}
}

// --- loadAndBufferSound tests ---

func TestLoadAndBufferSoundEmpty(t *testing.T) {
	buf, err := loadAndBufferSound("", beep.SampleRate(44100))
	if err != nil {
		t.Fatalf("unexpected error for empty filename: %v", err)
	}
	if buf != nil {
		t.Error("expected nil buffer for empty filename")
	}
}

func TestLoadAndBufferSoundNotFound(t *testing.T) {
	_, err := loadAndBufferSound("/nonexistent/sound.wav", beep.SampleRate(44100))
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestLoadAndBufferSoundUnsupportedFormat(t *testing.T) {
	f, err := os.CreateTemp("", "test*.xyz")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	defer os.Remove(f.Name())

	_, err = loadAndBufferSound(f.Name(), beep.SampleRate(44100))
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
	if !strings.Contains(err.Error(), "unsupported audio format") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestLoadAndBufferSoundWAV(t *testing.T) {
	path := createMinimalWAV(t)
	defer os.Remove(path)

	buf, err := loadAndBufferSound(path, beep.SampleRate(44100))
	if err != nil {
		t.Fatalf("unexpected error loading WAV: %v", err)
	}
	if buf == nil {
		t.Error("expected non-nil buffer")
	}
	if buf.Len() == 0 {
		t.Error("expected non-empty buffer")
	}
}

func TestLoadAndBufferSoundInvalidWAV(t *testing.T) {
	f, err := os.CreateTemp("", "test*.wav")
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte("not a real wav file"))
	f.Close()
	defer os.Remove(f.Name())

	_, err = loadAndBufferSound(f.Name(), beep.SampleRate(44100))
	if err == nil {
		t.Error("expected error for invalid WAV data")
	}
}

// --- playSound tests ---

func TestPlaySoundNil(t *testing.T) {
	// Must not panic.
	playSound(nil)
}

// --- helpers ---

// createMinimalWAV writes a well-formed 16-bit mono PCM WAV file and returns its path.
func createMinimalWAV(t *testing.T) string {
	t.Helper()
	f, err := os.CreateTemp("", "test*.wav")
	if err != nil {
		t.Fatal(err)
	}

	const (
		numSamples    = 100
		sampleRate    = 44100
		numChannels   = 1
		bitsPerSample = 16
		byteRate      = sampleRate * numChannels * bitsPerSample / 8
		blockAlign    = numChannels * bitsPerSample / 8
		dataSize      = numSamples * blockAlign
	)

	le := binary.LittleEndian
	put16 := func(v uint16) { binary.Write(f, le, v) }
	put32 := func(v uint32) { binary.Write(f, le, v) }

	f.Write([]byte("RIFF"))
	put32(36 + dataSize)    // chunk size = file size - 8
	f.Write([]byte("WAVE"))
	f.Write([]byte("fmt "))
	put32(16)               // PCM fmt chunk is 16 bytes
	put16(1)                // audio format: PCM
	put16(numChannels)
	put32(sampleRate)
	put32(byteRate)
	put16(blockAlign)
	put16(bitsPerSample)
	f.Write([]byte("data"))
	put32(dataSize)
	binary.Write(f, le, make([]int16, numSamples)) // silent samples

	f.Close()
	return f.Name()
}
