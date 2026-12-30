//! gRPC server runtime/bootstrap: bind a TCP listener, serve the tonic
//! server in the background, and return the actual bound address plus the
//! serve-task handle. All async runtime concerns live in infrastructure,
//! per the spec's server ownership.

use crate::grpc::normalization_service_server::{NormalizationService, NormalizationServiceServer};
use std::net::SocketAddr;
use tonic::transport::Server;

/// The serve task's result: `Ok(())` means the shutdown signal fired and
/// in-flight requests drained cleanly; `Err` means the accept loop failed.
pub type ServeResult = Result<(), tonic::transport::Error>;

/// Binds `listen` (in `host:port` form; port `0` yields an ephemeral port),
/// starts serving `service` in the background, and returns the bound
/// address plus the serve-task handle.
///
/// The handle lets the binary notice a serve task that ends on its own
/// (accept-loop failure) instead of a process that looks alive but serves
/// nothing (review finding 1). Shutdown is graceful: when Ctrl-C fires,
/// new connections stop and in-flight unary requests drain; this service
/// is unary-only with pure-CPU handlers, so draining is bounded in
/// practice.
///
/// # Errors
///
/// Returns an error when `listen` cannot be parsed or bound.
pub async fn start(
    listen: &str,
    service: impl NormalizationService,
) -> Result<
    (SocketAddr, tokio::task::JoinHandle<ServeResult>),
    Box<dyn std::error::Error + Send + Sync>,
> {
    let listener = tokio::net::TcpListener::bind(listen).await?;
    let addr = listener.local_addr()?;
    let shutdown = async {
        if let Err(error) = tokio::signal::ctrl_c().await {
            log::warn!("shutdown signal failed: {error}");
        }
    };
    // Request-size cap: tonic's server rejects received messages above its
    // default 4 MiB frame limit with OUT_OF_RANGE *before* buffering the
    // body, so the OOM path is closed by default (review finding 2, as
    // corrected — the cap is tonic's, not ours). Portal-scale batches are
    // hundreds of KB; if a future feature needs a different cap, set
    // `max_decoding_message_size` explicitly here. Pinned by
    // `oversized_request_fails_instead_of_buffering`.
    let server = Server::builder()
        .add_service(NormalizationServiceServer::new(service))
        .serve_with_incoming_shutdown(
            tokio_stream::wrappers::TcpListenerStream::new(listener),
            shutdown,
        );
    Ok((addr, tokio::spawn(server)))
}
