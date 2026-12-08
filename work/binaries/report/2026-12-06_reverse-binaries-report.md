# binaries — informe de ingeniería inversa

> Fecha: 2026-12-06 · Analista: IA (agente local) · Caso: `work/binaries/` · Flavor: `null` (ingeniería inversa de código fuente, no malware)
> Herramientas: `find`, `grep`, `file`, `sha256sum`, `jq`, `go` 1.27.4 (según `go.mod`: módulo en Go 1.26). Todas las rutas usadas son del PATH local; no se instalaron herramientas nuevas.

## 1. Resumen ejecutivo

`binaries` no es un binario ni una aplicación: es la **fábrica de paquetes** de Lair. Un conjunto de 109 archivos (59 scripts Bash, 13 workflows, 15 archivos Go, 13 PowerShell, JSON de configuración) construye o espeja 22 familias de paquetes y las publica en GitHub Releases; un CLI Go (`lairrel`) calcula planes de build y firma tres manifiestos de canal. El nombre **Lair aparece 205 veces en 58 archivos originales**, incluido el módulo Go `github.com/lair-php/binaries/tools/lairrel`, los metadatos `lair-package.json` que se inyectan en cada paquete, los smoke tests y la documentación. Conclusión: el repositorio analizado es el productor aguas arriba; Lair es el consumidor que descarga y verifica los artefactos. No se encontraron indicios de malware ni código ofuscado; el análisis se hizo **offline** y no se ejecutó ninguna publicación.

## 2. Alcance y autorización

- Caso: [`scope.md`](../scope.md) — `auth.status=granted`, `basis=own_system`, `network_profile=offline`, `ready_for_act=true`.
- Objetivo: `/home/jhony/Documentos/binaries-main(1)/binaries-main` (directorio local del usuario).
- Fuera de alcance: redes, publicación, promoción de canales, secretos del entorno `release`.
- Cronología: [`timeline.md`](../timeline.md).

## 3. Información del objetivo

| Propiedad | Valor |
|---|---|
| Tipo | Repositorio de código fuente (Bash/Go/YAML/PowerShell/JSON) |
| Archivos (excluyendo `work/`) | 109 |
| Hash combinado del inventario | `02c855d9263949ce9e9b9a6c0eb496a9063ad746fd00555ccf02988abaf07856` |
| Entrada principal | `tools/lairrel` → `plan`, `manifest`, `decide`, `check`, `verify`, `keygen` |
| Configuración | `versions.json`, `channels.json`, `manifest.pub` |
| Paquetes | 22 familias (php, frankenphp, postgres, mysql, node, rust, go, …) |
| Plataformas | `macos-arm64`, `windows-x64`, `linux-x64`, `linux-arm64` |

## 4. Análisis estático

### 4.1 Anclas de dependencia (equivalente a tabla de importaciones)

No hay PE/ELF/Mach-O en el repositorio: la puerta de "imports" se sustituye por anclas de código fuente (E-002). El módulo Go declara `go 1.26` e importa criptografía estándar (`crypto/ed25519`, `crypto/sha256`), `encoding/json`, `flag` y `net/http`; los scripts fuente `scripts/lib.sh` (`packages/node/mirror.sh:7` y otros); los workflows importan acciones de GitHub (`actions/checkout@v7`, `setup-go@v7`, `github-script@v9`) y workflows reutilizables (`build-*.yml`, `manifest.yml`).

### 4.2 Flujo de datos

```mermaid
flowchart LR
    A[versions.json\nlíneas, pins, build, timers] --> B[lairrel plan\nlistReleases + parseAsset]
    B --> C{build o mirror}
    C --> D[build-*.yml / mirror.yml]
    D --> E[scripts/lib.sh + source.sh\nchecksum/firma del vendor]
    E --> F[lair-package.json + LICENSES\nwithin tar.gz / zip]
    F --> G[scripts/publish.sh\nrelease <pkg>-<version>]
    G --> H[lairrel manifest\nchannels.go + channels.json]
    H --> I[manifest{,-beta,-experimental}.json + .sig\nfirmados con MANIFEST_SIGNING_KEY]
    I --> J[Lair: verifica firma, canal,\ncaducidad, serial y SHA-256]
```

Código que sostiene el flujo: `plan.go:36-73` (lee configuración, consulta releases y emite matrices), `github.go:35-63` (API de GitHub con `GITHUB_TOKEN`), `manifest.go:19-47` (estructura del manifiesto y entradas con `sha256`/`yanked`), `build-php-macos.yml:100-108` (genera `lair-package.json` y empaqueta), `README.md:305-311` (verificación en el cliente).

### 4.3 Dónde aparece el nombre "lair"

| Capa | Ejemplo | Evidencia |
|---|---|---|
| Identidad del módulo Go | `tools/lairrel/go.mod:1` → `github.com/lair-php/binaries/tools/lairrel`; `main.go:1` → "release tooling for Lair's binaries" | E-003 |
| Metadatos dentro de cada paquete | `out/lair-package.json` en 5 workflows y `scripts/windows/package-php-exts.ps1:136` | E-003, E-004, E-005 |
| Contrato multi-repo | `.github/workflows/pr-gate.yml:65` → `REPOS = ['lair', 'binaries']`; `CONTRIBUTING.md:19-21` | E-003 |
| Pruebas de humo | `lair` como nombre de BD/índice/clave en `scripts/smoke-service.sh`, `smoke-valkey.ps1`, `smoke-opentelemetry.php` | E-003 |
| Documentación | `README.md:4-5` → "for Lair… Lair downloads them from a signed manifest" | E-003 |

