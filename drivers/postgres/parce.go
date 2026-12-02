package postgres

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ddlArgPattern: marcadores $1, $2… de sqlDDL.
var ddlArgPattern = regexp.MustCompile(`\$[0-9]+`)

/**
* sqlDDL: Sustituye los marcadores $1, $2… de la plantilla por los argumentos en una sola pasada, para que un
* argumento que contiene "$n" no se vuelva a sustituir. Un marcador sin argumento queda igual.
* @param sql string, args ...any
* @return string
**/
func sqlDDL(sql string, args ...any) string {
	sql = strings.TrimSpace(sql)

	return ddlArgPattern.ReplaceAllStringFunc(sql, func(mark string) string {
		idx, err := strconv.Atoi(mark[1:])
		if err != nil || idx < 1 || idx > len(args) {
			return mark
		}

		return fmt.Sprintf(`%v`, args[idx-1])
	})
}
