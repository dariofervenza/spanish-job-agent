//! Entry point of the base-engine binary: a resident gRPC server with a thin
//! health/debug mode. Feature 1's file-argument normalization mode is retired
//! — the server is the only production interface.

use std::path::{Path, PathBuf};

use base_engine::di;
use base_engine::settings::config::{load_config, EngineSettings, LogLevel};

const USAGE: &str = "usage: base-engine [--health] [--config PATH]";

#[tokio::main]
async fn main() {
    if let Err(error) = run().await {
        // The CLI diagnostic convention (pinned by tests/cli.rs): "error:"
        // on stderr + exit 1. This is command output, not a log line.
        eprintln!("error: {error}");
        std::process::exit(1);
    }
}

async fn run() -> Result<(), String> {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let (config_path, health) = parse_args(&args)?;

    // The strict whole-file schema (feature #3): a malformed or invalid file
    // fails startup identically for both binaries; the engine materializes
    // only its owned runtime keys.
    let config = load_config(&config_path).map_err(|error| error.to_string())?;
    let settings = EngineSettings::from_config(&config);

    // Fail-fast (spec #3 req 6): every mapped prompt file is validated at
    // startup — in health mode too, so health never passes a config the
    // server would reject. The store has no consumer yet (the model client
    // and the capabilities land in later features); future code loads it
    // through di.
    let config_dir = config_path.parent().unwrap_or(Path::new(""));
    di::load_prompt_store(&config, config_dir).map_err(|error| error.to_string())?;

    // Fail-fast: construct the model client (validates the endpoint + the
    // api_key env ref) in BOTH modes — health never passes a config the
    // server would reject. di is the ONLY construction site.
    let engine = di::build(&config.model).map_err(|error| error.to_string())?;

    if health {
        // The health result is the CLI contract (stdout "ok"), not a log.
        println!("ok");
        return Ok(());
    }

    init_logging(settings.log_level);
    let (addr, server_task) = di::serve(engine, &settings)
        .await
        .map_err(|error| error.to_string())?;
    log::info!("base-engine listening on {addr}");
    // The serve task ends either cleanly (Ctrl-C fired, in-flight requests
    // drained) or on failure (accept-loop error / handler panic). A task
    // that ends without a shutdown signal must not look like a healthy
    // process (review finding 1).
    match server_task.await {
        Ok(Ok(())) => log::info!("base-engine shut down: connections drained"),
        Ok(Err(error)) => return Err(format!("gRPC server stopped: {error}")),
        Err(join_error) => return Err(format!("gRPC server task failed: {join_error}")),
    }
    Ok(())
}

// init_logging attaches the operational logging backend. Logs go to stderr:
// stdout is reserved for CLI contract output. A backend that cannot attach
// must not take the server down, so failure is ignored.
fn init_logging(level: LogLevel) {
    let filter = match level {
        LogLevel::Debug => log::LevelFilter::Debug,
        LogLevel::Info => log::LevelFilter::Info,
        LogLevel::Warn => log::LevelFilter::Warn,
        LogLevel::Error => log::LevelFilter::Error,
    };
    let _ = fern::Dispatch::new()
        .level(filter)
        .format(|out, message, record| out.finish(format_args!("[{}] {}", record.level(), message)))
        .chain(std::io::stderr())
        .apply();
}

fn parse_args(args: &[String]) -> Result<(PathBuf, bool), String> {
    let mut config_path = PathBuf::from("config.yaml");
    let mut health = false;
    let mut index = 0;
    while let Some(arg) = args.get(index) {
        match arg.as_str() {
            "--health" => health = true,
            "--config" => {
                let path = args
                    .get(index + 1)
                    .ok_or_else(|| format!("{USAGE}: --config requires a path"))?;
                config_path = PathBuf::from(path);
                index += 1;
            }
            other => return Err(format!("{USAGE}; unexpected argument {other:?}")),
        }
        index += 1;
    }
    Ok((config_path, health))
}
