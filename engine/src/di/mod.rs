//! DI: the ONLY composition root. Builds the object graph from settings
//! alone — settings → infrastructure adapters → domain ports → application
//! dispatcher → api server. No other module may construct infrastructure.

use std::collections::HashMap;
use std::net::SocketAddr;
use std::path::Path;
use std::sync::Arc;
use std::time::Duration;

use strum::VariantArray as _;

use crate::api::normalization::NormalizationServiceImpl;
use crate::application::dispatcher::Dispatcher;
use crate::application::normalization::NormalizationUseCase;
use crate::domain::error::DomainError;
use crate::domain::ports::AbstractJobStore;
use crate::domain::ports::AbstractModelClient;
use crate::domain::ports::AbstractPromptSource;
use crate::domain::ports::AbstractRawJobParser;
use crate::domain::prompt::{PromptError, PromptStore, ResolvedPrompt};
use crate::domain::vocabulary::task_type::TaskType;
use crate::infrastructure::grpc_server;
use crate::infrastructure::in_memory_job_store::InMemoryJobStore;
use crate::infrastructure::json_job_parser::JsonJobParser;
use crate::infrastructure::model::model_client::StrataModelClient;
use crate::infrastructure::prompt_loader::FilePromptSource;
use crate::settings::config::EngineSettings;
use crate::settings::orchestrator_params::model::ModelSection;
use crate::settings::orchestrator_params::model::TaskOverride;
use crate::settings::orchestrator_params::Config;
use crate::settings::secret::SecretRef;

/// Default per-request timeout for model calls. Generous: a 50K-output
/// generation can be slow (spec #5 OQ-6 / builder decision #6).
pub const DEFAULT_MODEL_TIMEOUT: Duration = Duration::from_secs(600);

/// Default retry backoff unit for bounded retries on transient 429/5xx
/// (spec #5 OQ-4 / builder decision #5).
pub const DEFAULT_RETRY_BACKOFF: Duration = Duration::from_secs(1);

/// The composed engine: the dispatcher, the transient store handle, and the
/// model client.
///
/// The `job_store` handle is the observation seam for store parity: tests
/// clone it before [`serve`] consumes the engine. The `model_client` is the
/// `Arc<dyn AbstractModelClient>` seam every AI capability reaches strata through.
pub struct ComposedEngine {
    /// The application dispatcher every api call routes through.
    pub dispatcher: Dispatcher,
    /// The transient, in-memory job store (lost on process exit).
    pub job_store: Arc<dyn AbstractJobStore>,
    /// The model client — constructed here, the ONLY construction site
    /// (spec #1 req 6).
    pub model_client: Arc<dyn AbstractModelClient>,
}

/// Builds the object graph: real adapters into domain ports, into the
/// normalization use case, into the dispatcher, and the model client from
/// the `model` settings section.
///
/// # Errors
/// Propagates [`StrataModelClient::new`]'s [`DomainError`] (invalid endpoint
/// or an unset/empty `api_key` env ref) — startup fails fast, sanitized (the
/// message names the config field path, never a value or env name).
pub fn build(model: &ModelSection) -> Result<ComposedEngine, DomainError> {
    let job_store: Arc<dyn AbstractJobStore> = Arc::new(InMemoryJobStore::new());
    let raw_job_parser: Arc<dyn AbstractRawJobParser> = Arc::new(JsonJobParser);
    let dispatcher = Dispatcher::new(NormalizationUseCase::new(
        raw_job_parser,
        Arc::clone(&job_store),
    ));
    // The `env:` grammar stays in settings/di — the client only ever sees a
    // var NAME (or None), never the grammar itself.
    let api_key_env = match &model.api_key {
        SecretRef::Unset => None,
        SecretRef::Env(name) => Some(name.as_str()),
    };
    let model_client: Arc<dyn AbstractModelClient> = Arc::new(StrataModelClient::new(
        &model.endpoint,
        api_key_env,
        DEFAULT_MODEL_TIMEOUT,
        DEFAULT_RETRY_BACKOFF,
    )?);
    Ok(ComposedEngine {
        dispatcher,
        job_store,
        model_client,
    })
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