`AGENTS.md` también contiene "lair", pero fue generado por la tarea `/init` anterior; se excluyó del conteo para no mezclar evidencia propia con la del proyecto original.

## 5. Análisis dinámico (offline)

E-005: `go -C tools/lairrel test ./...` → `ok`; `jq empty versions.json channels.json` → `JSON OK`; `bash -n` sobre cuatro scripts → sintaxis correcta; la expresión `jq` de `build-php-macos.yml` se reprodujo con valores ficticios y produjo un `lair-package.json` válido con claves `package`, `version`, `build`, `platform`, `min_os`, `built`, `commit`, `static_php_cli`, `extensions.*`. No se ejecutaron `plan`, `manifest`, `verify`, `promote` ni `publish`: requieren API de GitHub, secretos o publicación, y el perfil de red es `offline`.

## 6. Hallazgos (Evidence → Finding → Path)

### F-001
- title: El nombre "lair" identifica al consumidor y está grabado en código, CI y artefactos
- severity: n/a_re
- category: reverse_algo
- status: validated
- evidence_ids: [E-003, E-004]
- location: tools/lairrel/go.mod:1; .github/workflows/pr-gate.yml:65; .github/workflows/build-php-macos.yml:100-108
- impact: Establece la relación productor→consumidor: `binaries` genera los paquetes y `lair-php/lair` los descarga.
- confidence: high
- repro_steps:
  1. `grep -rn "lair" --exclude-dir=work --exclude=AGENTS.md . | sort`
  2. `sed -n '98,108p' .github/workflows/build-php-macos.yml`
- remediation: n/a
- optional_attack:

### F-002
- title: La cadena de confianza se apoya en checksums del vendor y manifiestos firmados
- severity: n/a_re
- category: design
- status: validated
- evidence_ids: [E-002, E-004, E-005]
- location: tools/lairrel/manifest.go:19-47; scripts/lib.sh; packages/node/mirror.sh:18-24
- impact: Lair rechaza manifiestos inválidos, caducados, de otro canal o con serial menor; cada descarga se contrasta con el SHA-256 del manifiesto.
- confidence: high
- repro_steps:
  1. `sed -n '19,47p' tools/lairrel/manifest.go`
  2. `sed -n '18,24p' packages/node/mirror.sh`
- remediation: n/a
- optional_attack:

### F-003
- title: La promoción de canales es lógica computable, no edición manual de manifiestos
- severity: n/a_re
- category: design
- status: validated
- evidence_ids: [E-004, E-005]
- location: tools/lairrel/manifest.go:52-84; tools/lairrel/channels.go; channels.json
- impact: Los canales se derivan de timers (`patch_hours`, `beta_after_days`), decisiones humanas (`approved`, `hold`, `yank`) y la hora actual; `lairrel decide` registra la decisión con historial.
- confidence: high
- repro_steps:
  1. `sed -n '52,84p' tools/lairrel/manifest.go`
  2. `go -C tools/lairrel test ./...`
- remediation: n/a
- optional_attack:

### P-001
- title: Flujo de publicación y consumo
- path_type: callflow
- start: versions.json
- goal: paquete instalado y verificado por Lair
- steps:
  1. action: `lairrel plan` lee versiones y releases publicadas — evidence: E-002, E-004 — finding: F-001 | none
  2. action: workflow `build-*.yml` o `mirror.yml` ejecuta scripts con verificación de checksum/firma — evidence: E-004 — finding: F-002
  3. action: `jq` escribe `lair-package.json` y se empaqueta el artefacto — evidence: E-003, E-005 — finding: F-001
  4. action: `scripts/publish.sh` sube el asset a la release `<pkg>-<version>` — evidence: E-004 — finding: F-002
  5. action: `lairrel manifest` calcula canales y firma los tres manifiestos — evidence: E-004 — finding: F-003
  6. action: Lair descarga manifiesto + firma, valida y descarga el paquete por SHA-256 — evidence: E-004 — finding: F-002
- residual_risks: No se ejecutó el flujo completo por el perfil offline; los pasos 4–6 se verificaron por código y documentación, no en vivo.

## 7. Reproducción

```bash
cd "/home/jhony/Documentos/binaries-main(1)/binaries-main"
find . -path ./work -prune -o -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum
grep -rn "lair" --exclude-dir=work --exclude=AGENTS.md . | sort
sed -n '19,47p' tools/lairrel/manifest.go
jq empty versions.json channels.json
go -C tools/lairrel test ./...
```

## 8. Limitaciones y trabajo pendiente

- El objetivo es código fuente: no hay tabla de importaciones de un ejecutable; se usaron anclas equivalentes (E-002).
- No se consultó GitHub ni se firmó ningún manifiesto; `plan`, `verify` y `check` quedan sin ejecución dinámica.
- Los archivos de salida `lair-package.json` no están en el checkout; solo se reprodujo su generación con datos ficticios.
- El repositorio no es un repo Git en esta copia, así que no se contrastó el historial de `channels.json`.

## 9. Anexos

- Evidencia: [`../evidence/`](../evidence/) (E-001 … E-005, con artefactos y hashes).
- Caso: [`../scope.md`](../scope.md), [`../workitems.md`](../workitems.md), [`../timeline.md`](../timeline.md).
