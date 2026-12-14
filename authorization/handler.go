package authorization

import (
	"errors"

	"github.com/celsiainternet/elvis/et"
)

/**
* Author: Indica si el perfil tiene permiso sobre method y path en el proyecto; error si authorization no se cargó.
* @param projectId string, profileId string, method string, path string
* @return bool, error
**/
func Author(projectId, profileId, method, path string) (bool, error) {
	if auth == nil {
		return false, errors.New(MSG_AUTHORIZATION_NOT_DEFINED)
	}

	return auth.Author(projectId, profileId, method, path)
}

/**
* RemoveAuthor: Quita el permiso del perfil sobre method y path en el proyecto; error si authorization no se cargó.
* @param projectId string, profileId string, method string, path string
* @return error
**/
func RemoveAuthor(projectId, profileId, method, path string) error {
	if auth == nil {
		return errors.New(MSG_AUTHORIZATION_NOT_DEFINED)
	}

	return auth.RemoveAuthor(projectId, profileId, method, path)
}

/**
* SetAuthor: Da permiso al perfil sobre method y path en el proyecto; error si authorization no se cargó.
* @param projectId string, profileId string, method string, path string
* @return error
**/
func SetAuthor(projectId, profileId, method, path string) error {
	if auth == nil {
		return errors.New(MSG_AUTHORIZATION_NOT_DEFINED)
	}

	return auth.SetAuthor(projectId, profileId, method, path)
}

/**
* SetPath: Registra method y path como ruta conocida; error si authorization no se cargó.
* @param method string, path string
* @return error
**/
func SetPath(method, path string) error {
	if auth == nil {
		return errors.New(MSG_AUTHORIZATION_NOT_DEFINED)
	}

	return auth.SetPath(method, path)
}

/**
* RemovePath: Borra todos los permisos de method y path; error si authorization no se cargó.
* @param method string, path string
* @return error
**/
func RemovePath(method, path string) error {
	if auth == nil {
		return errors.New(MSG_AUTHORIZATION_NOT_DEFINED)
	}

	return auth.RemovePath(method, path)
}

/**
* Query: Ejecuta una consulta JSON (Ql.Query) sobre las autorizaciones; error si authorization no se cargó.
* @param query et.Json
* @return et.Json, error
**/
func Query(query et.Json) (et.Json, error) {
	if auth == nil {
		return et.Json{}, errors.New(MSG_AUTHORIZATION_NOT_DEFINED)
	}

	return auth.Query(query)
}

/**
* InitEvent: Suscribe los eventos del API Gateway que dan o quitan permisos a los perfiles por defecto; error si authorization no se cargó.
* @param projectId string, profiles []string
* @return error
**/
func InitEvent(projectId string, profiles []string) error {
	if auth == nil {
		return errors.New(MSG_AUTHORIZATION_NOT_DEFINED)
	}

	return auth.InitEvent(projectId, profiles)
}
