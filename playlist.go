package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/unxed/id3-go"
)

type Track struct {
	Path   string
	Title  string
	Artist string
}

type Playlist struct {
	Tracks       []Track
	CurrentIndex int
}

func NewPlaylist() *Playlist {
	return &Playlist{
		Tracks:       []Track{},
		CurrentIndex: -1,
	}
}

// ScanFolder сканирует директорию на наличие mp3 файлов и извлекает ID3-теги.
func (p *Playlist) ScanFolder(dir string) {
	p.Tracks = []Track{}
	p.CurrentIndex = -1

	// Убедимся, что директория существует
	os.MkdirAll(dir, 0755)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".mp3") {
			continue
		}

		path := filepath.Join(dir, e.Name())
		title := e.Name()
		artist := "Unknown Artist"

		// Чтение ID3-тегов через unxed/id3-go
		f, err := id3.Open(path)
		if err == nil {
			if t := f.Title(); t != "" {
				title = t
			}
			if a := f.Artist(); a != "" {
				artist = a
			}
			f.Close()
		}

		p.Tracks = append(p.Tracks, Track{
			Path:   path,
			Title:  title,
			Artist: artist,
		})
	}
}

func (p *Playlist) GetCurrent() *Track {
	if p.CurrentIndex >= 0 && p.CurrentIndex < len(p.Tracks) {
		return &p.Tracks[p.CurrentIndex]
	}
	return nil
}

func (p *Playlist) Next() *Track {
	if len(p.Tracks) == 0 {
		return nil
	}
	p.CurrentIndex = (p.CurrentIndex + 1) % len(p.Tracks)
	return p.GetCurrent()
}

func (p *Playlist) Prev() *Track {
	if len(p.Tracks) == 0 {
		return nil
	}
	p.CurrentIndex--
	if p.CurrentIndex < 0 {
		p.CurrentIndex = len(p.Tracks) - 1
	}
	return p.GetCurrent()
}
