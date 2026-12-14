package jdb

import (
	"fmt"

	"github.com/celsiainternet/elvis/et"
)

var coreSeries *Model

/**
* defineSeries: Define e inicia una sola vez el modelo core.series (kind, tag, value, format) de los consecutivos.
* @return error
**/
func (s *DB) defineSeries() error {
	if err := s.defineSchema(); err != nil {
		return err
	}

	if coreSeries != nil {
		return nil
	}

	coreSeries = NewModel(coreSchema, "series", 1)
	coreSeries.DefineColumn(cf.CreatedAt, TypeDataDateTime)
	coreSeries.DefineColumn(cf.UpdatedAt, TypeDataDateTime)
	coreSeries.DefineColumn("kind", TypeDataText)
	coreSeries.DefineColumn("tag", TypeDataText)
	coreSeries.DefineColumn("value", TypeDataInt)
	coreSeries.DefineColumn("format", TypeDataText)
	coreSeries.DefineSystemKeyField()
	coreSeries.DefinePrimaryKey("kind", "tag")
	coreSeries.DefineIndex(true,
		"format",
		cf.SystemId,
	)
	if err := coreSeries.Init(); err != nil {
		return err
	}

	return nil
}

/**
* NewSerie: Crea la serie kind/tag con format y lastValue si no existe; si ya existe no la cambia.
* MSG_DATABASE_NOT_CONCURRENT si core no esta definido.
* @param kind string, tag string, format string, lastValue int
* @return error
**/
func NewSerie(kind, tag, format string, lastValue int) error {
	if coreSeries == nil {
		return fmt.Errorf(MSG_DATABASE_NOT_CONCURRENT)
	}

	exists, err := coreSeries.
		Where("kind").Eq(kind).
		And("tag").Eq(tag).
		ItExists()
	if err != nil {
		return err
	}

	if exists {
		return nil
	}

	_, err = coreSeries.
		Insert(et.Json{
			"kind":   kind,
			"tag":    tag,
			"format": format,
			"value":  lastValue,
		}).
		Exec()
	if err != nil {
		return err
	}

	return nil
}

/**
* GetSerie: Devuelve el registro de la serie kind/tag; MSG_DATABASE_NOT_CONCURRENT si core no esta definido.
* @param kind string, tag string
* @return et.Item, error
**/
func GetSerie(kind, tag string) (et.Item, error) {
	if coreSeries == nil {
		return et.Item{}, fmt.Errorf(MSG_DATABASE_NOT_CONCURRENT)
	}

	item, err := coreSeries.
		Where("kind").Eq(kind).
		And("tag").Eq(tag).
		One()
	if err != nil {
		return et.Item{}, err
	}

	return item, nil
}

/**
* GetSeries: Incrementa la serie kind/tag (la crea con 1 y formato %08d si no existe) y devuelve el valor formateado.
* Defecto conocido: en SQLite no incrementa. MSG_RECORD_NOT_FOUND si el upsert no devuelve fila.
* @param kind string, tag string
* @return string, error
**/
func GetSeries(kind, tag string) (string, error) {
	if coreSeries == nil {
		return "", fmt.Errorf(MSG_DATABASE_NOT_CONCURRENT)
	}

	item, err := coreSeries.
		Upsert(et.Json{
			"kind": kind,
			"tag":  tag,
		}).
		BeforeInsert(func(tx *Tx, data et.Json) error {
			data.Set("format", "%08d")
			data.Set("value", 1)
			return nil
		}).
		BeforeUpdate(func(tx *Tx, data et.Json) error {
			data.Set("value", CALC(`value + 1`))
			return nil
		}).
		One()
	if err != nil {
		return "", err
	}

	if !item.Ok {
		return "", fmt.Errorf(MSG_RECORD_NOT_FOUND)
	}

	value := item.Int("value")
	format := item.Str("format")
	result := fmt.Sprintf(format, value)

	return result, nil
}

/**
* SetSeries: Crea o reemplaza la serie kind/tag con format y lastValue; MSG_DATABASE_NOT_CONCURRENT si core no esta definido.
* @param kind string, tag string, format string, lastValue int
* @return error
**/
func SetSeries(kind, tag, format string, lastValue int) error {
	if coreSeries == nil {
		return fmt.Errorf(MSG_DATABASE_NOT_CONCURRENT)
	}

	_, err := coreSeries.
		Upsert(et.Json{
			"kind":   kind,
			"tag":    tag,
			"format": format,
			"value":  lastValue,
		}).
		Exec()
	if err != nil {
		return err
	}

	return nil
}

/**
* ImportSeries: Aplica SetSeries a cada item ({kind, tag, format, value}); se detiene en el primer error.
* @param items []et.Json
* @return error
**/
func ImportSeries(items []et.Json) error {
	for _, item := range items {
		err := SetSeries(
			item.Str("kind"),
			item.Str("tag"),
			item.Str("format"),
			item.Int("value"),
		)
		if err != nil {
			return err
		}
	}

	return nil
}
