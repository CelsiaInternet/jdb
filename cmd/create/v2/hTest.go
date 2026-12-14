package create

import "github.com/celsiainternet/elvis/file"

/**
* MakeTest: Crea la carpeta test; name no se usa.
* @param name string
* @return error
**/
func MakeTest(name string) error {
	_, err := file.MakeFolder("test")
	if err != nil {
		return err
	}

	return nil
}
