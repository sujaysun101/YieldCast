# YieldCast

Podcast summaries, show-notes tools, and sponsor-readiness workspace.

## Canonical Stack

- **Web app (root):** Next.js 14 + TypeScript + Tailwind CSS (`app/`, `middleware.ts`, `package.json`), using Clerk for `/dashboard` authentication and `@anthropic-ai/sdk` for AI summaries.
- **Companion Python utilities (`tools/`, `tests/`):** Episode chapters, tags, and show-notes helpers with unit tests.
- **Go service (`go/`):** Optional Go backend module.
- **Legacy (`yieldcast/`):** Earlier prototype directory kept for reference.

## Environment Variables

Copy `.env.local.example` to `.env.local` and configure:

- `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY`
- `CLERK_SECRET_KEY`
- Provider API keys referenced in `.env.local.example`

In production (`NODE_ENV=production`), `/dashboard` fails closed with HTTP `503` if Clerk credentials are not configured.

## Local Development

```bash
npm install --legacy-peer-deps
npm run dev
```

## Verification

```bash
npm run lint
npm run build
python -m pytest tests/test_chapters.py tests/test_episode_tags.py tests/test_show_notes.py
```
