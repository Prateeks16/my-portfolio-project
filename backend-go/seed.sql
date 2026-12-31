-- Sample projects for local development. Safe to run more than once.

INSERT INTO projects (title, short_description, description, tech_stack, github_url, live_demo_url, created_at)
SELECT
    'Cappy — Hinglish AI Caption Studio',
    'A browser-based AI caption editor for ten Indian languages, merging two speech-recognition engines into per-word captions and rendering video entirely client-side.',
    'Cappy is a caption studio that runs in the browser. It merges dual ASR engines — Sarvam for text and Gladia for timings — using Needleman–Wunsch sequence alignment, then applies Devanagari–Latin transliteration to produce accurate per-word captions across 10 Indian languages.

The render pipeline carries no server cost: Remotion drives the preview, captions are burned in on canvas, and ffmpeg.wasm transcodes the final MP4 in the browser rather than on a backend.

On top of that sits a CapCut-style timeline editor with 32 templates. It is deployed on Vercel, with serverless functions used only as thin proxies to keep API keys off the client.',
    '["Next.js", "React", "Remotion", "FFmpeg (WASM)", "Vercel"]',
    '',
    '',
    '2026-07-20T00:00:00+00:00'
WHERE NOT EXISTS (SELECT 1 FROM projects WHERE title = 'Cappy — Hinglish AI Caption Studio');

INSERT INTO projects (title, short_description, description, tech_stack, github_url, live_demo_url, created_at)
SELECT
    'HookGuard — Webhook Signature Gateway',
    'A zero-dependency Go gateway that verifies inbound webhook signatures for four providers behind a single pluggable interface, forwarding only authenticated traffic.',
    'HookGuard sits in front of an application and refuses any webhook it cannot cryptographically verify. Stripe, Shopify, GitHub and PayPal are each handled behind one pluggable Verifier interface, so adding a provider does not touch the gateway itself.

Verification is constant-time HMAC-SHA256 computed over the raw request body, which is what prevents both signature bypass and timing attacks. PayPal additionally requires RSA-SHA256 against a fetched certificate, so that path carries an SSRF guard on the fetch.

It is written in Go with no third-party dependencies, covered by table-driven unit tests per provider, and ships via Docker Compose.',
    '["Go", "HMAC-SHA256", "RSA-SHA256", "Docker"]',
    'https://github.com/Prateeks16/hookguard',
    '',
    '2026-06-20T00:00:00+00:00'
WHERE NOT EXISTS (SELECT 1 FROM projects WHERE title = 'HookGuard — Webhook Signature Gateway');

INSERT INTO projects (title, short_description, description, tech_stack, github_url, live_demo_url, created_at)
SELECT
    'High-Throughput Flash Sale Engine',
    'An event-driven Spring Boot backend sustaining 10,000+ transactions per second under 5ms latency, with Redis atomic locking guaranteeing zero overselling.',
    'A flash sale is a worst-case concurrency problem: thousands of buyers contend for a small, fixed stock in the same second. This engine handles 10,000+ TPS at under 5ms latency, using Redis atomic locking to keep stock counts perfectly consistent and make overselling impossible.

Writes are decoupled through Apache Kafka so PostgreSQL never absorbs the traffic spike directly, and endpoints are protected with Bucket4j rate limiting.

The stack is instrumented with Prometheus and Grafana and containerised end to end with Docker Compose.',
    '["Java", "Spring Boot", "Redis", "Apache Kafka", "PostgreSQL", "Docker"]',
    'https://github.com/Prateeks16/high-performance-flashsale',
    '',
    '2026-02-15T00:00:00+00:00'
WHERE NOT EXISTS (SELECT 1 FROM projects WHERE title = 'High-Throughput Flash Sale Engine');
