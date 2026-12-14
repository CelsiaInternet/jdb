package jdb

import (
	"fmt"

	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/et"
	"github.com/celsiainternet/elvis/event"
	"github.com/celsiainternet/elvis/timezone"
	"github.com/celsiainternet/elvis/utility"
)

/**
* eventEmiter: Ejecuta el handler registrado con On para el canal del mensaje; si no hay, solo alerta MSG_EVENT_NOT_FOUND.
* @param message event.EvenMessage
**/
func (s *Model) eventEmiter(message event.EvenMessage) {
	if s.eventsEmiter == nil {
		s.eventsEmiter = make(map[string]event.Handler)
	}

	eventEmiter, ok := s.eventsEmiter[message.Channel]
	if !ok {
		console.Alert(fmt.Sprintf(MSG_EVENT_NOT_FOUND, message.Channel, s.Name))
		return
	}

	eventEmiter(message)
}

/**
* On: Registra el handler de un canal de eventos del modelo; reemplaza el anterior.
* @param channel string, handler event.Handler
* @return *Model
**/
func (s *Model) On(channel string, handler event.Handler) *Model {
	if s.eventsEmiter == nil {
		s.eventsEmiter = make(map[string]event.Handler)
	}

	s.eventsEmiter[channel] = handler

	return s
}

/**
* Emit: Envia un mensaje con data al canal de eventos del modelo. Si el canal no existe solo alerta y el envio bloquea (canal nil).
* @param channel string, data et.Json
* @return *Model
**/
func (s *Model) Emit(channel string, data et.Json) *Model {
	if s.eventEmiterChannel == nil {
		console.Alert(fmt.Sprintf("event channel not found (%s)", channel))
	}

	message := event.EvenMessage{
		Created_at: timezone.NowTime(),
		FromId:     s.Db.Id,
		Id:         utility.UUID(),
		Channel:    channel,
		Data:       data,
	}

	s.eventEmiterChannel <- message

	return s
}
