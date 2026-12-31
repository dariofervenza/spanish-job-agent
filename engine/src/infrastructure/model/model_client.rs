//! The strata model client: an OpenAI-compatible chat-completions adapter.
//! Async lives here (tokio + reqwest); the port and value types are domain's.
//! The client consumes effective values only — no config semantics, no
//! hardcoded prompts/model ids/sampling constants — and imposes no
//! context/output ceiling of its own.

use std::time::Duration;

use async_trait::async_trait;
use tokio_stream::StreamExt as _;

use crate::domain::error::DomainError;
use crate::domain::model::completions::{Completion, CompletionRequest};
use crate::domain::ports::AbstractModelClient;
use crate::infrastructure::model::strata_wire;

/// The strata model client. Stateless: it persists nothing and holds no
/// conversation state between calls.
pub struct StrataModelClient {
    http: reqwest::Client,
    endpoint: String,
    /// The env-var NAME for the api key (`env:` grammar resolved upstream by
    /// di); `None` → no auth header (loopback default). The VALUE is never
    /// stored — it is resolved at point of use (every request).
    api_key_env: Option<String>,
    retry_base: Duration,
}

impl StrataModelClient {
    /// Constructs the client for `endpoint` (a base URL such as
    /// `http://127.0.0.1:8080/v1`) with a per-request `timeout`, a `retry_base`
    /// backoff unit for bounded retries on transient 429/5xx, and an optional
    /// `api_key_env` (the env-var NAME of the bearer token; `None` → no auth).
    ///
    /// # Errors
    /// [`DomainError::Validation`] when `endpoint` is not a valid http(s) URL, or
    /// an `api_key_env` reference is unset/empty at construction;
    /// [`DomainError::Unexpected`] if the HTTP client cannot be built.
    pub fn new(
        endpoint: &str,
        api_key_env: Option<&str>,
        timeout: Duration,
        retry_base: Duration,
    ) -> Result<Self, DomainError> {
        let url = endpoint
            .parse::<reqwest::Url>()
            .map_err(|_| invalid_endpoint())?;
        if !matches!(url.scheme(), "http" | "https") {
            return Err(invalid_endpoint());
        }
        // Fail-fast: a configured api_key env ref must exist and be non-empty
        // NOW. The error names the config field path — never the value, never
        // the env-var NAME (the NAME is part of the secret field, #3).
        if let Some(name) = api_key_env {
            let present = std::env::var(name).is_ok_and(|v| !v.is_empty());
            if !present {
                return Err(DomainError::Validation {
                    message: "model.api_key references an unset or empty environment variable"
                        .into(),
                });
            }
        }
        // Idle (read) timeout, not a total one. reqwest's `.timeout()` is a
        // whole-request deadline that includes reading a streamed body, so a
        // healthy long generation would be killed mid-stream. `.read_timeout()`
        // bounds each read and resets on every chunk: a steady stream survives, a
        // stalled one (no bytes for `timeout`) fails. Unary is effectively
        // unchanged — the server is silent while generating, so an over-budget
        // generation still raises ModelTimeout waiting for the first byte.
        // `.connect_timeout()` keeps the connect phase bounded (the old total
        // timeout bounded it implicitly).
        let http = reqwest::Client::builder()
            .connect_timeout(timeout)
            .read_timeout(timeout)
            .build()
            .map_err(|_| DomainError::Unexpected)?;
        Ok(Self {
            http,
            endpoint: endpoint.to_string(),
            api_key_env: api_key_env.map(str::to_string),
            retry_base,
        })
    }

    /// Resolves the `Authorization` header at POINT OF USE: `None` → no header;
    /// `Some(NAME)` → `Bearer <value>` read fresh from the env each request (the
    /// value is never cached in the struct). A lookup failure (var removed after
    /// construction) is an unexpected infra error.
    ///
    /// # Errors
    /// [`DomainError::Unexpected`] when a configured env ref no longer resolves.
    fn auth_header(&self) -> Result<Option<String>, DomainError> {
        match &self.api_key_env {
            None => Ok(None),
            Some(name) => {
                let value = std::env::var(name).ok().filter(|v| !v.is_empty());
                match value {
                    Some(v) => Ok(Some(format!("Bearer {v}"))),
                    None => Err(DomainError::Unexpected),
                }
            }
        }
    }

