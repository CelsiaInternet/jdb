package create

import (
	"github.com/celsiainternet/elvis/file"
	"github.com/celsiainternet/elvis/strs"
)

/**
* MakeScripts: Genera scripts/<name>.http sin sobrescribirlo.
* @param name string
* @return error
**/
func MakeScripts(name string) error {
	path, err := file.MakeFolder("scripts")
	if err != nil {
		return err
	}

	_, err = file.MakeFile(path, strs.Format("%s.http", name), restHttp, name)
	if err != nil {
		return err
	}

	return nil
}
