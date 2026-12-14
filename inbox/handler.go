package inbox

import (
	"fmt"

	"github.com/celsiainternet/elvis/et"
)

/**
* GetInboxesById: Devuelve el inbox con ese id desde el singleton; error si inbox no se cargó.
* @param id string
* @return et.Item, error
**/
func GetInboxesById(id string) (et.Item, error) {
	if inb == nil {
		return et.Item{}, fmt.Errorf("inbox not found")
	}

	return inb.GetInboxesById(id)
}

/**
* GetInboxesByCode: Devuelve el inbox con ese código desde el singleton; error si inbox no se cargó.
* @param kind string, code string
* @return et.Item, error
**/
func GetInboxesByCode(kind, code string) (et.Item, error) {
	if inb == nil {
		return et.Item{}, fmt.Errorf("inbox not found")
	}

	return inb.GetInboxesByCode(kind, code)
}

/**
* GetInboxesByUserId: Lista paginada de inboxes de un usuario, app y tipo desde el singleton; error si inbox no se cargó.
* @param userId string, appId string, kind string, status string, page int, rows int
* @return et.Items, error
**/
func GetInboxesByUserId(userId, appId, kind, status string, page, rows int) (et.Items, error) {
	if inb == nil {
		return et.Items{}, fmt.Errorf("inbox not found")
	}

	return inb.GetInboxesByUserId(userId, appId, kind, status, page, rows)
}

/**
* GetInboxesByClientId: Lista paginada de inboxes de un cliente desde el singleton; error si inbox no se cargó.
* @param clientId string, appId string, status string, page int, rows int
* @return et.Items, error
**/
func GetInboxesByClientId(clientId, appId, status string, page, rows int) (et.Items, error) {
	if inb == nil {
		return et.Items{}, fmt.Errorf("inbox not found")
	}

	return inb.GetInboxesByClientId(clientId, appId, status, page, rows)
}

/**
* GenInboxesCode: Genera el siguiente código de inbox del proyecto desde el singleton; error si inbox no se cargó.
* @param projectId string
* @return string, error
**/
func GenInboxesCode(projectId string) (string, error) {
	if inb == nil {
		return "", fmt.Errorf("inbox not found")
	}

	return inb.GenInboxesCode(projectId)
}

/**
* UpsertInboxes: Crea o actualiza un inbox desde el singleton; error si inbox no se cargó.
* @param projectId string, id string, clientId string, appId string, kind string, data et.Json, userId string
* @return et.Item, error
**/
func UpsertInboxes(projectId, id, clientId, appId, kind string, data et.Json, userId string) (et.Item, error) {
	if inb == nil {
		return et.Item{}, fmt.Errorf("inbox not found")
	}

	return inb.UpsertInboxes(projectId, id, clientId, appId, kind, data, userId)
}

/**
* StateInboxes: Cambia el estado de un inbox desde el singleton; error si inbox no se cargó.
* @param id string, status string, userId string
* @return et.Item, error
**/
func StateInboxes(id, status, userId string) (et.Item, error) {
	if inb == nil {
		return et.Item{}, fmt.Errorf("inbox not found")
	}

	return inb.StateInboxes(id, status, userId)
}

/**
* QueryInboxes: Ejecuta una consulta JSON (Ql.Query) sobre los inboxes; error si inbox no se cargó.
* @param query et.Json
* @return interface{}, error
**/
func QueryInboxes(query et.Json) (interface{}, error) {
	if inb == nil {
		return nil, fmt.Errorf("inbox not found")
	}

	return inb.QueryInboxes(query)
}
