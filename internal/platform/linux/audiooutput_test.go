//go:build linux && !android

package linux

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// lateOutput counts how often it is closed.
type lateOutput struct {
	driver.AudioOutput
	closed int
}

func (o *lateOutput) Close() { o.closed++ }

func TestAudioOutputThatOpensLateIsClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow := &lateOutput{}
		got, err := openOutputWithin(audioOutputWait, nil, func() (driver.AudioOutput, error) {
			time.Sleep(audioOutputWait - time.Millisecond)
			return slow, nil
		})
		if got != slow || err != nil {
			t.Fatalf("an output within the limit = %v, %v", got, err)
		}

		start := time.Now()
		late := &lateOutput{}
		got, err = openOutputWithin(audioOutputWait, nil, func() (driver.AudioOutput, error) {
			time.Sleep(audioOutputWait + time.Second)
			return late, nil
		})
		if got != nil || !errors.Is(err, errAudioOutputTimeout) || time.Since(start) != audioOutputWait {
			t.Fatalf("an output past the limit = %v, %v after %v", got, err, time.Since(start))
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if late.closed != 1 || slow.closed != 0 {
			t.Fatalf("closed the late output %d times and the one returned %d times, want 1 and 0", late.closed, slow.closed)
		}

		// One that fails late has nothing to close.
		openOutputWithin(time.Second, nil, func() (driver.AudioOutput, error) {
			time.Sleep(2 * time.Second)
			return nil, errors.New("refused")
		})
		time.Sleep(2 * time.Second)
	})
}

func TestAudioOutputThatHangsHoldsNoOtherCall(t *testing.T) {
	reached, release := hangingOutput(t)
	if !loadPulseAudio() {
		t.Skip("no PulseAudio client library")
	}
	conf := driver.AudioOutputConfig{Device: "speakers", SampleRate: 48000, Channels: 2, Render: func([]float32) int { return 0 }}
	returned := make(chan struct{}, 2)
	open := func() (driver.AudioOutput, error) {
		defer func() { returned <- struct{}{} }()
		return openPulseAudioOutput(conf)
	}
	for call := range 2 {
		start := time.Now()
		if _, err := openOutputWithin(300*time.Millisecond, nil, open); !errors.Is(err, errAudioOutputTimeout) {
			t.Fatalf("call %d = %v, want the output not to answer", call+1, err)
		}
		if d := time.Since(start); d > 3*time.Second {
			t.Fatalf("call %d took %v", call+1, d)
		}
		if !reached() {
			t.Fatalf("call %d never reached the server", call+1)
		}
	}
	if len(returned) != 0 {
		t.Fatal("an open returned while its server hung")
	}
	release()
	for range 2 {
		select {
		case <-returned:
		case <-time.After(10 * time.Second):
			t.Fatal("an open outlived its server")
		}
	}
}

func TestQuittingEndsTheWaitForAnAudioOutput(t *testing.T) {
	reached, _ := hangingOutput(t)
	if !loadPulseAudio() {
		t.Skip("no PulseAudio client library")
	}
	result, quit := make(chan error, 1), make(chan struct{})
	w := &window{}
	var root *core.Scope
	eng := engine.Start(&wheelPlatform{}, func(cx *core.Scope) core.Node {
		root = cx
		cx.OnQuit(func(context.Context) { close(quit) })
		return core.View{}
	}, engine.Options{})
	w.engine = eng
	eng.Sync()
	root.Post(func() {
		_, err := w.OpenAudioOutput(driver.AudioOutputConfig{Device: "speakers", SampleRate: 48000, Channels: 2, Render: func([]float32) int { return 0 }})
		result <- err
	})
	if !reached() {
		t.Fatal("the output never reached the server")
	}
	start := time.Now()
	eng.Close()
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("quitting took %v", d)
	}
	if err := <-result; !errors.Is(err, errAudioOutputQuitting) {
		t.Fatalf("OpenAudioOutput = %v, want it to end with the app", err)
	}
	select {
	case <-quit:
	default:
		t.Fatal("OnQuit did not run")
	}
}
