//go:build !linux

package main

import tea "github.com/charmbracelet/bubbletea"

// mediaServer is a no-op on platforms without MPRIS.
type mediaServer struct{}

func newMediaServer() *mediaServer              { return &mediaServer{} }
func (s *mediaServer) start(*tea.Program) error { return nil }
func (s *mediaServer) close()                   {}
func (s *mediaServer) update(mediaState)        {}
