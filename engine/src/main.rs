//! Command-line interface for the base-engine binary.

use base_engine::{normalize_json, JobStore};

fn main() {
    if let Err(error) = run() {
        eprintln!("error: {error}");
        std::process::exit(1);
    }
}

fn run() -> Result<(), String> {
    let args: Vec<String> = std::env::args().skip(1).collect();
    if args.len() != 1 {
        return Err("usage: base-engine <json-file>".to_string());
    }

    let input = std::fs::read_to_string(&args[0]).map_err(|error| error.to_string())?;
    let job = normalize_json(&input)?;
    let mut store = JobStore::new();
    store.insert(job);
    let stored = store
        .get(0)
        .ok_or_else(|| "normalized record missing".to_string())?;
    let output = serde_json::to_string(stored).map_err(|error| error.to_string())?;

    println!("{output}");
    Ok(())
}
