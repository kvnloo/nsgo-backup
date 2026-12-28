//go:build linux && !android

package linux

import (
	"bytes"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// testOutputs is a PulseAudio server of the test's own with two null sinks, "first", its default, and "second".
type testOutputs struct{ t *testing.T }

func (o testOutputs) pactl(args ...string) string {
	o.t.Helper()
	out, err := exec.Command("pactl", args...).CombinedOutput()
	if err != nil {
		o.t.Fatalf("pactl %v: %s", args, out)
	}
	return string(out)
}

// streams is how many streams play to each sink.
func (o testOutputs) streams() map[string]int {
	names, on := map[string]string{}, map[string]int{}
	for line := range strings.Lines(o.pactl("list", "short", "sinks")) {
		if f := strings.Fields(line); len(f) > 1 {
			names[f[0]] = f[1]
		}
	}
	for line := range strings.Lines(o.pactl("list", "short", "sink-inputs")) {
		if f := strings.Fields(line); len(f) > 1 {
			on[names[f[1]]]++
		}
	}
	return on
}

// await waits until one stream plays, to sink.
func (o testOutputs) await(when, sink string) {
	o.t.Helper()
	want := map[string]int{sink: 1}
	var got map[string]int
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if got = o.streams(); maps.Equal(got, want) {
			return
		}
	}
	o.t.Fatalf("%s: streams on %v, want %v", when, got, want)
}

// choose calls SetAudioOutputDevice.
func (o testOutputs) choose(cx *core.Scope, id string) {
	o.t.Helper()
	done := make(chan error, 1)
	cx.Post(func() { done <- cx.SetAudioOutputDevice(id) })
	if err := awaitAudio(o.t, done); err != nil {
		o.t.Fatalf("SetAudioOutputDevice(%q): %v", id, err)
	}
}

func (o testOutputs) unplugSecond() {
	o.t.Helper()
	for line := range strings.Lines(o.pactl("list", "short", "modules")) {
		if strings.Contains(line, "sink_name=second") {
			o.pactl("unload-module", strings.Fields(line)[0])
		}
	}
}

func startTestOutputs(t *testing.T) testOutputs {
	t.Helper()
	daemon, err := exec.LookPath("pulseaudio")
	if err != nil {
		t.Skip("no PulseAudio server")
	}
	if _, err := exec.LookPath("pactl"); err != nil {
		t.Skip("no pactl")
	}
	dir, err := os.MkdirTemp("", "nsgo-pulse") // t.TempDir's path can be too long for a socket.
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := filepath.Join(dir, "native")
	server := exec.Command(daemon, "-n", "--daemonize=no", "--exit-idle-time=-1", "--disable-shm", "--no-cpu-limit", "--use-pid-file=no",
		"--load=module-null-sink sink_name=first", "--load=module-null-sink sink_name=second",
		"--load=module-native-protocol-unix auth-anonymous=1 auth-cookie-enabled=0 socket="+socket)
	server.Env = append(os.Environ(), "HOME="+dir, "XDG_RUNTIME_DIR="+dir, "XDG_CONFIG_HOME="+dir)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Process.Kill(); server.Wait() })
	t.Setenv("PULSE_SERVER", "unix:"+socket)
	// CI names the sink of its own server there, which this one lacks. Setenv restores it afterwards.
	t.Setenv("PULSE_SINK", "")
	os.Unsetenv("PULSE_SINK")
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		out, err := exec.Command("pactl", "set-default-sink", "first").CombinedOutput()
		if err == nil {
			return testOutputs{t}
		}
		if time.Now().After(deadline) {
			t.Fatalf("PulseAudio did not start: %s", out)
		}
	}
}

