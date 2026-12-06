package workbench

import (
	"path/filepath"
	"sync"

	haizhusvc "github.com/Lee-xeo/Claude-Cage/internal/haizhu/service"
)

type haizhuHolder struct {
	once sync.Once
	svc  *haizhusvc.Service
	err  error
}

func (s *Server) haizhuService() (*haizhusvc.Service, error) {
	s.haizhuState.once.Do(func() {
		dir := filepath.Join(s.profile, "haizhu")
		s.haizhuState.svc, s.haizhuState.err = haizhusvc.Open(dir)
	})
	return s.haizhuState.svc, s.haizhuState.err
}

func (s *Server) registerHaizhuRoutes(mux routeRegistrar) {
	svc, err := s.haizhuService()
	if err != nil || svc == nil {
		return
	}
	svc.RegisterRoutes(mux, "/api/haizhu")
}

func (s *Server) closeHaizhu() {
	if s.haizhuState.svc != nil {
		s.haizhuState.svc.Close()
	}
}
