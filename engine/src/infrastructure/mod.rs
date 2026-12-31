//! Infrastructure layer: real dependencies and adapters implementing domain
//! ports. All async lives here; domain stays sync and pure.

pub mod grpc_server;
pub mod in_memory_job_store;
pub mod json_job_parser;
pub mod model_client;
pub mod prompt_loader;
pub(crate) mod strata_wire;
