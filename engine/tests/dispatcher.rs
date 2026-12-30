//! Dispatcher tests: each handler takes one input DTO and returns an ack DTO.
use base_engine::application::dispatcher::Dispatcher;
use base_engine::application::normalization::NormalizationUseCase;
use base_engine::domain::error::DomainError;
use base_engine::domain::ports::AbstractJobStore;
use base_engine::dto::{Ack, Command, Event, NormalizeJobsCommand, Query};
use base_engine::infrastructure::in_memory_job_store::InMemoryJobStore;
use base_engine::infrastructure::json_job_parser::JsonJobParser;
use std::sync::Arc;

fn dispatcher() -> (Dispatcher, Arc<InMemoryJobStore>) {
    let store = Arc::new(InMemoryJobStore::new());
    let use_case = NormalizationUseCase::new(Arc::new(JsonJobParser), store.clone());
    (Dispatcher::new(use_case), store)
}

#[test]
fn handle_command_batch_aligns_to_input_order() {
    let (dispatcher, store) = dispatcher();
    let ack = dispatcher
        .handle_command(Command::NormalizeJobs(NormalizeJobsCommand {
            raw_job_jsons: vec![
                r#"{"company":"Acme","position":"Dev"}"#.into(),
                r#"{"company":"Beta","position":"Ops"}"#.into(),
            ],
        }))
        .unwrap();
    match ack {
        Ack::NormalizeJobs(ack) => {
            assert_eq!(ack.jobs[0].company, "Acme");
            assert_eq!(ack.jobs[1].company, "Beta");
            assert_eq!(store.len(), 2);
        }
    }
}

#[test]
fn handle_command_single_is_a_one_element_batch() {
    // Amended 2026-12-30: the single case is a one-element batch — the
    // store keeps the normalized record, as the single-job path used to.
    let (dispatcher, store) = dispatcher();
    let ack = dispatcher
        .handle_command(Command::NormalizeJobs(NormalizeJobsCommand {
            raw_job_jsons: vec![
                r#"{"company":" Example SL ","position":"Backend Developer"}"#.into(),
            ],
        }))
        .unwrap();
    match ack {
        Ack::NormalizeJobs(ack) => {
            assert_eq!(ack.jobs.len(), 1);
            assert_eq!(ack.jobs[0].company, "Example SL");
        }
    }
    assert_eq!(store.len(), 1);
}

#[test]
fn handle_event_and_query_are_typed_skeletons_that_mutate_nothing() {
    let (dispatcher, store) = dispatcher();
    assert!(matches!(
        dispatcher.handle_event(Event::None),
        Err(DomainError::Validation { .. })
    ));
    assert!(matches!(
        dispatcher.handle_query(Query::None),
        Err(DomainError::Validation { .. })
    ));
    assert_eq!(store.len(), 0);
}
