# goscrap – CNPJ Enricher Pipeline

Pipeline em Go que enriquece uma lista de CNPJs usando a [API CNPJa](https://api.cnpja.com), com worker pool, rotação de User-Agent e proxy, rate limiting e retry com backoff.

## Como rodar

1. **API gratuita (5 buscas por minuto por IP):** não defina `CNPJA_API_KEY`. O programa usa `open.cnpja.com` e respeita o limite da documentação: 5 requisições por minuto **por IP**. Sem proxies = 5/min no seu IP; com N proxies = 5/min por proxy (até N×5/min no total).

2. **API paga:** defina `CNPJA_API_KEY` no `.env` para usar `api.cnpja.com` com sua cota.

   ```bash
   cp .env.example .env
   # Para free: deixe CNPJA_API_KEY vazio
   # Para paga: CNPJA_API_KEY=sua_chave
   ```

3. Coloque um CNPJ por linha em `cnpjs.txt` na raiz do projeto.

4. (Opcional) Para usar proxies, crie `proxies.txt` com uma URL por linha (veja `proxies.txt.example`).

5. Instale dependências e execute:

   ```bash
   go mod tidy
   go run ./cmd/main.go
   ```

### Saída (data pipeline)

Dois estágios, com nomes de coluna em **inglês** e **snake_case**:

- **Stage 1 — Raw:** dados da API antes de geocoding → `data/companies_raw.csv` ou tabela `companies_raw` no DuckDB.
- **Stage 2 — Geo:** dados enriquecidos (com lat/lng e precisão de geocode) → `data/companies_geo.csv` ou tabela `companies_geo` no DuckDB.

Por padrão usa **CSV** (`STORAGE_BACKEND=csv`). Para DuckDB: `STORAGE_BACKEND=duckdb`. Escrita é incremental; em caso de interrupção, o que já foi escrito permanece.

### Estado do pipeline (retomada)

O estado é persistido em `./var/pipeline_state.json`. Ao iniciar, o programa carrega esse arquivo (ou inicia vazio), sincroniza com `cnpjs.txt` (novos CNPJs entram como `pending`) e processa apenas CNPJs com status **pending**, **failed** ou **processing** (retomada após crash). A cada mudança de status o arquivo é reescrito de forma atômica (temp + rename). Assim você pode interromper e reiniciar sem repetir trabalho nem desperdiçar créditos da API.

## Variáveis de ambiente

| Variável | Obrigatório | Default (free / paga) | Descrição |
|----------|-------------|----------------------|-----------|
| `CNPJA_API_KEY` | Não | - | Se vazio: API free (5 req/min por IP). Se definido: API paga. |
| `CNPJS_PATH` | Não | `cnpjs.txt` | Arquivo de entrada (um CNPJ por linha) |
| `OUTPUT_PATH` | Não | `empresas.json` | (Legado) Arquivo JSON; pipeline principal usa DATA_DIR + STORAGE_BACKEND |
| `PROXIES_PATH` | Não | `proxies.txt` | Arquivo de proxies (opcional) |
| `API_BASE_URL` | Não | `open.cnpja.com` / `api.cnpja.com` | Base URL da API |
| `WORKERS` | Não | `2` / `10` | Número de workers do pool |
| `REQUESTS_PER_SECOND` | Não | `5/60` (5/min) / `5` | Taxa máxima de requisições à API |
| `DATA_DIR` | Não | `data` | Diretório para CSV e/ou arquivo DuckDB |
| `STORAGE_BACKEND` | Não | `csv` | `csv` ou `duckdb` |
| `REQUEST_TIMEOUT` | Não | `30s` | Timeout por requisição HTTP |
| `PIPELINE_TIMEOUT` | Não | `2m` | Timeout total do pipeline |

## Estrutura do projeto

- `cmd/main.go` – ponto de entrada
- `internal/config` – carrega .env e proxies
- `internal/client` – cliente HTTP base (proxy + UA)
- `internal/cnpja` – cliente da API CNPJa (rate limit, retry)
- `internal/parser` – API → CompanyRaw; Raw → CompanyGeo
- `internal/worker` – worker pool (ants), usa CompanyStorage
- `internal/storage` – interface CompanyStorage; CSV e DuckDB (csv_writer.go, duckdb_writer.go)
- `internal/model` – CompanyRaw, CompanyGeo, PipelineState; Company (legado) e Geocoder
- `internal/state` – StateManager (load/save/sync de `var/pipeline_state.json`)
- `internal/proxy` – rotação de proxies
- `internal/agent` – rotação de User-Agent
- `internal/utils` – retry genérico (backoff exponencial)
