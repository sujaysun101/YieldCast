# Cask *(formerly `YieldCast`)*

Podcast summaries and timestamped-thesis audio intelligence workspace.

## Architecture (V2)

| Layer | Technology | Location |
|---|---|---|
| **Brief Validator & Export** | Python 3.13 (chronological & quote-grounding checks) | `tools/brief_validator.py` |
| **Episode Utilities** | Python 3.13 (`chapters`, `episode_tags`, `show_notes`) | `tools/` |
| **Go Service** | Go workspace module | `go/` |
| **Database** | Standalone PostgreSQL 17 + `pgvector` | `db/schema.sql` |
| **Web Frontend** | Next.js + Tailwind CSS | `app/` |
| **Infra & Observability** | Terraform, Prometheus config, k6 smoke test | `infra/`, `monitoring/`, `loadtest/` |

## Verification

```bash
python -B -m unittest discover -s tests -p "test_brief_validator.py"
```

## Maintenance Note

A legacy `node_modules/` directory is currently tracked in git history on `yieldcast` (owner cleanup scheduled outside automated edits).
