//! Transport-only gRPC handlers for the normalization service: request DTO in
//! -> application -> response DTO out, errors mapped to gRPC statuses.
//!
//! ONE list-only RPC (amended 2026-12-30): the single case is a one-element
//! batch; the atomicity/order contract is identical for every N.

use crate::api::error_mapping::to_status;
use crate::application::dispatcher::Dispatcher;
use crate::domain::error::DomainError;
use crate::domain::job::Job;
use crate::dto::{Ack, Command, NormalizeJobsCommand};
use crate::grpc::normalization_service_server::NormalizationService;
use crate::grpc::{NormalizeJobsRequest, NormalizeJobsResponse, NormalizedJob};
use tonic::Request;
use tonic::Response;
use tonic::Status;

/// The normalization service implementation, backed by the application
/// dispatcher. Transport only: no business logic, no infrastructure.
pub struct NormalizationServiceImpl {
    /// The application dispatcher every call routes through.
    pub dispatcher: Dispatcher,
}

fn to_proto_job(job: Job) -> NormalizedJob {
    NormalizedJob {
        company: job.company,
        position: job.position,
        location: job.location,
        salary: job.salary,
        required_knowledge: job.required_knowledge,
        technologies: job.technologies,
    }
}

#[tonic::async_trait]
impl NormalizationService for NormalizationServiceImpl {
    async fn normalize_jobs(
        &self,
        request: Request<NormalizeJobsRequest>,
    ) -> Result<Response<NormalizeJobsResponse>, Status> {
        let raw_job_jsons = request.into_inner().raw_job_jsons;
        log::debug!("normalize_jobs: {} raw job(s) inbound", raw_job_jsons.len());
        let command = Command::NormalizeJobs(NormalizeJobsCommand { raw_job_jsons });
        let ack = match self.dispatcher.handle_command(command) {
            Ok(ack) => ack,
            Err(error) => {
                // Operator-side trace for debugging: unexpected internals at
                // error, expected input faults at debug. The client still
                // receives the mapped status; nothing extra leaks.
                match &error {
                    DomainError::Unexpected => {
                        log::error!("normalize_jobs: unexpected internal error");
                    }
                    other => log::debug!("normalize_jobs: input rejected: {other}"),
                }
                return Err(to_status(&error));
            }
        };
        match ack {
            Ack::NormalizeJobs(ack) => Ok(Response::new(NormalizeJobsResponse {
                jobs: ack.jobs.into_iter().map(to_proto_job).collect(),
            })),
        }
    }
}