func TestSetOutputDeviceMovesWhatPlays(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	wav := core.AudioSource{Data: audioTestWAV(4 * time.Second)}
	sound := func(v core.SoundVoice) func(*testing.T, *core.Scope) {
		return func(t *testing.T, cx *core.Scope) {
			loaded := make(chan error, 1)
			cx.Post(func() {
				cx.LoadSound(wav, func(s *core.Sound, err error) {
					if err == nil {
						s.Play(v)
					}
					loaded <- err
				})
			})
			if err := awaitAudio(t, loaded); err != nil {
				t.Fatal(err)
			}
		}
	}
	player := func(loop bool) func(*testing.T, *core.Scope) {
		return func(t *testing.T, cx *core.Scope) {
			cx.Post(func() {
				p := cx.NewAudioPlayer(wav, core.AudioPlayerOptions{})
				p.SetLoop(loop)
				p.Play(nil)
			})
		}
	}
	for _, tt := range []struct {
		name  string
		start func(*testing.T, *core.Scope)
		view  func(*testing.T) core.Node
		// stays says the choice leaves it on the default output.
		stays bool
	}{
		{name: "sound", start: sound(core.SoundVoice{})},
		{name: "looping sound", start: sound(core.SoundVoice{Loop: true})},
		{name: "player", start: player(false)},
		{name: "looping player", start: player(true)},
		{name: "output", stays: true, start: func(t *testing.T, cx *core.Scope) {
			opened := make(chan error, 1)
			cx.Post(func() {
				o, err := cx.NewAudioOutput(core.AudioOutputConfig{SampleRate: 48000, Channels: 2, Render: func(b []float32) int { clear(b); return len(b) / 2 }})
				if err == nil {
					err = o.Start()
				}
				opened <- err
			})
			if err := awaitAudio(t, opened); err != nil {
				t.Skipf("ALSA has no output here: %v", err)
			}
		}},
		{name: "video", stays: true, view: func(t *testing.T) core.Node {
			path := filepath.Join(t.TempDir(), "tone.webm")
			if err := os.WriteFile(path, videoRateClip, 0o600); err != nil {
				t.Fatal(err)
			}
			return core.Video{Source: path, Repeat: true, Style: core.Style{Width: core.Pt(120), Height: core.Pt(90)}}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			outputs := startTestOutputs(t)
			var node core.Node = core.View{}
			if tt.view != nil {
				node = tt.view(t)
			}
			scope := make(chan *core.Scope, 1)
			startTestWindow(t, func(cx *core.Scope) core.Node {
				scope <- cx
				return node
			}, Options{Title: t.Name(), Width: 200, Height: 100})
			cx := awaitAudio(t, scope)
			playable := make(chan bool, 1)
			cx.Post(func() { playable <- cx.Env().CanPlayAudio() })
			requireAudio(t, awaitAudio(t, playable))
			if tt.start != nil {
				tt.start(t, cx)
			}
			outputs.await("at first", "first")
			chosen := "second"
			if tt.stays {
				chosen = "first"
			}
			outputs.choose(cx, "second")
			time.Sleep(300 * time.Millisecond)
			outputs.await("with the second output chosen", chosen)
			outputs.choose(cx, "")
			time.Sleep(300 * time.Millisecond)
			outputs.await("back on the default", "first")
		})
	}
}

// TestSetOutputDeviceGoesOnWhereItWas moves a player and a sound halfway, and a sound that is paused, and hears each of them end once and in time.
func TestSetOutputDeviceGoesOnWhereItWas(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	const length = 3 * time.Second
	outputs := startTestOutputs(t)
	_, cx := audioTestWindow(t)
	wav := core.AudioSource{Data: audioTestWAV(length)}
	type event struct {
		what string
		at   time.Time
	}
	events := make(chan event, 32)
	say := func(what string) { events <- event{what, time.Now()} }
	var player *core.AudioPlayer
	var paused *core.Playback
	started := make(chan error, 2)
	cx.Post(func() {
		player = cx.NewAudioPlayer(wav, core.AudioPlayerOptions{
			OnLoad:  func(time.Duration) { say("load") },
			OnEnd:   func() { say("player") },
			OnError: func(err error) { say(err.Error()) },
		})
		player.Play(func(err error) { started <- err })
		cx.LoadSound(wav, func(s *core.Sound, err error) {
			if err == nil {
				sound := s.Play(core.SoundVoice{})
				paused = s.Play(core.SoundVoice{})
				for what, p := range map[string]*core.Playback{"sound": sound, "paused": paused} {
					cx.Effect(func() {
						if p.Ended() {
							say(what)
						}
					})
				}
			}
			started <- err
		})
	})
	for range 2 {
		if err := awaitAudio(t, started); err != nil {
			t.Fatal(err)
		}
	}
	begin := time.Now()
	time.Sleep(time.Second)
	cx.Post(func() { paused.Pause() })
	time.Sleep(200 * time.Millisecond)
	position := make(chan time.Duration, 1)
	cx.Post(func() { position <- player.Position() })
	before := awaitAudio(t, position)
	outputs.choose(cx, "second")
	time.Sleep(800 * time.Millisecond)
	cx.Post(func() { position <- player.Position() })
	if at, ran := awaitAudio(t, position), time.Since(begin); at <= before || at > ran+200*time.Millisecond {
		t.Errorf("the player is at %v after %v, and was at %v", at, ran, before)
	}
	resumed := time.Now()
	cx.Post(func() { paused.Resume() })
	got := map[string]int{}
	for len(got) < 4 {
		e := awaitAudio(t, events)
		got[e.what]++
		from, want := begin, length
		switch e.what {
		case "load":
			continue
		case "paused":
			from, want = resumed, length-time.Second
		}
		if d := e.at.Sub(from); d < want-300*time.Millisecond || d > want+1500*time.Millisecond {
			t.Errorf("%s ended after %v, want about %v", e.what, d, want)
		}
	}
	time.Sleep(200 * time.Millisecond)
	for len(events) > 0 {
		got[(<-events).what]++
	}
	if want := map[string]int{"load": 1, "player": 1, "sound": 1, "paused": 1}; !maps.Equal(got, want) {
		t.Errorf("events %v, want %v", got, want)
	}
}

