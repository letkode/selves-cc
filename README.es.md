[English](README.md)

# selves

Perfiles de Claude Code según la carpeta: la cuenta correcta en cada proyecto, a la vez.

Un archivo `.selves` en la carpeta del proyecto decide qué perfil usa `claude` ahí, como `.nvmrc` en Node. selves solo define `CLAUDE_CONFIG_DIR` para el proceso que abre: nunca reemplaza, mueve ni enlaza `~/.claude` ni `~/.claude.json`, así que varias cuentas funcionan al mismo tiempo.

**Estado: aún sin versión publicada.** Hasta la primera, usa la edición en bash, [selves-lite](https://github.com/letkode/selves-cc-lite).

## Puesta en marcha en cinco minutos

[Instala](docs/es/install.md) y luego:

```bash
selves create work
selves run work            # inicia sesión una vez y /exit
selves default work        # opcional
cd ~/work && selves bind work
eval "$(selves init bash)" # añadir a ~/.bashrc
```

## Dos formas de usar base

- **Como cuenta:** inicia sesión con `claude` a secas; `~/.claude` es un perfil más, llamado `base`.
- **Solo como capa compartida:** no inicies sesión ahí; guarda en ella lo que comparten todos los perfiles.

## Compartido y aislado

Compartido desde `~/.claude`: `CLAUDE.md`, `skills`, `rules`, `agents`, `commands`. Aislado en cada perfil: sesión, historial, ajustes, plugins y servidores MCP.

Los editores abren Claude Code sin tus funciones de shell y usan `base`, salvo que instales el [shim](docs/es/shim.md).

## Lo que no hace

- Nunca lee, copia ni envía credenciales.
- No intercepta ni cambia el tráfico de la API. Sin telemetría; solo `update` usa la red.
- No administra claves de API ni otros proveedores de modelos.
- No sirve para saltarse límites de uso: cada cuenta conserva sus condiciones y las políticas de su organización.

## Documentación

La [guía completa](docs/es/README.md) tiene una página por comando. Linux y macOS; Windows no está terminado.

## Desarrollo

Solo hace falta Docker.

```bash
DEV_UID=$(id -u) DEV_GID=$(id -g) docker compose build
docker compose run --rm dev make build test lint vuln
```

## Licencia

[MIT](LICENSE). Proyecto independiente, sin relación con Anthropic.