    /// One unary completion for the resolved request, with bounded retries on
    /// transient 429/5xx endpoint responses.
    ///
    /// # Errors
    /// A typed model error (`ModelUnavailable`, `ModelTimeout`,
    /// `InvalidModelOutput`, `ModelRefused`, `RateLimited`) or
    /// [`DomainError::Validation`] / [`DomainError::Unexpected`].
    #[must_use = "a completion result must be used"]
    pub async fn complete(&self, request: CompletionRequest) -> Result<Completion, DomainError> {
        self.run_complete(request).await
    }

    async fn run_complete(&self, request: CompletionRequest) -> Result<Completion, DomainError> {
        let url = format!("{}/chat/completions", self.endpoint);
        // A caller-side request bug (bad tool schema) fails fast — never retried.
        let body = strata_wire::encode_request(&request, false)?;
        let mut attempt = 0u32;
        loop {
            match self.send_attempt(&url, &body).await {
                Ok(completion) => return Ok(completion),
                Err(failure) => {
                    let (err, retryable) = match failure {
                        AttemptFailure::Retryable(err) => (err, true),
                        AttemptFailure::Fatal(err) => (err, false),
                    };
                    if retryable && attempt < MAX_RETRIES {
                        // Exponential backoff: retry_base * 2^attempt (0-based).
                        tokio::time::sleep(self.retry_base * (1u32 << attempt)).await;
                        attempt += 1;
                    } else {
                        return Err(err);
                    }
                }
            }
        }
    }

    /// One attempt: send + status/body handling, classified retryable (a 429/5xx
    /// endpoint status) or fatal (transport, timeout, other non-2xx, parse, refusal).
    async fn send_attempt(
        &self,
        url: &str,
        body: &serde_json::Value,
    ) -> Result<Completion, AttemptFailure> {
        let auth = self.auth_header().map_err(AttemptFailure::Fatal)?;
        let mut builder = self.http.post(url).json(body);
        if let Some(token) = auth {
            builder = builder.header(reqwest::header::AUTHORIZATION, token);
        }
        let response = builder
            .send()
            .await
            .map_err(|e| AttemptFailure::Fatal(map_transport(&e)))?;
        let status = response.status();
        if !status.is_success() {
            let text = response.text().await.unwrap_or_default();
            let err = map_status(status, &text);
            return Err(if is_retryable_status(status) {
                AttemptFailure::Retryable(err)
            } else {
                AttemptFailure::Fatal(err)
            });
        }
        let text = response
            .text()
            .await
            .map_err(|e| AttemptFailure::Fatal(map_transport(&e)))?;
        strata_wire::parse_completion(&text).map_err(AttemptFailure::Fatal)
    }

    /// Streaming completion: content deltas are delivered live to `on_delta`
    /// and the accumulated `Completion` is returned (contract equals the unary
    /// one). No retries on this path — deltas already delivered cannot be
    /// un-emitted.
    async fn run_stream(
        &self,
        request: CompletionRequest,
        on_delta: &mut (dyn FnMut(String) + Send),
    ) -> Result<Completion, DomainError> {
        let url = format!("{}/chat/completions", self.endpoint);
        let body = strata_wire::encode_request(&request, true)?;
        let auth = self.auth_header()?;
        let mut builder = self.http.post(&url).json(&body);
        if let Some(token) = auth {
            builder = builder.header(reqwest::header::AUTHORIZATION, token);
        }
        let response = builder.send().await.map_err(|e| map_transport(&e))?;
        let status = response.status();
        if !status.is_success() {
            let text = response.text().await.unwrap_or_default();
            return Err(map_status(status, &text));
        }
        let mut byte_stream = response.bytes_stream();
        let mut accumulator = strata_wire::StreamAccumulator::new();
        // Buffer RAW bytes and decode only at complete-event boundaries. A
        // multi-byte UTF-8 character can straddle two network chunks; decoding
        // each chunk on its own would replace the split character with U+FFFD.
        // `\n` (0x0A) never appears inside a multi-byte UTF-8 sequence, so
        // splitting the byte buffer on the `\n\n` event separator cannot cut a
        // character in half.
        let mut buf: Vec<u8> = Vec::new();
        let mut saw_done = false;
        while let Some(item) = byte_stream.next().await {
            let bytes = item.map_err(|e| map_transport(&e))?;
            buf.extend_from_slice(&bytes);
            while let Some(pos) = buf.windows(2).position(|w| w == b"\n\n") {
                let event = String::from_utf8_lossy(&buf[..pos]).into_owned();
                buf.drain(..pos + 2);
                let Some(payload) = event.lines().find_map(sse_data_line) else {
                    continue;
                };
                if payload == "[DONE]" {
                    saw_done = true;
                    break;
                }
                if let Some(frag) = accumulator.absorb(payload)? {
                    on_delta(frag);
                }
            }
            if saw_done {
                break;
            }
        }
        if !saw_done {
            return Err(DomainError::InvalidModelOutput {
                message: "model stream ended without [DONE]".into(),
            });
        }
        Ok(accumulator.into_completion())
    }
}

