package main

import (
	"fmt"
	"io"
	"os"

	"github.com/ebitengine/oto/v3"
	"github.com/hajimehoshi/go-mp3"
)

type AudioEngine struct {
	ctx     *oto.Context
	player  *oto.Player
	file    *os.File
	decoder *mp3.Decoder
	vol     float64

	wasPlaying bool
}

func NewAudioEngine() *AudioEngine {
	// Инициализируем Oto-контекст (44100 Hz, 2 канала, 16-bit LE)
	op := &oto.NewContextOptions{
		SampleRate:   44100,
		ChannelCount: 2,
		Format:       oto.FormatSignedInt16LE,
	}
	ctx, ready, err := oto.NewContext(op)
	if err != nil {
		panic("Audio init failed: " + err.Error())
	}
	<-ready

	return &AudioEngine{
		ctx: ctx,
		vol: 0.8,
	}
}

func (a *AudioEngine) PlayTrack(path string) error {
	a.Stop()

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	a.file = f

	d, err := mp3.NewDecoder(a.file)
	if err != nil {
		a.file.Close()
		return err
	}
	a.decoder = d

	a.player = a.ctx.NewPlayer(a.decoder)
	a.player.SetVolume(a.vol)
	a.player.Play()
	a.wasPlaying = true

	return nil
}

func (a *AudioEngine) Pause() {
	if a.player != nil {
		if a.player.IsPlaying() {
			a.player.Pause()
		} else {
			a.player.Play()
		}
	}
}

func (a *AudioEngine) Stop() {
	if a.player != nil {
		a.player.Close()
		a.player = nil
	}
	if a.file != nil {
		a.file.Close()
		a.file = nil
	}
	a.decoder = nil
	a.wasPlaying = false
}

func (a *AudioEngine) Seek(progress float32) {
	if a.player == nil || a.decoder == nil {
		return
	}
	bytes := int64(float32(a.decoder.Length()) * progress)
	bytes -= bytes % 4 // выравнивание по фрейму

	// Безопасная проверка интерфейса или откат к декодеру
	if seeker, ok := any(a.player).(io.Seeker); ok {
		seeker.Seek(bytes, io.SeekStart)
	} else {
		a.decoder.Seek(bytes, io.SeekStart)
	}
}

func (a *AudioEngine) SetVolume(v float32) {
	a.vol = float64(v)
	if a.player != nil {
		a.player.SetVolume(a.vol)
	}
}

func (a *AudioEngine) IsPlaying() bool {
	if a.player != nil {
		return a.player.IsPlaying()
	}
	return false
}

func (a *AudioEngine) GetProgress() (float32, string) {
	if a.player == nil || a.decoder == nil {
		return 0.0, "00:00 / 00:00"
	}

	var pos int64
	if seeker, ok := any(a.player).(io.Seeker); ok {
		pos, _ = seeker.Seek(0, io.SeekCurrent)
	} else {
		pos, _ = a.decoder.Seek(0, io.SeekCurrent)
	}

	length := a.decoder.Length()

	prog := float32(pos) / float32(length)

	// 44100 Hz * 2 (channels) * 2 (bytes per sample)
	bps := int64(44100 * 2 * 2)
	curSec := pos / bps
	totSec := length / bps

	timeStr := fmt.Sprintf("%02d:%02d / %02d:%02d", curSec/60, curSec%60, totSec/60, totSec%60)
	return prog, timeStr
}
