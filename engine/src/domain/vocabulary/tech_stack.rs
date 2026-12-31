//! The technology-stack vocabulary — the technologies an offer/company uses:
//! languages, frameworks, libraries, databases, infrastructure, and tools.
//!
//! The model chooses from this FIXED list (mapping a same-language equivalent
//! to the canonical entry — an offer saying "pandas" maps to the enum's Python
//! dataframe entry, not an invented one); anything that genuinely does not fit
//! goes to the `untracked_tech_stacks` free list (never discarded). Wire forms
//! are lowercase: strum generates them from the variant names
//! (`serialize_all = "snake_case"`), with explicit `to_string` overrides where
//! `snake_case` would mangle a name (`c++`, `node.js`, `pytorch`, …).
//!
//! A DOMAIN type — strum-derived, NO serde (domain forbids serialization); the
//! consuming capability (#7 extraction) supplies serialization if it crosses a
//! boundary. Exhaustive by intent (owner: "make it exhaustive"); `Other` is
//! NOT a variant here — the escape is the `untracked_tech_stacks` field.

use strum::{Display, EnumString, VariantArray};

/// A technology in the curated stack vocabulary. See the module docs for the
/// equivalence-mapping rule + the `untracked_tech_stacks` escape.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash, Display, EnumString, VariantArray)]
#[strum(serialize_all = "snake_case")]
pub enum TechStack {
    // --- Languages ---
    Python,
    #[strum(to_string = "javascript")]
    JavaScript,
    #[strum(to_string = "typescript")]
    TypeScript,
    Java,
    Go,
    Rust,
    C,
    #[strum(to_string = "c++")]
    Cpp,
    #[strum(to_string = "c#")]
    CSharp,
    Ruby,
    Php,
    Scala,
    Kotlin,
    Swift,
    Sql,
    Haskell,
    Elixir,
    Erlang,
    R,
    Julia,
    Dart,
    Bash,
    // --- Frontend / web ---
    React,
    Vue,
    Angular,
    Svelte,
    #[strum(to_string = "next.js")]
    NextJs,
    Nuxt,
    #[strum(to_string = "node.js")]
    NodeJs,
    Express,
    Fastify,
    #[strum(to_string = "nestjs")]
    NestJs,
    Redux,
    Vite,
    Tailwind,
    Html,
    Css,
    Sass,
    // --- Backend frameworks ---
    Django,
    Flask,
    Fastapi,
    #[strum(to_string = "spring-boot")]
    SpringBoot,
    Laravel,
    Symfony,
    Rails,
    #[strum(to_string = "asp.net")]
    AspNet,
    Gin,
    Echo,
    Actix,
    Axum,
    Phoenix,
    // --- Data / ML ---
    Pandas,
    Numpy,
    Scipy,
    #[strum(to_string = "scikit-learn")]
    ScikitLearn,
    #[strum(to_string = "pytorch")]
    PyTorch,
    #[strum(to_string = "tensorflow")]
    TensorFlow,
    Keras,
    Polars,
    Spark,
    Hadoop,
    Airflow,
    Dbt,
    Xgboost,
    Jupyter,
    // --- Databases ---
    #[strum(to_string = "postgresql")]
    PostgreSQL,
    Mysql,
    Sqlite,
    Mongodb,
    Redis,
    Elasticsearch,
    Cassandra,
    #[strum(to_string = "dynamodb")]
    DynamoDb,
    #[strum(to_string = "sql-server")]
    SqlServer,
    #[strum(to_string = "neo4j")]
    Neo4j,
    Clickhouse,
    // --- Cloud / DevOps / infra ---
    Docker,
    Kubernetes,
    Terraform,
    Ansible,
    Aws,
    Azure,
    Gcp,
    Jenkins,
    #[strum(to_string = "github-actions")]
    GitHubActions,
    Gitlab,
    Prometheus,
    Grafana,
    Nginx,
    Kafka,
    Rabbitmq,
    Linux,
    Git,
    // --- Mobile ---
    #[strum(to_string = "react-native")]
    ReactNative,
    Flutter,
    #[strum(to_string = "swiftui")]
    SwiftUi,
    #[strum(to_string = "uikit")]
    Uikit,
    Android,
    Ios,
    // --- Testing ---
    Pytest,
    Junit,
    Rspec,
    Cypress,
    Playwright,
    Selenium,
    Jest,
    Vitest,
    Mocha,
    // --- API / other ---
    Graphql,
    Grpc,
    Rest,
    Websocket,
    Oauth,
    Jwt,
    Threejs,
    D3,
    Unity,
    Unreal,
}
