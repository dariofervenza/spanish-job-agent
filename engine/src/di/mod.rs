//! DI: the ONLY composition root. Builds the object graph from settings
//! alone — settings → infrastructure adapters → domain ports → application
//! dispatcher → api server. No other module may construct infrastructure.

use std::collections::HashMap;
use std::net::SocketAddr;
use std::path::Path;
use std::sync::Arc;

use strum::VariantArray as _;

use crate::api::normalization::NormalizationServiceImpl;
use crate::application::dispatcher::Dispatcher;
use crate::application::normalization::NormalizationUseCase;
use crate::domain::ports::AbstractJobStore;
use crate::domain::ports::AbstractPromptSource;
use crate::domain::ports::AbstractRawJobParser;
use crate::domain::prompt::{PromptError, PromptStore, ResolvedPrompt};
use crate::domain::task_type::TaskType;
use crate::infrastructure::grpc_server;
use crate::infrastructure::in_memory_job_store::InMemoryJobStore;
use crate::infrastructure::json_job_parser::JsonJobParser;
use crate::infrastructure::prompt_loader::FilePromptSource;
use crate::settings::config::EngineSettings;
use crate::settings::orchestrator_params::model::TaskOverride;
use crate::settings::orchestrator_params::Config;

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

/// Loads + structurally validates every mapped prompt file into a
/// [`PromptStore`] — the startup fail-fast (spec #3 req 6). di constructs the
/// infrastructure file source (the only place infrastructure is instantiated)
/// and fills the store through the domain's `AbstractPromptSource` seam.
///
/// # Errors
///
/// A [`PromptError`] naming the task + the rule: missing file, malformed YAML,
/// `task` mismatch, empty `system`/`user`, or an undeclared placeholder.
pub fn load_prompt_store(config: &Config, config_dir: &Path) -> Result<PromptStore, PromptError> {
    // di resolves each task's prompt path (the settings->infra hand-off): the
    // infrastructure source receives a plain task->path map, never a settings
    // type — that is what keeps infrastructure free of settings imports.
    let mut paths = HashMap::new();
    for &task in TaskType::VARIANTS {
        if let Some(entry) = config.prompts.get(task) {
            paths.insert(task, config_dir.join(&entry.file));
        }
    }
    let source = FilePromptSource::new(paths);
    let mut store = PromptStore::default();
    for &task in TaskType::VARIANTS {
        store.insert(task, source.load(task)?);
    }
    log::info!("prompt store loaded: {} files", store.len());
    Ok(store)
}

/// Resolves the task's effective model/params: maps the settings schema into
/// the domain resolution inputs — the prompt content from `store`, the config
/// task override, and the default model — and applies the domain's precedence
/// policy. The composition root owns the settings→domain mapping; the policy
/// itself is pure domain (`crate::domain::prompt::resolve`).
///
/// # Errors
///
/// [`PromptError::NotLoaded`] when `store` lacks the task, or
/// [`PromptError::InvalidReasoning`] when the winning reasoning effort is not
/// served by the effective model (fail-closed).
pub fn resolve(
    task: TaskType,
    config: &Config,
    store: &PromptStore,
) -> Result<ResolvedPrompt, PromptError> {
    let content = store.get(task).ok_or(PromptError::NotLoaded { task })?;
    let task_override = config
        .model
        .tasks
        .get(task)
        .map(TaskOverride::to_model_settings);
    let default_model = config.model.default_model.as_deref().unwrap_or_default();
    crate::domain::prompt::resolve(task, content, task_override.as_ref(), default_model)
}
