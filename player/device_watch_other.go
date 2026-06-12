// player/device_watch_other.go — no-op default-output watcher for non-macOS.
//
// The silent-stall-on-disconnect problem is specific to oto's CoreAudio
// AudioQueue backend. On Linux (ALSA/PipeWire) and Windows the audio stack
// re-routes on its own, so there is nothing to recover here.

//go:build !darwin || ios

package player

func (p *Player) startDeviceWatch() {}
func (p *Player) stopDeviceWatch()  {}
