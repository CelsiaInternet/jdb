# JDB - Go Database Library

[![Go Version](https://img.shields.io/badge/Go-1.23.0+-blue.svg)](https://golang.org)
[![Version](https://img.shields.io/badge/Version-v1.0.120-orange.svg)](https://github.com/celsiainternet/jdb/releases)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![GitHub](https://img.shields.io/badge/GitHub-celsiainternet%2Fjdb-black.svg)](https://github.com/celsiainternet/jdb)

## Instalación

```bash
# En una carpeta nueva
go mod init github.com/<organizacion>/<proyecto>

go get github.com/celsiainternet/jdb@v1.0.126
go run github.com/celsiainternet/jdb/cmd/install
go run github.com/celsiainternet/jdb/cmd/create go
```

`jdb` depende de `elvis` (llega como dependencia de jdb). `cmd/install` completa el `go.mod` con `go mod tidy` (solo si el proyecto ya tiene código; no fija versiones) e instala la guía de agentes de jdb en `.claude/guides/jdb/`, referenciada desde `CLAUDE.md` y `AGENTS.md`. Para la guía de elvis: `go run github.com/celsiainternet/elvis/cmd/install`.

La opción **Project** de `cmd/create` genera un microservicio completo sobre elvis y jdb (`cmd/`, `internal/services/`, `internal/models/`, `pkg/`, `.env`, `README.md`, reglas para agentes y las guías de jdb y elvis) y termina con `go mod tidy`. **Modelo** agrega un modelo jdb con su CRUD y registra sus rutas en `router.go`; **Rpc** agrega `rpc.go` a un paquete existente.

La documentación de la librería está en [DOCUMENTACION.md](DOCUMENTACION.md).
