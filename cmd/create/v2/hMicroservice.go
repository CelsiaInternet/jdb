package create

import (
	elvisguide "github.com/celsiainternet/elvis/agentsguide"
	"github.com/celsiainternet/jdb/agentsguide"
)

/**
* MkProject: Crea un proyecto completo (microservicio, README, .env, .gitignore, reglas y guias de agentes) y al final ejecuta go mod tidy.
* @param packageName string, name string, author string, schema string
* @return error
**/
func MkProject(packageName, name, author, schema string) error {
	err := makeMicroservice(packageName, name, schema)
	if err != nil {
		return err
	}

	err = MakeReadme(name, author)
	if err != nil {
		return err
	}

	err = MakeEnv(name)
	if err != nil {
		return err
	}

	err = MakeGitignore(name)
	if err != nil {
		return err
	}

	err = MakeAgents(name)
	if err != nil {
		return err
	}

	err = agentsguide.Install()
	if err != nil {
		return err
	}

	err = elvisguide.Install()
	if err != nil {
		return err
	}

	ProgressNext(20)
	GoModTidy()

	return nil
}

/**
* MkMicroservice: Agrega un microservicio al proyecto actual y ejecuta go mod tidy.
* @param packageName string, name string, schema string
* @return error
**/
func MkMicroservice(packageName, name, schema string) error {
	err := makeMicroservice(packageName, name, schema)
	if err != nil {
		return err
	}

	ProgressNext(20)
	GoModTidy()

	return nil
}

/**
* makeMicroservice: Escribe los archivos de un microservicio (cmd, deployments, internal, pkg, scripts, test, www) y avanza la barra hasta el 80%.
* @param packageName string, name string, schema string
* @return error
**/
func makeMicroservice(packageName, name, schema string) error {
	ProgressNext(10)
	err := MakeCmd(packageName, name)
	if err != nil {
		return err
	}

	ProgressNext(10)
	err = MakeDeployments(name)
	if err != nil {
		return err
	}

	ProgressNext(10)
	err = MakeInternal(packageName, name, schema)
	if err != nil {
		return err
	}

	ProgressNext(10)
	err = MakePkg(packageName, name, schema)
	if err != nil {
		return err
	}

	ProgressNext(10)
	err = MakeScripts(name)
	if err != nil {
		return err
	}

	ProgressNext(15)
	err = MakeTest(name)
	if err != nil {
		return err
	}

	ProgressNext(15)
	err = MakeWWW(name)
	if err != nil {
		return err
	}

	return nil
}

/**
* MkMolue: Agrega el modelo con MakeModel y ejecuta go mod tidy; el bool indica si las rutas quedaron registradas en router.go.
* @param module string, packageName string, modelo string, schema string
* @return bool, error
**/
func MkMolue(module, packageName, modelo, schema string) (bool, error) {
	ProgressNext(10)
	routed, err := MakeModel(module, packageName, modelo, schema)
	if err != nil {
		return false, err
	}

	ProgressNext(80)
	GoModTidy()

	ProgressNext(10)

	return routed, nil
}

/**
* MkRpc: Agrega pkg/<name>/rpc.go si no existe.
* @param name string
* @return error
**/
func MkRpc(name string) error {
	ProgressNext(10)
	err := MakeRpc(name)
	if err != nil {
		return err
	}

	ProgressNext(90)

	return nil
}

/**
* DeleteMicroservice: Borra los archivos generados de un microservicio con DeleteCmd.
* @param name string
* @return error
**/
func DeleteMicroservice(name string) error {
	ProgressNext(50)
	err := DeleteCmd(name)
	if err != nil {
		return err
	}

	ProgressNext(50)

	return nil
}
