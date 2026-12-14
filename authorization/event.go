package authorization

import (
	"errors"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/event"
	"github.com/celsiainternet/elvis/router"
)

const (
	EVENT_SET_AUTHORIZATION = "event:set:authorization"
	EVENT_DEL_AUTHORIZATION = "event:del:authorization"
)

/**
* InitEvent: Guarda el proyecto y los perfiles por defecto y suscribe (event.Stack) los eventos set/delete resolve del API Gateway.
* @param projectId string, profiles []string
* @return error
**/
func (s *Authorization) InitEvent(projectId string, profiles []string) error {
	s.defaultProjectId = projectId
	s.defaultProfiles = profiles

	err := event.Stack(router.APIGATEWAY_SET_RESOLVE, s.eventSetResolve)
	if err != nil {
		return err
	}

	err = event.Stack(router.APIGATEWAY_DELETE_RESOLVE, s.eventDeleteResolve)
	if err != nil {
		return err
	}

	return nil
}

/**
* eventSetResolve: Da a cada perfil por defecto permiso sobre el method y path del evento; ignora los mensajes propios.
* @param m event.EvenMessage
**/
func (s *Authorization) eventSetResolve(m event.EvenMessage) {
	if m.MySelf {
		return
	}

	data := m.Data
	method := data.Str("method")
	path := data.Str("path")
	for _, profile := range s.defaultProfiles {
		err := s.SetAuthor(s.defaultProjectId, profile, method, path)
		if err != nil && !errors.Is(err, ErrorInsert) {
			console.AlertF(`Authorization gateway error:%s`, err.Error())
			continue
		}
	}
}

/**
* eventDeleteResolve: Borra los permisos del method y path del evento; ignora los mensajes propios.
* @param m event.EvenMessage
**/
func (s *Authorization) eventDeleteResolve(m event.EvenMessage) {
	if m.MySelf {
		return
	}

	data := m.Data
	method := data.Str("method")
	path := data.Str("path")
	err := s.RemovePath(method, path)
	if err != nil {
		console.AlertF(`Authorization gateway error:%s`, err.Error())
	}
}
