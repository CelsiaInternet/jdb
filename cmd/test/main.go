package main

import (
	"github.com/celsiainternet/elvis/cache"
	"github.com/celsiainternet/elvis/console"
	"github.com/celsiainternet/elvis/event"
	_ "github.com/celsiainternet/jdb/drivers/postgres"
	jdb "github.com/celsiainternet/jdb/jdb"
)

/**
* main: Sandbox: carga cache, eventos y la base (jdb.Load) e imprime un codigo de la serie users/phone.
**/
func main() {
	_, err := cache.Load()
	if err != nil {
		console.Panic(err)
	}

	_, err = event.Load()
	if err != nil {
		console.Panic(err)
	}

	db, err := jdb.Load()
	if err != nil {
		console.Panic(err)
	}

	code, err := jdb.GetSeries("users", "phone")
	if err != nil {
		console.Panic(err)
	}
	console.Log("series:", code)

	// _, err = jdb.From("users").
	// 	Where("phone").Eq("").
	// 	Debug().
	// 	All()
	// if err != nil {
	// 	console.Panic(err)
	// }

	console.Log("db:", db.Name)
}
