// player/device_watch_darwin.go — watch for default-output-device changes.
//
// oto's CoreAudio AudioQueue is bound to the default output device when the
// speaker is first initialized and is never rebuilt (the oto context is a
// process-global singleton). When the active output device disconnects — most
// commonly AirPods/Bluetooth headphones — the AudioQueue's render callback
// stops firing, oto's audio loop blocks waiting for buffers that never return,
// and playback freezes silently with no error surfaced.
//
// To recover, we listen for changes to the system default output device. macOS
// switches the default output on a disconnect, so that property change is a
// reliable signal. On change we ask the Player to kick the AudioQueue
// (Suspend→Resume), which restarts it on the new default device.

//go:build darwin && !ios

package player

/*
#cgo LDFLAGS: -framework CoreAudio
#include <CoreAudio/CoreAudio.h>

extern void cliampDefaultOutputChanged(void);

static OSStatus cliampDefaultOutputListener(
    AudioObjectID inObjectID,
    UInt32 inNumberAddresses,
    const AudioObjectPropertyAddress *inAddresses,
    void *inClientData) {
    cliampDefaultOutputChanged();
    return noErr;
}

static AudioObjectPropertyAddress cliampDefaultOutputAddr() {
    AudioObjectPropertyAddress addr = {
        kAudioHardwarePropertyDefaultOutputDevice,
        kAudioObjectPropertyScopeGlobal,
        kAudioObjectPropertyElementMain,
    };
    return addr;
}

static int cliampAddDefaultOutputListener() {
    AudioObjectPropertyAddress addr = cliampDefaultOutputAddr();
    return AudioObjectAddPropertyListener(
        kAudioObjectSystemObject, &addr, cliampDefaultOutputListener, NULL) == noErr ? 0 : -1;
}

static int cliampRemoveDefaultOutputListener() {
    AudioObjectPropertyAddress addr = cliampDefaultOutputAddr();
    return AudioObjectRemovePropertyListener(
        kAudioObjectSystemObject, &addr, cliampDefaultOutputListener, NULL) == noErr ? 0 : -1;
}
*/
import "C"

import "sync"

// deviceChangeHandler is invoked (off the CoreAudio listener thread) whenever
// the system default output device changes. Guarded by deviceChangeMu.
var (
	deviceChangeMu      sync.Mutex
	deviceChangeHandler func()
)

//export cliampDefaultOutputChanged
func cliampDefaultOutputChanged() {
	deviceChangeMu.Lock()
	h := deviceChangeHandler
	deviceChangeMu.Unlock()
	if h != nil {
		// Run off the CoreAudio listener thread: the handler touches the
		// speaker (Suspend/Resume) and must not block CoreAudio's callback.
		go h()
	}
}

// startDeviceWatch registers a CoreAudio listener that kicks the audio output
// onto the new default device whenever the system default output changes.
func (p *Player) startDeviceWatch() {
	deviceChangeMu.Lock()
	deviceChangeHandler = p.kickOutputDevice
	deviceChangeMu.Unlock()
	C.cliampAddDefaultOutputListener()
}

// stopDeviceWatch removes the CoreAudio listener and clears the handler.
func (p *Player) stopDeviceWatch() {
	C.cliampRemoveDefaultOutputListener()
	deviceChangeMu.Lock()
	deviceChangeHandler = nil
	deviceChangeMu.Unlock()
}