// TestSetOutputDevicePlaysToTheDefaultOnceGone unplugs the chosen output before anything plays.
func TestSetOutputDevicePlaysToTheDefaultOnceGone(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	outputs := startTestOutputs(t)
	w, cx := audioTestWindow(t)
	outputs.choose(cx, "second")
	outputs.unplugSecond()
	played := make(chan error, 1)
	var player *core.AudioPlayer
	cx.Post(func() {
		player = cx.NewAudioPlayer(core.AudioSource{Data: audioTestWAV(3 * time.Second)}, core.AudioPlayerOptions{})
		player.Play(func(err error) { played <- err })
	})
	if err := awaitAudio(t, played); err != nil {
		t.Fatal(err)
	}
	outputs.await("playing a player", "first")
	cx.Post(player.Close)
	loaded := make(chan *core.Sound, 1)
	cx.Post(func() {
		cx.LoadSound(core.AudioSource{Data: audioTestWAV(time.Second)}, func(s *core.Sound, _ error) { loaded <- s })
	})
	s := awaitAudio(t, loaded)
	if s == nil {
		t.Fatal("the sound did not load")
	}
	// The mixer finds the output gone with the first sound, and plays the next one to the default.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		cx.Post(func() { s.Play(core.SoundVoice{}) })
		w.engine.Sync()
		if outputs.streams()["first"] == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("sounds do not play to the default output")
		}
	}
}

func TestSetOutputDeviceFailsWithoutPulseSink(t *testing.T) {
	lacks := errors.New("no pulsesink")
	_, root := startAudioDevices(t, time.Minute, func() ([]driver.AudioOutputDevice, error) {
		return []driver.AudioOutputDevice{{ID: "speakers"}}, nil
	}, func(*core.Scope) {}, func(p *audioPlatform) { p.choice = lacks })
	set := make(chan error, 2)
	root.Post(func() {
		set <- root.SetAudioOutputDevice("speakers")
		set <- root.SetAudioOutputDevice("")
	})
	if err := awaitAudio(t, set); !errors.Is(err, lacks) {
		t.Errorf("choosing an output = %v, want %v", err, lacks)
	}
	if err := awaitAudio(t, set); err != nil {
		t.Errorf("choosing the default = %v", err)
	}
}

// TestSetOutputDeviceOutlastsABrokenSource plays a source that fails to load for a reason of its own, which must not cost the player the chosen output.
func TestSetOutputDeviceOutlastsABrokenSource(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	wav := audioTestWAV(3 * time.Second)
	for name, broken := range map[string]func(request int32, told bool) bool{
		"one request": func(request int32, _ bool) bool { return request == 1 },
		"one play":    func(_ int32, told bool) bool { return !told },
	} {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			var told atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				if broken(requests.Add(1), told.Load()) {
					http.Error(rw, "broken", http.StatusNotFound)
					return
				}
				http.ServeContent(rw, r, "sound.wav", time.Time{}, bytes.NewReader(wav))
			}))
			t.Cleanup(server.Close)
			outputs := startTestOutputs(t)
			_, cx := audioTestWindow(t)
			outputs.choose(cx, "second")
			played := make(chan error, 1)
			var player *core.AudioPlayer
			cx.Post(func() {
				player = cx.NewAudioPlayer(core.AudioSource{URI: server.URL + "/sound.wav"}, core.AudioPlayerOptions{})
				player.Play(func(err error) { played <- err })
			})
			if err := awaitAudio(t, played); !errors.Is(err, core.AudioNetwork) {
				t.Errorf("playing the broken source = %v, want %v", err, core.AudioNetwork)
			}
			told.Store(true)
			cx.Post(func() { player.Play(func(err error) { played <- err }) })
			if err := awaitAudio(t, played); err != nil {
				t.Fatal(err)
			}
			outputs.await("once the source works", "second")
		})
	}
}

// TestUnpluggedOutputGoesOnOnTheDefault unplugs the chosen output while players play there, which the sound server moves.
func TestUnpluggedOutputGoesOnOnTheDefault(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	for name, loop := range map[string]bool{"player": false, "looping player": true} {
		t.Run(name, func(t *testing.T) {
			outputs := startTestOutputs(t)
			_, cx := audioTestWindow(t)
			outputs.choose(cx, "second")
			failed := make(chan error, 1)
			var player *core.AudioPlayer
			cx.Post(func() {
				player = cx.NewAudioPlayer(core.AudioSource{Data: audioTestWAV(4 * time.Second)}, core.AudioPlayerOptions{OnError: func(err error) { failed <- err }})
				player.SetLoop(loop)
				player.Play(nil)
			})
			reach := func(when string, position time.Duration) {
				t.Helper()
				at := make(chan time.Duration, 1)
				for deadline := time.Now().Add(6 * time.Second); ; time.Sleep(20 * time.Millisecond) {
					cx.Post(func() { at <- player.Position() })
					got := awaitAudio(t, at)
					if got >= position {
						return
					}
					select {
					case err := <-failed:
						t.Fatalf("%s: %v", when, err)
					default:
					}
					if time.Now().After(deadline) {
						t.Fatalf("%s: the player is at %v, want %v", when, got, position)
					}
				}
			}
			reach("on the chosen output", 500*time.Millisecond)
			outputs.await("on the chosen output", "second")
			outputs.unplugSecond()
			outputs.await("once unplugged", "first")
			reach("once unplugged", 2*time.Second)
		})
	}
}
