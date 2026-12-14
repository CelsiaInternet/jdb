package create

import "github.com/celsiainternet/elvis/file"

/**
* MakeProject: Crea la carpeta name.
* @param name string
* @return error
**/
func MakeProject(name string) error {
	_, err := file.MakeFolder(name)
	if err != nil {
		return err
	}

	return nil
}
