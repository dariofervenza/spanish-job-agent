//! A tiny std-only fake OpenAI-compatible HTTP server for the model-client suite.
//!
//! It speaks just enough HTTP/1.1 to stand in for strata in tests: it binds an
//! ephemeral loopback port, captures every request, and serves a queue of canned
//! [`Resp`]ponses. The queue's LAST response REPEATS once the queue is exhausted
//! (that is how "always fails" tests work). Every response carries
//! `Connection: close`, so each request gets a fresh connection and queue order
//! is deterministic. There is deliberately NO shutdown API — the accept/handler
//! threads die with the test process (Rust process exit terminates them).
//!
//! SSE responses are framed as `Transfer-Encoding: chunked` (reqwest decodes the
//! chunking at the HTTP layer; the raw std client in the smoke tests sees the
//! chunk headers inline). The harness never auto-terminates an SSE stream — tests
//! include their own `data: [DONE]` frame, or use `.close_early()` to simulate a
//! mid-stream drop.

use std::collections::{HashMap, VecDeque};
use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream};
use std::sync::{Arc, Mutex};
use std::thread;
use std::time::Duration;

/// One request the fake server received, captured for assertions.
#[derive(Clone)]
pub struct CapturedRequest {
    /// The HTTP method (e.g. `POST`).
    pub method: String,
    /// The request path (e.g. `/v1/chat/completions`).
    pub path: String,
    /// The request headers, keys lowercased.
    pub headers: HashMap<String, String>,
    /// The raw request body.
    pub body: String,
}

/// A canned response the fake server serves.
#[derive(Clone)]
pub struct Resp {
    code: u16,
    content_type: String,
    body: String,
    sse_frames: Vec<String>,
    /// Raw SSE byte chunks (each written as one HTTP chunk and flushed alone).
    /// When `Some`, the body is these bytes verbatim so a test controls the exact
    /// wire bytes — a mid-character split, `data:` without a space, pacing.
    sse_raw: Option<Vec<Vec<u8>>>,
    delay_before_millis: u64,
    close_after_frames: bool,
    /// Pause between raw SSE chunks (the idle-timeout test knob).
    chunk_delay_millis: u64,
}

impl Resp {
    /// A 200 `application/json` response with `body`.
    #[must_use]
    pub fn json(body: impl Into<String>) -> Resp {
        Resp {
            code: 200,
            content_type: "application/json".into(),
            body: body.into(),
            sse_frames: Vec::new(),
            sse_raw: None,
            delay_before_millis: 0,
            close_after_frames: false,
            chunk_delay_millis: 0,
        }
    }

    /// An arbitrary-status `application/json` response (e.g. 503, 429).
    #[must_use]
    pub fn status(code: u16, body: impl Into<String>) -> Resp {
        Resp {
            code,
            content_type: "application/json".into(),
            body: body.into(),
            sse_frames: Vec::new(),
            sse_raw: None,
            delay_before_millis: 0,
            close_after_frames: false,
            chunk_delay_millis: 0,
        }
    }

    /// A 200 `text/event-stream` response carrying `frames` (each the raw payload
    /// after `data: `). The harness never appends `[DONE]` — tests own termination.
    #[must_use]
    pub fn sse(frames: &[&str]) -> Resp {
        Resp {
            code: 200,
            content_type: "text/event-stream".into(),
            body: String::new(),
            sse_frames: frames.iter().map(|f| (*f).to_string()).collect(),
            sse_raw: None,
            delay_before_millis: 0,
            close_after_frames: false,
            chunk_delay_millis: 0,
        }
    }

    /// Sleep `millis` before responding (the timeout/delay test knob).
    #[must_use]
    pub fn delayed(mut self, millis: u64) -> Resp {
        self.delay_before_millis = millis;
        self
    }

    /// For SSE: drop the connection after the frames WITHOUT the chunked
    /// terminator — simulates a mid-stream connection drop.
    #[must_use]
    pub fn close_early(mut self) -> Resp {
        self.close_after_frames = true;
        self
    }

    /// An SSE response delivered as the given RAW byte chunks: each chunk is
    /// framed as one HTTP chunk and flushed on its own, so the client observes
    /// them as separate `bytes_stream` items. Gives a test exact control over the
    /// wire bytes — a mid-character split, `data:` without a space, pacing.
    #[must_use]
    pub fn sse_raw(chunks: Vec<Vec<u8>>) -> Resp {
        Resp {
            code: 200,
            content_type: "text/event-stream".into(),
            body: String::new(),
            sse_frames: Vec::new(),
            sse_raw: Some(chunks),
            delay_before_millis: 0,
            close_after_frames: false,
            chunk_delay_millis: 0,
        }
    }

