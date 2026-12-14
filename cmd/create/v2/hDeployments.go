package create

import (
	"github.com/celsiainternet/elvis/file"
	"github.com/celsiainternet/elvis/strs"
)

/**
* MakeDeployments: Genera deployments/<name>/local.yml sin sobrescribirlo.
* @param name string
* @return error
**/
func MakeDeployments(name string) error {
	path, err := file.MakeFolder("deployments", name)
	if err != nil {
		return err
	}

	url := strs.Format("`/%s`", name)
	net := "proxy"
	_, err = file.MakeFile(path, "local.yml", modelDeploy, name, url, net)
	if err != nil {
		return err
	}

	return nil
}
