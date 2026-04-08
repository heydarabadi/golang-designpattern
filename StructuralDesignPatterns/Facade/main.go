package main

import "fmt"

type TV struct{}

func (t *TV) On() {
	fmt.Println("TV On")
}

func (t *TV) Off() {
	fmt.Println("TV Off")
}

func (t *TV) SetInput() {
	fmt.Println("TV Input Set To Movie Mode")
}

type SoundSystem struct{}

func (s *SoundSystem) On() {
	fmt.Println("Sound On")
}
func (s *SoundSystem) Off() {
	fmt.Println("Sound Off")
}
func (s *SoundSystem) SetVolume() {
	fmt.Println("Sound Set Volume")
}

type DVDPlayer struct{}

func (d *DVDPlayer) On() {
	fmt.Println("DVD Player is ON")
}

func (d *DVDPlayer) Play() {
	fmt.Println("Movie is playing")
}

// Facade

type HomeTheaterFacade struct {
	tv    *TV
	sound *SoundSystem
	dvd   *DVDPlayer
}

func NewHomeTheaterFacade() *HomeTheaterFacade {
	return &HomeTheaterFacade{
		tv:    &TV{},
		sound: &SoundSystem{},
	}
}

func (h *HomeTheaterFacade) WatchMovie() {
	h.tv.On()
	h.tv.SetInput()

	h.sound.On()
	h.sound.SetVolume()

	h.dvd.On()
	h.dvd.Play()
}

func main() {
	homeTheater := NewHomeTheaterFacade()
	homeTheater.WatchMovie()
}
