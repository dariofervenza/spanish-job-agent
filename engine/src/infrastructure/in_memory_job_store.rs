//! Transient in-memory store adapter for the domain [`AbstractJobStore`] port.

use std::sync::{Mutex, MutexGuard, PoisonError};

use crate::domain::job::Job;
use crate::domain::ports::AbstractJobStore;

/// An in-memory collection of normalized jobs.
///
/// The store is not persistent and is lost when the process exits. The
/// mutex guards the shared store under the resident server; poison recovery
/// means one panicked request cannot cascade into request failures.
///
/// Growth limit (deliberate — review finding 3, owner decision 2026-12-30):
/// the Vec is unbounded and grows with every normalized job for the
/// process's lifetime (tens of KB per portal-scale night — slow, not
/// urgent). This is a transient Feature-1 parity artifact and a test
/// observation seam; durable storage is Go's SQLite (#6). Deferred: #6
/// decides cap-or-remove once it lands (#6's spec does not yet mention this
/// store — flagged in docs/HANDOFF.md §6).
#[derive(Default)]
pub struct InMemoryJobStore {
    jobs: Mutex<Vec<Job>>,
}

impl InMemoryJobStore {
    /// Creates an empty store.
    #[must_use]
    pub fn new() -> Self {
        Self {
            jobs: Mutex::new(Vec::new()),
        }
    }

    fn lock(&self) -> MutexGuard<'_, Vec<Job>> {
        self.jobs.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

impl AbstractJobStore for InMemoryJobStore {
    fn insert(&self, job: Job) {
        self.lock().push(job);
    }

    fn get(&self, index: usize) -> Option<Job> {
        self.lock().get(index).cloned()
    }

    fn len(&self) -> usize {
        self.lock().len()
    }

    fn is_empty(&self) -> bool {
        self.lock().is_empty()
    }
}

#[cfg(test)]
mod tests {
    use crate::domain::job::Job;
    use crate::domain::ports::AbstractJobStore;
    use crate::infrastructure::in_memory_job_store::InMemoryJobStore;

    fn job(company: &str) -> Job {
        Job {
            company: company.into(),
            position: "Dev".into(),
            location: None,
            salary: None,
            required_knowledge: vec!["Go".into()],
            technologies: vec![],
        }
    }

    #[test]
    fn preserves_normalized_record() {
        let store = InMemoryJobStore::new();
        store.insert(job("Example SL"));
        assert_eq!(store.len(), 1);
        assert_eq!(
            store.get(0).unwrap().required_knowledge,
            vec!["Go".to_string()]
        );
    }

    #[test]
    fn empty_store() {
        let store = InMemoryJobStore::new();
        assert!(store.is_empty());
        assert_eq!(store.len(), 0);
        assert!(store.get(5).is_none());
    }
}
