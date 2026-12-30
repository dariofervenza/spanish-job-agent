//! DI: the ONLY composition root. Builds the object graph from settings
//! alone — settings → infrastructure adapters → domain ports → application
//! dispatcher → api server. No other module may construct infrastructure.

use std::net::SocketAddr;
use std::sync::Arc;

use crate::api::normalization::NormalizationServiceImpl;
use crate::application::dispatcher::Dispatcher;
use crate::application::normalization::NormalizationUseCase;
use crate::domain::ports::AbstractJobStore;
use crate::domain::ports::AbstractRawJobParser;
use crate::infrastructure::grpc_server;
use crate::infrastructure::in_memory_job_store::InMemoryJobStore;
use crate::infrastructure::json_job_parser::JsonJobParser;
use crate::settings::config::EngineSettings;

/// The composed engine: the dispatcher plus the transient store handle.
///
/// The `job_store` handle is the observation seam for store parity: tests
/// clone it before [`serve`] consumes the engine.
pub struct ComposedEngine {
    /// The application dispatcher every api call routes through.
    pub dispatcher: Dispatcher,
    /// The transient, in-memory job store (lost on process exit).
    pub job_store: Arc<dyn AbstractJobStore>,
}

/// Builds the object graph: real adapters into domain ports, into the
/// normalization use case, into the dispatcher.
///
/// No settings value is consumed by any normalization adapter in this
/// feature; settings drive startup through [`serve`].
#[must_use]
pub fn build() -> ComposedEngine {
    let job_store: Arc<dyn AbstractJobStore> = Arc::new(InMemoryJobStore::new());
    let raw_job_parser: Arc<dyn AbstractRawJobParser> = Arc::new(JsonJobParser);
    let dispatcher = Dispatcher::new(NormalizationUseCase::new(
        raw_job_parser,
        Arc::clone(&job_store),
    ));
    ComposedEngine {
        dispatcher,
        job_store,
    }
}

/// Builds the api service from the dispatcher and starts the gRPC server at
/// `settings.listen`, returning the actual bound address plus the
/// serve-task handle. The handle lets the binary notice a serve task that
/// ends on its own (abnormal termination) and confirm a drained shutdown.
///
/// # Errors
///
/// Returns an error when the listen address cannot be parsed or bound.
pub async fn serve(
    engine: ComposedEngine,
    settings: &EngineSettings,
) -> Result<
    (
        SocketAddr,
        tokio::task::JoinHandle<crate::infrastructure::grpc_server::ServeResult>,
    ),
    Box<dyn std::error::Error + Send + Sync>,
> {
    let service = NormalizationServiceImpl {
        dispatcher: engine.dispatcher,
    };
    grpc_server::start(&settings.listen, service).await
}
