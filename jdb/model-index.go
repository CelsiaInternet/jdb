package jdb

type Index struct {
	Column *Column `json:"column"`
	Sorted bool    `json:"sorted"`
}

/**
* newIndex: Crea la definicion de un indice sobre la columna dada (sorted no lo usa el DDL).
* @param col *Column, sorted bool
* @return *Index
**/
func newIndex(col *Column, sorted bool) *Index {
	return &Index{
		Column: col,
		Sorted: sorted,
	}
}
