//! Fake-strata harness smoke tests: the harness speaks plain HTTP/1.1 (std-only
//! client — proves the harness independent of reqwest), captures requests, serves
//! queued responses in order, and frames SSE correctly.
#[path = "support/fake_strata.rs"]
pub mod fake_strata;

use std::io::{Read, Write};
use std::net::TcpStream;

fn raw_post(addr: &str, path: &str, body: &str) -> String {
    let mut stream = TcpStream::connect(addr).unwrap();
    let request = format!(
        "POST {path} HTTP/1.1\r\nHost: {addr}\r\nContent-Type: application/json\r\n\
         Content-Length: {}\r\nConnection: close\r\n\r\n{body}",
        body.len()
    );
    stream.write_all(request.as_bytes()).unwrap();
    let mut response = Vec::new();
    stream.read_to_end(&mut response).unwrap();
    String::from_utf8_lossy(&response).into_owned()
}

#[test]
fn canned_json_round_trips_and_is_captured() {
    let fake = fake_strata::start(vec![fake_strata::Resp::json(r#"{"ok":true}"#)]);
    let response = raw_post(fake.addr(), "/v1/chat/completions", r#"{"model":"qwen4"}"#);
    assert!(response.starts_with("HTTP/1.1 200"), "got: {response}");
    assert!(response.contains(r#"{"ok":true}"#));
    let captured = fake.last();
    assert_eq!(captured.method, "POST");
    assert_eq!(captured.path, "/v1/chat/completions");
    assert_eq!(captured.body, r#"{"model":"qwen4"}"#);
    assert_eq!(
        captured.headers.get("content-type").map(String::as_str),
        Some("application/json")
    );
}

#[test]
fn queued_responses_are_served_in_order() {
    let fake = fake_strata::start(vec![
        fake_strata::Resp::status(503, "down"),
        fake_strata::Resp::json(r#"{"ok":true}"#),
    ]);
    let first = raw_post(fake.addr(), "/v1/chat/completions", "{}");
    assert!(first.starts_with("HTTP/1.1 503"), "got: {first}");
    let second = raw_post(fake.addr(), "/v1/chat/completions", "{}");
    assert!(second.starts_with("HTTP/1.1 200"), "got: {second}");
    assert_eq!(fake.captured().len(), 2);
}

#[test]
fn sse_frames_arrive_in_order() {
    let fake = fake_strata::start(vec![fake_strata::Resp::sse(&[
        r#"{"choices":[]}"#,
        "[DONE]",
    ])]);
    let response = raw_post(fake.addr(), "/v1/chat/completions", r#"{"stream":true}"#);
    let first = response
        .find("data: {\"choices\":[]}")
        .expect("first frame");
    let done = response.find("data: [DONE]").expect("[DONE] frame");
    assert!(first < done, "frames must arrive in order: {response}");
}

#[test]
fn closed_url_refuses_connections() {
    let url = fake_strata::closed_url();
    let addr = url.trim_start_matches("http://").split('/').next().unwrap();
    assert!(TcpStream::connect(addr).is_err());
}

#[test]
fn url_is_the_v1_base_of_addr() {
    let fake = fake_strata::start(vec![fake_strata::Resp::json("{}")]);
    assert_eq!(fake.url(), format!("http://{}/v1", fake.addr()));
}

#[test]
fn delayed_response_is_served_intact() {
    let fake = fake_strata::start(vec![fake_strata::Resp::json(r#"{"ok":true}"#).delayed(30)]);
    let response = raw_post(fake.addr(), "/v1/chat/completions", "{}");
    assert!(response.starts_with("HTTP/1.1 200"), "got: {response}");
    assert!(response.contains(r#"{"ok":true}"#));
}

#[test]
fn close_early_omits_the_chunked_terminator() {
    let fake = fake_strata::start(vec![
        fake_strata::Resp::sse(&[r#"{"choices":[]}"#]).close_early()
    ]);
    let response = raw_post(fake.addr(), "/v1/chat/completions", "{}");
    assert!(response.contains(r#"data: {"choices":[]}"#));
    assert!(
        !response.contains("0\r\n\r\n"),
        "close_early must drop the connection without the chunked terminator: {response}"
    );
}
