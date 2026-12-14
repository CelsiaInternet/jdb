package create

import "github.com/celsiainternet/elvis/file"

/**
* MakeWWW: Crea la carpeta www/<name>.
* @param name string
* @return error
**/
func MakeWWW(name string) error {
	_, err := file.MakeFolder("www", name)
	if err != nil {
		return err
	}

	return nil
}
