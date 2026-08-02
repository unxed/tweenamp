package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/widget"
)

func main() {
	// Подготовка движка
	audio := NewAudioEngine()
	playlist := NewPlaylist()

	// Настройка окна
	cfg := gogpu.DefaultConfig().
		WithTitle("tweenamp").
		WithSize(400, 480).
		WithContinuousRender(false)
	gogpuApp := gogpu.NewApp(cfg)

	// Настройка UI
	thm := theme.DefaultDark()
	uiApp := app.New(
		app.WithWindowProvider(gogpuApp),
		app.WithPlatformProvider(gogpuApp),
		app.WithEventSource(gogpuApp.EventSource()),
		app.WithTheme(thm),
	)

	// Сигналы (Реактивные состояния)
	titleSig := state.NewSignal[string]("Welcome to Tweenamp - Add ./music")
	timeSig := state.NewSignal[string]("00:00 / 00:00")
	progSig := state.NewSignal[float32](0.0)
	volSig := state.NewSignal[float32](0.8)

	// Элементы UI
	titleText := primitives.Text("").ContentSignal(titleSig.AsReadonly()).FontSize(16).Bold().Align(primitives.TextAlignCenter)
	timeText := primitives.Text("").ContentSignal(timeSig.AsReadonly()).FontSize(22).Color(widget.Hex(0x00FF00)).Align(primitives.TextAlignCenter)

	// Предотвращение заиканий слайдера
	var lastUISeek float32

	progSlider := slider.New(
		slider.Min(0), slider.Max(1),
		slider.ValueSignal(progSig),
		slider.OnChange(func(v float32) {
			if math.Abs(float64(v-lastUISeek)) > 0.02 {
				audio.Seek(v)
				lastUISeek = v
			}
		}),
	)

	volSlider := slider.New(
		slider.Min(0), slider.Max(1),
		slider.ValueSignal(volSig),
		slider.OnChange(func(v float32) {
			audio.SetVolume(v)
		}),
	)

	// Контейнер плейлиста (собираем до кнопок, чтобы иметь на него ссылку)
	plContainer := primitives.VBox().Gap(4)
	plScroll := scrollview.New(plContainer, scrollview.DirectionOpt(scrollview.Vertical))
	plBox := primitives.Box(plScroll).Background(widget.Hex(0x111111)).Padding(8)
	// Ограничиваем высоту плейлиста для компактности, если он включен
	plBox.SetVisible(false) // Изначально скрыт

	// Функции управления
	playCurrent := func() {
		track := playlist.GetCurrent()
		if track != nil {
			audio.PlayTrack(track.Path)
			titleSig.Set(fmt.Sprintf("%s - %s", track.Artist, track.Title))
		}
	}

	playNext := func() {
		if playlist.Next() != nil {
			playCurrent()
		}
	}

	playPrev := func() {
		if playlist.Prev() != nil {
			playCurrent()
		}
	}

	rebuildPlaylistUI := func() {
		plContainer.ClearChildren()
		for i, t := range playlist.Tracks {
			idx := i // Capture
			label := fmt.Sprintf("%d. %s - %s", idx+1, t.Artist, t.Title)
			btn := button.New(
				button.Text(label),
				button.VariantOpt(button.TextOnly),
				button.OnClick(func() {
					playlist.CurrentIndex = idx
					playCurrent()
				}),
			)
			plContainer.AddChild(btn)
		}
	}

	// Кнопки управления
	btnPrev := button.New(button.Text("|<"), button.OnClick(playPrev))
	btnPlay := button.New(button.Text("Play"), button.OnClick(func() {
		if !audio.IsPlaying() && playlist.GetCurrent() != nil {
			audio.Pause() // Unpause
		} else if playlist.GetCurrent() == nil && len(playlist.Tracks) > 0 {
			playNext()
		}
	}))
	btnPause := button.New(button.Text("Pause"), button.OnClick(func() { audio.Pause() }))
	btnStop := button.New(button.Text("Stop"), button.OnClick(func() {
		audio.Stop()
		timeSig.Set("00:00 / 00:00")
		progSig.Set(0)
	}))
	btnNext := button.New(button.Text(">|"), button.OnClick(playNext))

	btnPL := button.New(button.Text("PL"), button.OnClick(func() {
		plBox.SetVisible(!plBox.IsVisible())
	}))

	btnScan := button.New(button.Text("Scan"), button.OnClick(func() {
		playlist.ScanFolder("./music")
		rebuildPlaylistUI()
		if len(playlist.Tracks) > 0 {
			titleSig.Set(fmt.Sprintf("Loaded %d tracks", len(playlist.Tracks)))
		} else {
			titleSig.Set("No tracks found in ./music")
		}
	}))

	controlsRow := primitives.HBox(
		btnPrev, btnPlay, btnPause, btnStop, btnNext,
	).Gap(4)

	miscRow := primitives.HBox(
		btnPL, btnScan,
	).Gap(4)

	// Верхняя часть (Сам плеер)
	topPanel := primitives.VBox(
		timeText,
		titleText,
		progSlider,
		primitives.HBox(
			controlsRow,
			primitives.Text("Vol:").Color(widget.Hex(0x888888)),
			volSlider,
		).Gap(8),
		miscRow,
	).Padding(16).Gap(8).Background(widget.Hex(0x222222))

	// Корневой виджет
	root := primitives.VBox(
		topPanel,
		plBox, // Появляется внизу при переключении видимости
	)
	uiApp.SetRoot(root)

	// Ticker для обновления прогресса и времени
	go func() {
		for range time.Tick(200 * time.Millisecond) {
			if audio.IsPlaying() {
				prog, timeStr := audio.GetProgress()
				lastUISeek = prog

				// Обновление сигналов
				progSig.Set(prog)
				timeSig.Set(timeStr)
			} else if audio.wasPlaying {
				// Трек закончился (буфер опустел), играем следующий
				audio.wasPlaying = false

				// Запуск playNext должен выполняться безопасно для горутин
				// Используем gogpu/ui механизм для вызова, но здесь мы можем просто
				// обновить состояние и запустить. В gogpu/ui signal-колбэки thread-safe.
				go playNext()
			}
		}
	}()

	// Первичное сканирование папки
	playlist.ScanFolder("./music")
	rebuildPlaylistUI()

	// Запуск Desktop-приложения
	if err := desktop.Run(gogpuApp, uiApp); err != nil {
		log.Fatal(err)
	}
}
