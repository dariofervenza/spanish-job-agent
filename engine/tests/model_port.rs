//! Port-shape tests: `AbstractModelClient` is object-safe and a local fake can implement
//! it — the seam #3's resolution tests (acceptance 8) and every capability rely on.
use async_trait::async_trait;
use base_engine::domain::error::DomainError;
use base_engine::domain::model::completions::{Completion, CompletionRequest};
use base_engine::domain::ports::AbstractModelClient;
use std::sync::{Arc, Mutex};

#[derive(Default)]
struct RecordingFake {
    requests: Mutex<Vec<CompletionRequest>>,
}

#[async_trait]
impl AbstractModelClient for RecordingFake {
    async fn complete(&self, request: CompletionRequest) -> Result<Completion, DomainError> {
        self.requests.lock().unwrap().push(request);
        Ok(Completion {
            content: "canned".into(),
            reasoning_content: None,
            tool_calls: vec![],
            finish_reason: Some("stop".into()),
            usage: None,
        })
    }

    async fn stream(
        &self,
        request: CompletionRequest,
        on_delta: &mut (dyn FnMut(String) + Send),
    ) -> Result<Completion, DomainError> {
        on_delta("can".into());
        on_delta("ned".into());
        self.complete(request).await
    }
}

#[tokio::test]
async fn fake_implements_the_port_behind_a_dyn_handle() {
    let client: Arc<dyn AbstractModelClient> = Arc::new(RecordingFake::default());
    let request = CompletionRequest {
        model: "qwen4".into(),
        ..Default::default()
    };

    let completion = client.complete(request.clone()).await.unwrap();
    assert_eq!(completion.content, "canned");
    assert_eq!(completion.finish_reason.as_deref(), Some("stop"));
    assert_eq!(completion.tool_calls, vec![]);

    let mut deltas: Vec<String> = Vec::new();
    let completion = client
        .stream(request, &mut |delta| deltas.push(delta))
        .await
        .unwrap();
    assert_eq!(deltas.concat(), "canned");
    assert_eq!(completion.content, "canned");
}
