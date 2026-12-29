# 04 — The ban-avoidance fetch gate (#11): the hard constraint made mechanical

"WE MUST avoid triggering bot detection and account banning" is the blueprint's first anti-goal, and the owner is willing to wait hours. Every mechanism errs toward waiting; ban-avoidance wins over speed everywhere. The gate order puts the halt/cap short-circuit FIRST (so a halted or capped portal issues **zero** requests even with a cold robots cache after a restart). A detection HALT has two exits so it never permanently dead-ends a portal: automatic time-bounded (a later run resumes conservatively) or explicit owner action (`review resume`). There is no evasion technology — no proxies, no fingerprint rotation, no CAPTCHA solving.

```mermaid
flowchart TD
    REQ["Any fetch request — connector (#13–16) · ingest (#12) · research (#9). Sequential: exactly ONE in-flight fetch process-wide; no parallel fan-out"]
    S0{"Step 0 — portal HALTED or daily cap reached?"}
    ZERO["Typed outcome, ZERO requests to the portal — no robots fetch, no token spent (the short-circuit runs FIRST — the cold-cache-after-restart case)"]
    ROBOTS{"robots.txt: known and path allowed?"}
    RDIS["robots_disallowed — skip the path (no token spent on the main request)"]
    CAP2{"Daily-cap re-check — the robots fetch itself is a gated request and may have spent the last budget"}
    BUCKET["Bucket reserve — local exhaustion is a WAIT, not an error (blocks until a token refills)"]
    SPACE["Spacing + jitter wait — uniform(min_spacing, max_spacing) + uniform(0, jitter) — never a fixed interval (regularity is a bot signal)"]
    FETCH["Fetch — plain HTTP first; escalate ONCE to Playwright render only on a JS-shell/empty-content signal (API/HTTP errors NEVER trigger render); a render request still consumes token + spacing + daily cap"]
    CLASS{"Classify the response signal"}
    OK["SignalOK — raw content returned (FetchResponse); the connector maps it → pipeline → store; FetchResult carries stored ids/counts only"]
    R429["429 — honor Retry-After, backoff level++, never an immediate retry; level at threshold → halt until the next daily window"]
    CHAL["CAPTCHA / challenge / block (403 wall, login wall, account ban) → HALT the portal immediately — never solve, never evade, never hot-retry"]
    SPIKE["Error spike (N consecutive transient failures) → slow down → halt"]
    EXITA["Exit (a) AUTOMATIC — a LATER run resumes once halted_until elapses, conservatively: drained bucket · backoff reset · daily counter carried over"]
    EXITB["Exit (b) OWNER ACTION — review resume (spec 18 → spec 11 gate codec): clear/extend after manual review; the daemon never self-clears a detection halt"]
    RESTART["Restart posture — the bucket resumes DRAINED and daily_used/daily_key/backoff/halt carry over: a restart never grants more budget (ban-avoidance beats throughput)"]
    NOEVADE["Posture — single host IP, no proxy rotation, no TLS/UA fingerprint evasion, no CAPTCHA solving, stable consistent identity. When in doubt, stop and wait"]

    REQ --> S0
    S0 -->|"yes"| ZERO
    S0 -->|"no"| ROBOTS
    ROBOTS -->|"disallowed"| RDIS
    ROBOTS -->|"allowed (or unknown → fetched THROUGH the gate, counted)"| CAP2
    CAP2 -->|"cap reached"| ZERO
    CAP2 -->|"budget left"| BUCKET --> SPACE --> FETCH --> CLASS
    CLASS -->|"2xx usable"| OK
    CLASS -->|"429"| R429
    CLASS -->|"challenge / block"| CHAL
    CLASS -->|"transient spike"| SPIKE
    R429 -->|"threshold reached"| EXITA
    CHAL --> EXITA
    CHAL --> EXITB
    SPIKE --> EXITA
    RESTART -.-> S0
    NOEVADE -.-> FETCH
```