#[async_trait]
impl AbstractModelClient for StrataModelClient {
    async fn complete(&self, request: CompletionRequest) -> Result<Completion, DomainError> {
        self.run_complete(request).await
    }

    async fn stream(
        &self,
        request: CompletionRequest,
        on_delta: &mut (dyn FnMut(String) + Send),
    ) -> Result<Completion, DomainError> {
        self.run_stream(request, on_delta).await
    }
}

impl std::fmt::Debug for StrataModelClient {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        // Manual (not derived) so the api_key env NAME is redacted — the NAME is
        // part of the secret field (#3). Every field is referenced (clippy
        // missing_fields_in_debug); `http` carries no credentials (the bearer
        // token is a per-request header, never stored on the client).
        f.debug_struct("StrataModelClient")
            .field("endpoint", &self.endpoint)
            .field("http", &self.http)
            .field("api_key_env", &"[redacted]")
            .field("retry_base", &self.retry_base)
            .finish()
    }
}

fn invalid_endpoint() -> DomainError {
    DomainError::Validation {
        message: "model.endpoint must be a valid http(s) URL".into(),
    }
}

/// Maps a reqwest transport failure to the typed model error: a timeout is
/// `ModelTimeout`; anything else (connection refused, DNS, reset) is
/// `ModelUnavailable`. Sanitized — no endpoint host, paths, or credentials.
fn map_transport(err: &reqwest::Error) -> DomainError {
    if err.is_timeout() {
        DomainError::ModelTimeout {
            message: "model request timed out".into(),
        }
    } else {
        DomainError::ModelUnavailable {
            message: "model endpoint unreachable".into(),
        }
    }
}

/// Maps a non-2xx HTTP status to the typed model error (the settled table):
/// 429 → `RateLimited`; 5xx → `ModelUnavailable`; any other non-2xx →
/// `InvalidModelOutput`. Each appends the sanitized endpoint-error summary
/// when the body carries one.
fn map_status(status: reqwest::StatusCode, body: &str) -> DomainError {
    let code = status.as_u16();
    let detail = match strata_wire::error_summary(body) {
        Some(summary) => format!(": {summary}"),
        None => String::new(),
    };
    if status == reqwest::StatusCode::TOO_MANY_REQUESTS {
        DomainError::RateLimited {
            message: format!("model endpoint rate limit exceeded (HTTP {code}){detail}"),
        }
    } else if status.is_server_error() {
        DomainError::ModelUnavailable {
            message: format!("model endpoint returned HTTP {code}{detail}"),
        }
    } else {
        DomainError::InvalidModelOutput {
            message: format!("model endpoint rejected the request (HTTP {code}){detail}"),
        }
    }
}

/// Bounded retry budget: at most 2 additional attempts (3 total) on transient
/// 429/5xx endpoint responses. Transport errors, timeouts, other 4xx, parse
/// failures, and refusals are never retried.
const MAX_RETRIES: u32 = 2;

/// Classifies a failed attempt: `Retryable` (a 429/5xx endpoint status) or
/// `Fatal` (everything else — transport, timeout, other status, parse, refusal).
enum AttemptFailure {
    Retryable(DomainError),
    Fatal(DomainError),
}

/// Whether an HTTP status is in the transient retryable class (429 or 5xx).
fn is_retryable_status(status: reqwest::StatusCode) -> bool {
    status == reqwest::StatusCode::TOO_MANY_REQUESTS || status.is_server_error()
}

/// The value of one SSE `data:` field: the text after `data:`, with a single
/// optional leading space removed. The SSE spec allows `data:` with or without
/// the space; OpenAI/strata always send it with one, but accepting both keeps
/// the parser spec-conformant instead of silently dropping such a frame.
fn sse_data_line(line: &str) -> Option<&str> {
    line.strip_prefix("data:")
        .map(|value| value.strip_prefix(' ').unwrap_or(value))
}