    /// Pause `millis` between raw SSE chunks (pair with [`Resp::sse_raw`]).
    #[must_use]
    pub fn chunk_delay(mut self, millis: u64) -> Resp {
        self.chunk_delay_millis = millis;
        self
    }
}

/// The shared serving state: the response queue + the last response (repeated
/// once the queue drains).
struct State {
    queue: VecDeque<Resp>,
    last: Option<Resp>,
}

/// Pops the next response; remembers the final one so it repeats thereafter.
fn next_response(state: &mut State) -> Option<Resp> {
    if let Some(resp) = state.queue.pop_front() {
        if state.queue.is_empty() {
            state.last = Some(resp.clone());
        }
        Some(resp)
    } else {
        state.last.clone()
    }
}

/// A handle to a running fake server: its URLs + the request log.
pub struct Handle {
    base_url: String,
    addr_str: String,
    requests: Arc<Mutex<Vec<CapturedRequest>>>,
}

impl Handle {
    /// The base URL the model client is constructed with (`http://127.0.0.1:PORT/v1`).
    #[must_use]
    pub fn url(&self) -> &str {
        &self.base_url
    }

    /// The `127.0.0.1:PORT` address (for the std-only smoke tests).
    #[must_use]
    pub fn addr(&self) -> &str {
        &self.addr_str
    }

    /// A clone of every request captured so far, in order.
    ///
    /// # Panics
    /// Panics if the capture lock is poisoned (a handler thread panicked while
    /// holding it — cannot happen in these tests).
    #[must_use]
    pub fn captured(&self) -> Vec<CapturedRequest> {
        self.requests
            .lock()
            .expect("fake_strata lock poisoned")
            .clone()
    }

    /// A clone of the most recent captured request.
    ///
    /// # Panics
    /// Panics with a clear message if no request was captured yet.
    #[must_use]
    pub fn last(&self) -> CapturedRequest {
        self.requests
            .lock()
            .expect("fake_strata lock poisoned")
            .last()
            .cloned()
            .expect("fake_strata: no request was captured")
    }
}

/// Starts a fake server on an ephemeral loopback port, serving `responses` in
/// order (the last repeats once the queue drains). Returns a [`Handle`].
///
/// # Panics
/// Panics if the ephemeral port cannot be bound (essentially never).
#[must_use]
pub fn start(responses: Vec<Resp>) -> Handle {
    let listener = TcpListener::bind("127.0.0.1:0").expect("fake_strata: bind ephemeral port");
    let addr = listener.local_addr().expect("fake_strata: local_addr");
    let addr_str = addr.to_string();
    let base_url = format!("http://{addr_str}/v1");
    let requests: Arc<Mutex<Vec<CapturedRequest>>> = Arc::new(Mutex::new(Vec::new()));
    let last = responses.last().cloned();
    let state = Arc::new(Mutex::new(State {
        queue: VecDeque::from(responses),
        last,
    }));

    let accept_requests = Arc::clone(&requests);
    let accept_state = Arc::clone(&state);
    thread::spawn(move || {
        for stream in listener.incoming() {
            match stream {
                Ok(stream) => {
                    let req = Arc::clone(&accept_requests);
                    let st = Arc::clone(&accept_state);
                    thread::spawn(move || handle_connection(stream, &req, &st));
                }
                Err(_) => break,
            }
        }
    });

    Handle {
        base_url,
        addr_str,
        requests,
    }
}

/// Returns a base URL guaranteed to refuse connections: it binds an ephemeral
/// port, then immediately drops the listener so the port is closed.
///
/// # Panics
/// Panics if the ephemeral port cannot be bound (essentially never).
#[must_use]
pub fn closed_url() -> String {
    let listener = TcpListener::bind("127.0.0.1:0").expect("fake_strata: bind ephemeral port");
    let addr = listener.local_addr().expect("fake_strata: local_addr");
    drop(listener);
    format!("http://{addr}/v1")
}

/// Serves exactly one request per connection (`Connection: close`), then drops
/// the stream so the client observes EOF.
fn handle_connection(
    stream: TcpStream,
    requests: &Arc<Mutex<Vec<CapturedRequest>>>,
    state: &Arc<Mutex<State>>,
) {
    let mut stream = stream;
    let Some(request) = read_request(&mut stream) else {
        return;
    };
    requests
        .lock()
        .expect("fake_strata lock poisoned")
        .push(request);
    let Some(resp) = next_response(&mut state.lock().expect("fake_strata lock poisoned")) else {
        return;
    };
    serve(&mut stream, &resp);
    // `stream` drops here → the connection closes (Connection: close).
}

/// Reads one HTTP request (request line + headers + `Content-Length` body).
/// Returns `None` on EOF or a malformed request line.
fn read_request(stream: &mut TcpStream) -> Option<CapturedRequest> {
    const TERMINATOR: &[u8] = b"\r\n\r\n";
    let mut head: Vec<u8> = Vec::new();
    let mut matched = 0;
    let mut byte = [0u8; 1];
    loop {
        match stream.read(&mut byte) {
            Ok(0) | Err(_) => return None,
            Ok(_) => {
                head.push(byte[0]);
                if byte[0] == TERMINATOR[matched] {
                    matched += 1;
                    if matched == TERMINATOR.len() {
                        break;
                    }
                } else {
                    matched = usize::from(byte[0] == TERMINATOR[0]);
                }
            }
        }
    }

    let head_str = String::from_utf8_lossy(&head[..head.len() - TERMINATOR.len()]).into_owned();
    let mut lines = head_str.split("\r\n");
    let request_line = lines.next()?;
    let mut tokens = request_line.split_whitespace();
    let method = tokens.next()?.to_string();
    let path = tokens.next()?.to_string();

    let mut headers: HashMap<String, String> = HashMap::new();
    let mut content_length = 0usize;
    for line in lines {
        if let Some((name, value)) = line.split_once(':') {
            let name = name.trim().to_lowercase();
            let value = value.trim().to_string();
            if name == "content-length" {
                content_length = value.parse().unwrap_or(0);
            }
            headers.insert(name, value);
        }
    }

    let mut body = vec![0u8; content_length];
    if content_length > 0 {
        stream.read_exact(&mut body).ok()?;
    }
    Some(CapturedRequest {
        method,
        path,
        headers,
        body: String::from_utf8_lossy(&body).into_owned(),
    })
}

/// Writes one canned response: chunked SSE frames, or a content-length body.
fn serve(stream: &mut TcpStream, resp: &Resp) {
    if resp.delay_before_millis > 0 {
        thread::sleep(Duration::from_millis(resp.delay_before_millis));
    }
    if let Some(chunks) = &resp.sse_raw {
        serve_sse_raw(stream, resp, chunks);
        return;
    }
    if resp.sse_frames.is_empty() {
        let head = format!(
            "HTTP/1.1 {} {}\r\nContent-Type: {}\r\nContent-Length: {}\r\n\
             Connection: close\r\n\r\n",
            resp.code,
            reason_phrase(resp.code),
            resp.content_type,
            resp.body.len(),
        );
        let _ = stream.write_all(head.as_bytes());
        let _ = stream.write_all(resp.body.as_bytes());
        let _ = stream.flush();
    } else {
        let head = format!(
            "HTTP/1.1 {} {}\r\nContent-Type: {}\r\nCache-Control: no-cache\r\n\
             Transfer-Encoding: chunked\r\nConnection: close\r\n\r\n",
            resp.code,
            reason_phrase(resp.code),
            resp.content_type,
        );
        let _ = stream.write_all(head.as_bytes());
        let _ = stream.flush();
        for frame in &resp.sse_frames {
            let payload = format!("data: {frame}\n\n");
            let chunk = format!("{:X}\r\n{payload}\r\n", payload.len());
            let _ = stream.write_all(chunk.as_bytes());
            let _ = stream.flush();
            if resp.close_after_frames {
                return; // drop the socket without the chunked terminator
            }
        }
        let _ = stream.write_all(b"0\r\n\r\n");
        let _ = stream.flush();
    }
}

/// Writes a chunked SSE response from raw byte chunks: each chunk is framed and
/// flushed separately (optionally paused by `chunk_delay_millis`) so the client
/// sees them as distinct reads, then the terminating chunk closes the stream.
fn serve_sse_raw(stream: &mut TcpStream, resp: &Resp, chunks: &[Vec<u8>]) {
    let head = format!(
        "HTTP/1.1 {} {}\r\nContent-Type: {}\r\nCache-Control: no-cache\r\n\
         Transfer-Encoding: chunked\r\nConnection: close\r\n\r\n",
        resp.code,
        reason_phrase(resp.code),
        resp.content_type,
    );
    let _ = stream.write_all(head.as_bytes());
    let _ = stream.flush();
    for (i, chunk) in chunks.iter().enumerate() {
        if i > 0 && resp.chunk_delay_millis > 0 {
            thread::sleep(Duration::from_millis(resp.chunk_delay_millis));
        }
        let framed = format!("{:X}\r\n", chunk.len());
        let _ = stream.write_all(framed.as_bytes());
        let _ = stream.write_all(chunk);
        let _ = stream.write_all(b"\r\n");
        let _ = stream.flush();
    }
    let _ = stream.write_all(b"0\r\n\r\n");
    let _ = stream.flush();
}

/// A minimal HTTP reason phrase for the statuses the suite uses.
fn reason_phrase(code: u16) -> &'static str {
    match code {
        200 => "OK",
        400 => "Bad Request",
        429 => "Too Many Requests",
        500 => "Internal Server Error",
        503 => "Service Unavailable",
        _ => "Status",
    }
}
